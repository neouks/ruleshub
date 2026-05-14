package application

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"ruleshub/internal/scan/domain"
	"ruleshub/internal/scan/infrastructure"
)

const (
	defaultWorkflowMode = "pipeline"
	scanWorkerCount     = 2
)

type Service struct {
	taskRepo *infrastructure.TaskRepository
	toolRepo *infrastructure.ToolRepository
	executor ToolExecutor
	queue    Queue

	startOnce sync.Once
	stopOnce  sync.Once
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
}

func NewService(taskRepo *infrastructure.TaskRepository, toolRepo *infrastructure.ToolRepository, executor ToolExecutor, queue Queue) *Service {
	if queue == nil {
		queue = NewMemoryQueue(100)
	}
	return &Service{
		taskRepo: taskRepo,
		toolRepo: toolRepo,
		executor: executor,
		queue:    queue,
	}
}

func (s *Service) Start() {
	s.startOnce.Do(func() {
		s.ctx, s.cancel = context.WithCancel(context.Background())
		for i := 0; i < scanWorkerCount; i++ {
			s.wg.Add(1)
			go s.worker(s.ctx, i)
		}
	})
}

func (s *Service) Stop(ctx context.Context) error {
	var stopErr error
	s.stopOnce.Do(func() {
		if s.cancel != nil {
			s.cancel()
		}
		if s.queue != nil {
			s.queue.Close()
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
	})
	return stopErr
}

func (s *Service) EnsureDefaultTools(ctx context.Context) error {
	return s.toolRepo.UpsertDefaults(ctx, defaultTools())
}

func (s *Service) ListTools(ctx context.Context, status domain.ToolStatus) ([]*domain.ToolDefinition, error) {
	return s.toolRepo.List(ctx, status)
}

func (s *Service) CreateTool(ctx context.Context, input domain.CreateToolInput) (*domain.ToolDefinition, error) {
	name := normalizeToolName(input.Name)
	if name == "" {
		return nil, fmt.Errorf("tool name is required")
	}
	if input.Type == "" {
		input.Type = domain.ToolTypeCommand
	}
	if input.Type != domain.ToolTypeCommand &&
		input.Type != domain.ToolTypeFingerprint &&
		input.Type != domain.ToolTypeDirectory &&
		input.Type != domain.ToolTypePOC {
		return nil, fmt.Errorf("invalid tool type: %s", input.Type)
	}
	if input.Status == "" {
		input.Status = domain.ToolStatusEnabled
	}
	if input.Status != domain.ToolStatusEnabled && input.Status != domain.ToolStatusDisabled && input.Status != domain.ToolStatusUnloaded {
		return nil, fmt.Errorf("invalid tool status: %s", input.Status)
	}
	if input.Type == domain.ToolTypeCommand && strings.TrimSpace(input.Command) == "" {
		return nil, fmt.Errorf("command is required for command tools")
	}

	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" {
		displayName = name
	}
	tool := &domain.ToolDefinition{
		Name:        name,
		DisplayName: displayName,
		Type:        input.Type,
		Status:      input.Status,
		Command:     strings.TrimSpace(input.Command),
		Args:        cleanStrings(input.Args),
		Version:     strings.TrimSpace(input.Version),
		Description: strings.TrimSpace(input.Description),
		Options:     input.Options,
	}
	return s.toolRepo.Upsert(ctx, tool)
}

func (s *Service) SetToolStatus(ctx context.Context, name string, status domain.ToolStatus) (*domain.ToolDefinition, error) {
	if status != domain.ToolStatusEnabled && status != domain.ToolStatusDisabled && status != domain.ToolStatusUnloaded {
		return nil, fmt.Errorf("invalid tool status: %s", status)
	}
	return s.toolRepo.UpdateStatus(ctx, name, status)
}

func (s *Service) CreateTask(ctx context.Context, input domain.CreateTaskInput) (*domain.Task, error) {
	task, err := s.buildTask(ctx, input)
	if err != nil {
		return nil, err
	}
	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, err
	}
	if err := s.queue.Push(ctx, task.ID.Hex()); err != nil {
		task.Status = domain.TaskStatusFailed
		task.Error = "failed to queue scan task"
		_ = s.taskRepo.Update(ctx, task)
		return nil, err
	}
	return task, nil
}

func (s *Service) ListTasks(ctx context.Context, page, pageSize int64, status domain.TaskStatus, keyword string) ([]*domain.Task, int64, error) {
	return s.taskRepo.Find(ctx, domain.TaskFilter{
		Status:   status,
		Keyword:  keyword,
		Page:     page,
		PageSize: pageSize,
	})
}

func (s *Service) GetTask(ctx context.Context, id string) (*domain.Task, error) {
	return s.taskRepo.FindByID(ctx, id)
}

