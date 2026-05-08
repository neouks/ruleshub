package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"ruleshub/internal/config"
	"ruleshub/internal/model"
	"ruleshub/internal/repository"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TaskService struct {
	repo        *repository.TaskRepository
	pocService  *POCService
	fpService   *FingerprintService
	redisClient *redis.Client
	workerCount int

	startOnce sync.Once
	stopOnce  sync.Once
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
}

const (
	taskQueueKey         = "task_queue"
	taskProcessingKey    = "task_queue_processing"
	taskQueueBLPopWait   = 5 * time.Second
	taskRedisPingWait    = 2 * time.Second
	taskRedisAckWait     = 2 * time.Second
	taskExecutionTimeout = 10 * time.Minute
)

func NewTaskService(cfg config.RedisConfig, repo *repository.TaskRepository, pocService *POCService, fpService *FingerprintService) *TaskService {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	workerCount := 5

	s := &TaskService{
		repo:        repo,
		pocService:  pocService,
		fpService:   fpService,
		redisClient: rdb,
		workerCount: workerCount,
	}
	return s
}

// Start launches background workers.
// Keeping it explicit avoids hidden side effects in constructors.
func (s *TaskService) Start() {
	s.startOnce.Do(func() {
		s.ctx, s.cancel = context.WithCancel(context.Background())
		if err := s.pingRedis(s.ctx); err != nil {
			slog.Warn("Redis ping failed; task queue will retry in background", slog.String("error", err.Error()))
		}
		s.recoverProcessingTasks(s.ctx)
		s.failStaleRunningTasks(s.ctx)
		s.startWorkers(s.ctx)
	})
}

func (s *TaskService) Stop(ctx context.Context) error {
	var stopErr error
	s.stopOnce.Do(func() {
		if s.cancel != nil {
			s.cancel()
		}

		done := make(chan struct{})
		go func() {
			s.wg.Wait()
			close(done)
		}()

		select {
		case <-done:
		case <-ctx.Done():
			stopErr = ctx.Err()
		}

		if err := s.redisClient.Close(); err != nil && stopErr == nil {
			stopErr = err
		}
	})
	return stopErr
}

func (s *TaskService) pingRedis(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, taskRedisPingWait)
	defer cancel()
	return s.redisClient.Ping(pingCtx).Err()
}

func (s *TaskService) failStaleRunningTasks(ctx context.Context) {
	staleCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	staleBefore := time.Now().Add(-taskExecutionTimeout)
	updated, err := s.repo.FailStaleRunning(staleCtx, staleBefore, "Task interrupted or timed out before service restart")
	if err != nil {
		slog.Warn("Failed to mark stale running tasks", slog.String("error", err.Error()))
		return
	}
	if updated > 0 {
		slog.Info("Marked stale running tasks as failed", slog.Int64("count", updated))
	}
}

func (s *TaskService) recoverProcessingTasks(ctx context.Context) {
	recoverCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var taskIDs []string
	for {
		taskID, err := s.redisClient.RPopLPush(recoverCtx, taskProcessingKey, taskQueueKey).Result()
		if errors.Is(err, redis.Nil) {
			break
		}
		if err != nil {
			slog.Warn("Failed to recover processing task queue", slog.String("error", err.Error()))
			break
		}
		taskIDs = append(taskIDs, taskID)
	}

	if len(taskIDs) == 0 {
		return
	}

	resetCtx, resetCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer resetCancel()
	reset, err := s.repo.ResetRunningToPending(resetCtx, taskIDs, "Task recovered from interrupted worker")
	if err != nil {
		slog.Warn("Failed to reset recovered running tasks", slog.String("error", err.Error()))
		return
	}
	slog.Info("Recovered processing tasks",
		slog.Int("queued", len(taskIDs)),
		slog.Int64("reset_running", reset))
}

func (s *TaskService) startWorkers(ctx context.Context) {
	for i := 0; i < s.workerCount; i++ {
		s.wg.Add(1)
		go s.worker(ctx, i)
	}
}

func (s *TaskService) worker(ctx context.Context, workerID int) {
	defer s.wg.Done()
	for {
		select {
		case <-ctx.Done():
			slog.Info("Task worker stopped", slog.Int("worker_id", workerID))
			return
		default:
		}

		// Atomically move the task into a processing queue before touching the DB.
		taskID, err := s.redisClient.BRPopLPush(ctx, taskQueueKey, taskProcessingKey, taskQueueBLPopWait).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				continue
			}
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.Canceled) {
				return
			}
			slog.Error("Redis BRPopLPush error", slog.String("error", err.Error()))
			time.Sleep(time.Second) // Prevent tight loop on error
			continue
		}

		if _, err := primitive.ObjectIDFromHex(taskID); err != nil {
			slog.Warn("Discarding invalid task id from queue", slog.String("task_id", taskID), slog.String("error", err.Error()))
			s.ackProcessingTask(taskID)
			continue
		}

		task, claimed, err := s.repo.ClaimPending(ctx, taskID)
		if err != nil {
			slog.Error("Failed to claim queued task", slog.String("task_id", taskID), slog.String("error", err.Error()))
			continue
		}
		if !claimed {
			slog.Info("Skipping task that is no longer pending", slog.String("task_id", taskID))
			s.ackProcessingTask(taskID)
			continue
		}

		if err := s.processTask(task); err != nil {
			continue
		}
		s.ackProcessingTask(taskID)
	}
}

