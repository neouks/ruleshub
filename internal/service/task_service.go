package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"ruleshub/internal/config"
	"ruleshub/internal/model"
	"ruleshub/internal/repository"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type TaskService struct {
	repo        *repository.TaskRepository
	pocService  *POCService
	fpService   *FingerprintService
	redisClient *redis.Client
	workerCount int

	startOnce sync.Once
}

const taskQueueKey = "task_queue"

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
		s.startWorkers()
	})
}

func (s *TaskService) startWorkers() {
	for i := 0; i < s.workerCount; i++ {
		go s.worker()
	}
}

func (s *TaskService) worker() {
	ctx := context.Background()
	for {
		// Blocking pop from redis list
		result, err := s.redisClient.BLPop(ctx, 0, taskQueueKey).Result()
		if err != nil {
			slog.Error("Redis BLPop error", slog.String("error", err.Error()))
			time.Sleep(time.Second) // Prevent tight loop on error
			continue
		}

		// result[0] is key, result[1] is value
		taskID := result[1]

		task, err := s.repo.FindByID(ctx, taskID)
		if err != nil {
			slog.Error("Failed to find task from queue", slog.String("task_id", taskID), slog.String("error", err.Error()))
			continue
		}

		s.processTask(task)
	}
}

func (s *TaskService) processTask(task *model.Task) {
	// Use a context with timeout for the entire task processing
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Update status to Running
	task.Status = model.TaskStatusRunning
	if err := s.repo.Update(ctx, task); err != nil {
		slog.Error("Failed to update task status to running", slog.String("task_id", task.ID.Hex()), slog.String("error", err.Error()))
		return
	}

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
	}

	if err := s.repo.Update(ctx, task); err != nil {
		slog.Error("Failed to update task result", slog.String("task_id", task.ID.Hex()), slog.String("error", err.Error()))
	}
}

func (s *TaskService) CreateTask(ctx context.Context, taskType model.TaskType, ruleID, target string) (*model.Task, error) {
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

func (s *TaskService) GetTask(ctx context.Context, id string) (*model.Task, error) {
	return s.repo.FindByID(ctx, id)
}