func (s *Service) worker(ctx context.Context, workerID int) {
	defer s.wg.Done()
	for {
		taskID, err := s.queue.Pop(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("scan queue pop failed", slog.Int("worker_id", workerID), slog.String("error", err.Error()))
			continue
		}
		task, claimed, err := s.taskRepo.ClaimPending(ctx, taskID)
		if err != nil {
			slog.Error("failed to claim scan task", slog.String("task_id", taskID), slog.String("error", err.Error()))
			continue
		}
		if !claimed || task == nil {
			continue
		}
		s.runTask(ctx, task)
	}
}

func (s *Service) runTask(ctx context.Context, task *domain.Task) {
	if task == nil {
		return
	}
	task.Status = domain.TaskStatusRunning
	stepOutputs := make(map[string][]domain.ScanFinding)
	task.Summary.TotalSteps = len(task.Workflow.Steps)

	for i := range task.Workflow.Steps {
		step := task.Workflow.Steps[i]
		if !step.Enabled {
			step.Status = domain.StepStatusSkipped
			task.Workflow.Steps[i] = step
			task.Summary.FinishedSteps++
			continue
		}

		tool, err := s.toolRepo.FindByName(ctx, step.ToolName)
		if err != nil {
			step.Status = domain.StepStatusFailed
			step.Error = err.Error()
			task.Workflow.Steps[i] = step
			task.Status = domain.TaskStatusFailed
			task.Error = err.Error()
			task.Summary.FailedSteps++
			break
		}

		stepInput := resolveStepTargets(task.Targets, step.InputFrom, stepOutputs)
		step.Status = domain.StepStatusRunning
		step.Input = stepInput
		now := time.Now()
		step.StartedAt = &now
		task.Workflow.Steps[i] = step
		_ = s.taskRepo.UpdateStep(ctx, task.ID, step, task.Summary, task.Status, task.Error, nil)

		result := s.executor.Execute(ctx, ToolExecutionRequest{
			TaskID:  task.ID.Hex(),
			Step:    step,
			Tool:    tool,
			Targets: stepInput,
		})

		end := time.Now()
		step.EndedAt = &end
		step.Output = result.Findings
		if result.Error != nil {
			step.Status = domain.StepStatusFailed
			step.Error = result.Error.Error()
			task.Status = domain.TaskStatusFailed
			task.Error = result.Error.Error()
			task.Summary.FailedSteps++
		} else {
			step.Status = domain.StepStatusCompleted
			task.Summary.FinishedSteps++
		}
		task.Workflow.Steps[i] = step
		stepOutputs[step.ID] = result.Findings
		task.Summary = summarizeTask(task)
		_ = s.taskRepo.UpdateStep(ctx, task.ID, step, task.Summary, task.Status, task.Error, nil)

		if result.Error != nil {
			break
		}
	}

	if task.Status != domain.TaskStatusFailed && task.Status != domain.TaskStatusStopped {
		task.Status = domain.TaskStatusCompleted
		task.Error = ""
	}
	task.Summary = summarizeTask(task)
	if err := s.taskRepo.Finish(ctx, task); err != nil {
		slog.Error("failed to finish scan task", slog.String("task_id", task.ID.Hex()), slog.String("error", err.Error()))
	}
}

func (s *Service) buildTask(ctx context.Context, input domain.CreateTaskInput) (*domain.Task, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("task name is required")
	}

	targets := normalizeTargets(input.Targets)
	if len(targets) == 0 {
		return nil, fmt.Errorf("at least one target is required")
	}

	if len(input.Workflow.Steps) == 0 {
		return nil, fmt.Errorf("workflow steps are required")
	}

	steps := make([]domain.WorkflowStep, 0, len(input.Workflow.Steps))
	for index, rawStep := range input.Workflow.Steps {
		toolName := strings.TrimSpace(rawStep.ToolName)
		if toolName == "" {
			return nil, fmt.Errorf("workflow step %d tool_name is required", index+1)
		}
		tool, err := s.toolRepo.FindByName(ctx, toolName)
		if err != nil {
			return nil, fmt.Errorf("tool %s not found: %w", toolName, err)
		}
		if tool.Status != domain.ToolStatusEnabled {
			return nil, fmt.Errorf("tool %s is not enabled", toolName)
		}

		enabled := true
		if rawStep.Enabled != nil {
			enabled = *rawStep.Enabled
		}
		stepID := strings.TrimSpace(rawStep.ID)
		if stepID == "" {
			stepID = fmt.Sprintf("step-%d", index+1)
		}
		steps = append(steps, domain.WorkflowStep{
			ID:        stepID,
			Name:      tool.DisplayName,
			ToolName:  tool.Name,
			ToolType:  tool.Type,
			Enabled:   enabled,
			InputFrom: cleanStrings(rawStep.InputFrom),
			Options:   rawStep.Options,
			Status:    domain.StepStatusPending,
		})
	}

	mode := strings.TrimSpace(input.Workflow.Mode)
	if mode == "" {
		mode = defaultWorkflowMode
	}
	return &domain.Task{
		Name:    name,
		Targets: targets,
		Status:  domain.TaskStatusPending,
		Workflow: domain.Workflow{
			Mode:  mode,
			Steps: steps,
		},
		Summary: domain.ResultSummary{
			Targets:    len(targets),
			TotalSteps: len(steps),
		},
	}, nil
}