func (s *TaskService) processTask(task *model.Task) error {
	// Use a context with timeout for the entire task processing
	ctx, cancel := context.WithTimeout(context.Background(), taskExecutionTimeout)
	defer cancel()

	slog.Info("Processing task", slog.String("task_id", task.ID.Hex()), slog.String("type", string(task.Type)))

	var result string
	var err error

	switch task.Type {
	case model.TaskTypePOC:
		// Reuse existing POC testing logic
		// But we need rule content.
		// Since we stored RuleID, we fetch rule via Service/Repo logic.
		// However, pocService.TestPOC expects direct execution.
		// We'll reimplement specific logic here or expose helper in POCService.
		// Let's use POCService.TestPOC, but it executes directly.
		pocResult, pocErr := s.pocService.TestPOC(ctx, task.RuleID, task.Target)
		if pocErr != nil {
			err = pocErr
		} else {
			// Serialize result to JSON string
			bytes, _ := json.Marshal(pocResult)
			result = string(bytes)
		}

	case model.TaskTypeFingerprint:
		// Similar for fingerprint
		var matches bool
		matches, err = s.fpService.TestFingerprint(ctx, task.RuleID, task.Target)
		if matches {
			result = fmt.Sprintf("Fingerprint [%s] matched on %s", task.RuleID, task.Target)
		} else {
			result = fmt.Sprintf("Fingerprint [%s] NOT matched on %s", task.RuleID, task.Target)
		}
	default:
		err = fmt.Errorf("unsupported task type: %s", task.Type)
	}

	// Update Task with Result
	if err != nil {
		slog.Error("Task execution failed", slog.String("task_id", task.ID.Hex()), slog.String("error", err.Error()))
		task.Status = model.TaskStatusFailed
		task.Error = err.Error()
	} else {
		slog.Info("Task execution completed", slog.String("task_id", task.ID.Hex()))
		task.Status = model.TaskStatusCompleted
		task.Result = result
		task.Error = ""
	}

	if err := s.repo.Update(ctx, task); err != nil {
		slog.Error("Failed to update task result", slog.String("task_id", task.ID.Hex()), slog.String("error", err.Error()))
		return err
	}
	return nil
}

func (s *TaskService) ackProcessingTask(taskID string) {
	ackCtx, cancel := context.WithTimeout(context.Background(), taskRedisAckWait)
	defer cancel()

	if err := s.redisClient.LRem(ackCtx, taskProcessingKey, 1, taskID).Err(); err != nil {
		slog.Warn("Failed to ack processing task", slog.String("task_id", taskID), slog.String("error", err.Error()))
	}
}

func (s *TaskService) CreateTask(ctx context.Context, taskType model.TaskType, ruleID, target string) (*model.Task, error) {
	ruleID = strings.TrimSpace(ruleID)
	target = strings.TrimSpace(target)
	if ruleID == "" {
		return nil, fmt.Errorf("rule_id is required")
	}
	if target == "" {
		return nil, fmt.Errorf("target is required")
	}

	task := &model.Task{
		Type:      taskType,
		RuleID:    ruleID,
		Target:    target,
		Status:    model.TaskStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, task); err != nil {
		return nil, err
	}

	// Push task ID to Redis queue
	if err := s.redisClient.RPush(ctx, taskQueueKey, task.ID.Hex()).Err(); err != nil {
		task.Status = model.TaskStatusFailed
		task.Error = "Failed to queue task"
		_ = s.repo.Update(ctx, task)
		return nil, fmt.Errorf("failed to queue task: %w", err)
	}

	return task, nil
}

func (s *TaskService) ListTasks(ctx context.Context, page, pageSize int64, status model.TaskStatus, keyword string) ([]*model.Task, int64, error) {
	filter := model.TaskFilter{
		Status:   status,
		Keyword:  keyword,
		Page:     page,
		PageSize: pageSize,
	}
	return s.repo.Find(ctx, filter)
}

func (s *TaskService) GetTask(ctx context.Context, id string) (*model.Task, error) {
	return s.repo.FindByID(ctx, id)
}