func defaultTools() []*domain.ToolDefinition {
	return []*domain.ToolDefinition{
		{
			Name:        "fingerprint_builtin",
			DisplayName: "指纹识别",
			Type:        domain.ToolTypeFingerprint,
			Status:      domain.ToolStatusEnabled,
			Description: "调用内置指纹规则，对目标进行产品识别。",
			Options: []domain.ToolOptionDefinition{
				{Key: "keyword", Label: "规则关键字", Type: "string", Required: false},
				{Key: "limit", Label: "规则数量", Type: "number", Default: 20, Required: false},
			},
		},
		{
			Name:        "directory_builtin",
			DisplayName: "目录发现",
			Type:        domain.ToolTypeDirectory,
			Status:      domain.ToolStatusEnabled,
			Description: "从字典读取路径候选项，输出可供后续步骤使用的资产路径。",
			Options: []domain.ToolOptionDefinition{
				{Key: "dictionary_id", Label: "字典ID", Type: "string", Dictionary: true, Required: false},
				{Key: "dictionary_name", Label: "字典名称", Type: "string", Dictionary: true, Required: false},
				{Key: "max_words", Label: "最大字典数", Type: "number", Default: 50, Required: false},
			},
		},
		{
			Name:        "poc_builtin",
			DisplayName: "POC验证",
			Type:        domain.ToolTypePOC,
			Status:      domain.ToolStatusEnabled,
			Description: "按分类、关键字和风险等级选取 POC，并对上游目标执行验证。",
			Options: []domain.ToolOptionDefinition{
				{Key: "category", Label: "POC分类", Type: "string", Required: false},
				{Key: "id_keyword", Label: "ID关键字", Type: "string", Required: false},
				{Key: "name_keyword", Label: "名称关键字", Type: "string", Required: false},
				{Key: "severities", Label: "风险等级", Type: "multi_select", Required: false},
				{Key: "limit", Label: "POC数量", Type: "number", Default: 20, Required: false},
			},
		},
	}
}

func resolveStepTargets(rootTargets []string, inputFrom []string, outputs map[string][]domain.ScanFinding) []string {
	if len(inputFrom) == 0 {
		return append([]string(nil), rootTargets...)
	}
	targets := make([]string, 0)
	seen := make(map[string]struct{})
	for _, stepID := range inputFrom {
		for _, finding := range outputs[stepID] {
			target := strings.TrimSpace(finding.Target)
			if target == "" {
				continue
			}
			if _, exists := seen[target]; exists {
				continue
			}
			seen[target] = struct{}{}
			targets = append(targets, target)
		}
	}
	if len(targets) == 0 {
		return append([]string(nil), rootTargets...)
	}
	return targets
}

func summarizeTask(task *domain.Task) domain.ResultSummary {
	summary := domain.ResultSummary{
		Targets:    len(task.Targets),
		TotalSteps: len(task.Workflow.Steps),
	}
	for _, step := range task.Workflow.Steps {
		switch step.Status {
		case domain.StepStatusCompleted, domain.StepStatusSkipped:
			summary.FinishedSteps++
		case domain.StepStatusFailed:
			summary.FailedSteps++
		}
		for _, finding := range step.Output {
			switch finding.Kind {
			case domain.ResultKindAsset:
				summary.Assets++
			case domain.ResultKindFingerprint:
				summary.Fingerprints++
			case domain.ResultKindPOC:
				summary.POCMatches++
			case domain.ResultKindDirectory:
				summary.Directories++
			default:
				summary.RawFindings++
			}
		}
	}
	return summary
}

func normalizeTargets(raw []string) []string {
	return cleanStrings(raw)
}

func cleanStrings(raw []string) []string {
	seen := make(map[string]struct{})
	items := make([]string, 0, len(raw))
	for _, value := range raw {
		for _, line := range strings.Split(value, "\n") {
			item := strings.TrimSpace(line)
			if item == "" {
				continue
			}
			if _, exists := seen[item]; exists {
				continue
			}
			seen[item] = struct{}{}
			items = append(items, item)
		}
	}
	return items
}

func normalizeToolName(raw string) string {
	name := strings.ToLower(strings.TrimSpace(raw))
	name = strings.ReplaceAll(name, " ", "_")
	validName := regexp.MustCompile(`[^a-z0-9_.-]+`)
	name = validName.ReplaceAllString(name, "_")
	return strings.Trim(name, "_.-")
}
