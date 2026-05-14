package application

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"ruleshub/internal/scan/domain"
)

const defaultCommandTimeout = 2 * time.Minute

type ToolExecutor interface {
	Execute(ctx context.Context, req ToolExecutionRequest) ToolExecutionResult
}

type ToolExecutionRequest struct {
	TaskID  string
	Step    domain.WorkflowStep
	Tool    *domain.ToolDefinition
	Targets []string
}

type ToolExecutionResult struct {
	Findings []domain.ScanFinding
	Error    error
}

type RegistryExecutor struct {
	pocProvider         POCProvider
	fingerprintProvider FingerprintProvider
	dictionaryProvider  DictionaryProvider
	commandRunner       CommandRunner
}

func NewRegistryExecutor(pocProvider POCProvider, fingerprintProvider FingerprintProvider, dictionaryProvider DictionaryProvider, commandRunner CommandRunner) *RegistryExecutor {
	if commandRunner == nil {
		commandRunner = &ExecCommandRunner{}
	}
	return &RegistryExecutor{
		pocProvider:         pocProvider,
		fingerprintProvider: fingerprintProvider,
		dictionaryProvider:  dictionaryProvider,
		commandRunner:       commandRunner,
	}
}

func (e *RegistryExecutor) Execute(ctx context.Context, req ToolExecutionRequest) ToolExecutionResult {
	if req.Tool == nil {
		return ToolExecutionResult{Error: fmt.Errorf("tool definition is required")}
	}
	if req.Tool.Status != domain.ToolStatusEnabled {
		return ToolExecutionResult{Error: fmt.Errorf("tool %s is not enabled", req.Tool.Name)}
	}

	switch req.Tool.Type {
	case domain.ToolTypeFingerprint:
		return e.executeFingerprint(ctx, req)
	case domain.ToolTypeDirectory:
		return e.executeDirectory(ctx, req)
	case domain.ToolTypePOC:
		return e.executePOC(ctx, req)
	case domain.ToolTypeCommand:
		return e.executeCommand(ctx, req)
	default:
		return ToolExecutionResult{Error: fmt.Errorf("unsupported scan tool type: %s", req.Tool.Type)}
	}
}

func (e *RegistryExecutor) executeFingerprint(ctx context.Context, req ToolExecutionRequest) ToolExecutionResult {
	if e.fingerprintProvider == nil {
		return ToolExecutionResult{Error: fmt.Errorf("fingerprint provider is not configured")}
	}

	keyword := stringOption(req.Step.Options, "keyword")
	limit := intOption(req.Step.Options, "limit", 20)
	if limit <= 0 || limit > 200 {
		limit = 20
	}

	fps, _, err := e.fingerprintProvider.ListFingerprints(ctx, 1, int64(limit), keyword, "", -1)
	if err != nil {
		return ToolExecutionResult{Error: err}
	}
	if len(fps) == 0 {
		return ToolExecutionResult{}
	}

	findings := make([]domain.ScanFinding, 0)
	for _, target := range req.Targets {
		for _, fp := range fps {
			matched, err := e.fingerprintProvider.TestFingerprint(ctx, fp.ID.Hex(), target)
			if err != nil {
				slog.Debug("fingerprint scan failed", slog.String("fingerprint", fp.Name), slog.String("target", target), slog.String("error", err.Error()))
				continue
			}
			if !matched {
				continue
			}
			findings = append(findings, domain.ScanFinding{
				Kind:      domain.ResultKindFingerprint,
				Target:    target,
				Title:     fp.Name,
				Source:    req.Tool.Name,
				Evidence:  strings.Join(fp.DSL, "\n"),
				Metadata:  map[string]interface{}{"fingerprint_id": fp.ID.Hex(), "tags": fp.Tags},
				CreatedAt: time.Now(),
			})
		}
	}
	return ToolExecutionResult{Findings: findings}
}

func (e *RegistryExecutor) executeDirectory(ctx context.Context, req ToolExecutionRequest) ToolExecutionResult {
	words, err := e.resolveDictionaryWords(ctx, req.Step.Options)
	if err != nil {
		return ToolExecutionResult{Error: err}
	}
	if len(words) == 0 {
		words = []string{"admin", "login", "api"}
	}

	maxWords := intOption(req.Step.Options, "max_words", 50)
	if maxWords <= 0 || maxWords > 500 {
		maxWords = 50
	}
	if len(words) > maxWords {
		words = words[:maxWords]
	}

	findings := make([]domain.ScanFinding, 0, len(req.Targets)*len(words))
	for _, target := range req.Targets {
		for _, word := range words {
			word = strings.Trim(strings.TrimSpace(word), "/")
			if word == "" {
				continue
			}
			findings = append(findings, domain.ScanFinding{
				Kind:      domain.ResultKindDirectory,
				Target:    joinURLPath(target, word),
				Title:     word,
				Source:    req.Tool.Name,
				Evidence:  "candidate directory from dictionary",
				Metadata:  map[string]interface{}{"word": word},
				CreatedAt: time.Now(),
			})
		}
	}
	return ToolExecutionResult{Findings: findings}
}

func (e *RegistryExecutor) executePOC(ctx context.Context, req ToolExecutionRequest) ToolExecutionResult {
	if e.pocProvider == nil {
		return ToolExecutionResult{Error: fmt.Errorf("poc provider is not configured")}
	}

	category := stringOption(req.Step.Options, "category")
	idKeyword := stringOption(req.Step.Options, "id_keyword")
	nameKeyword := stringOption(req.Step.Options, "name_keyword")
	keyword := strings.TrimSpace(strings.Join([]string{idKeyword, nameKeyword}, " "))
	severities := stringSliceOption(req.Step.Options, "severities")
	limit := intOption(req.Step.Options, "limit", 20)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	pocs, _, err := e.pocProvider.ListPOCs(ctx, 1, int64(limit), keyword, "", category, severities, nil, "", "", "", "", -1)
	if err != nil {
		return ToolExecutionResult{Error: err}
	}
	if len(pocs) == 0 {
		return ToolExecutionResult{}
	}

	findings := make([]domain.ScanFinding, 0)
	for _, target := range req.Targets {
		for _, poc := range pocs {
			result, err := e.pocProvider.TestPOC(ctx, poc.ID.Hex(), target)
			if err != nil {
				slog.Debug("poc scan failed", slog.String("poc", poc.TemplateID), slog.String("target", target), slog.String("error", err.Error()))
				continue
			}
			if result == nil || !result.Matched {
				continue
			}
			findings = append(findings, domain.ScanFinding{
				Kind:     domain.ResultKindPOC,
				Target:   target,
				Title:    poc.Info.Name,
				Severity: poc.Info.Severity,
				Source:   req.Tool.Name,
				Evidence: result.ConsoleOutput,
				Metadata: map[string]interface{}{
					"poc_id":      poc.ID.Hex(),
					"template_id": poc.TemplateID,
					"tags":        poc.Info.Tags,
				},
				CreatedAt: time.Now(),
			})
		}
	}
	return ToolExecutionResult{Findings: findings}
}

func (e *RegistryExecutor) executeCommand(ctx context.Context, req ToolExecutionRequest) ToolExecutionResult {
	if strings.TrimSpace(req.Tool.Command) == "" {
		return ToolExecutionResult{Error: fmt.Errorf("tool command is empty")}
	}
	findings := make([]domain.ScanFinding, 0, len(req.Targets))
	for _, target := range req.Targets {
		output, err := e.commandRunner.Run(ctx, req.Tool.Command, renderArgs(req.Tool.Args, target, req.Step.Options), commandTimeout(req.Step.Options))
		finding := domain.ScanFinding{
			Kind:      domain.ResultKindRaw,
			Target:    target,
			Title:     req.Tool.DisplayName,
			Source:    req.Tool.Name,
			Evidence:  output,
			CreatedAt: time.Now(),
		}
		if err != nil {
			finding.Metadata = map[string]interface{}{"error": err.Error()}
			findings = append(findings, finding)
			return ToolExecutionResult{Findings: findings, Error: err}
		}
		findings = append(findings, finding)
	}
	return ToolExecutionResult{Findings: findings}
}

func (e *RegistryExecutor) resolveDictionaryWords(ctx context.Context, options map[string]interface{}) ([]string, error) {
	if e.dictionaryProvider == nil {
		return nil, nil
	}
	dictID := stringOption(options, "dictionary_id")
	dictName := stringOption(options, "dictionary_name")

	if dictID == "" && dictName == "" {
		return nil, nil
	}

	var (
		dict *modelDictionary
		err  error
	)

	if dictID != "" {
		got, getErr := e.dictionaryProvider.GetDictionary(ctx, dictID)
		if getErr != nil {
			err = getErr
		} else if got != nil {
			dict = &modelDictionary{Content: got.Content}
		}
	}
	if dict == nil && dictName != "" {
		got, getErr := e.dictionaryProvider.GetDictionaryByName(ctx, dictName)
		if getErr != nil {
			err = getErr
		} else if got != nil {
			dict = &modelDictionary{Content: got.Content}
		}
	}
	if dict == nil {
		if err != nil {
			return nil, err
		}
		return nil, nil
	}
	return cleanWords(dict.Content), nil
}

type modelDictionary struct {
	Content []string
}

type CommandRunner interface {
	Run(ctx context.Context, command string, args []string, timeout time.Duration) (string, error)
}

type ExecCommandRunner struct{}

func (r *ExecCommandRunner) Run(ctx context.Context, command string, args []string, timeout time.Duration) (string, error) {
	if timeout <= 0 {
		timeout = defaultCommandTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, command, args...)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	err := cmd.Run()
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return output.String(), fmt.Errorf("command timed out after %s", timeout)
	}
	if err != nil {
		return output.String(), err
	}
	return output.String(), nil
}

func stringOption(options map[string]interface{}, key string) string {
	if options == nil {
		return ""
	}
	value, ok := options[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case fmt.Stringer:
		return strings.TrimSpace(typed.String())
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

func stringSliceOption(options map[string]interface{}, key string) []string {
	if options == nil {
		return nil
	}
	value, ok := options[key]
	if !ok || value == nil {
		return nil
	}
	var raw []string
	switch typed := value.(type) {
	case []string:
		raw = typed
	case []interface{}:
		for _, item := range typed {
			raw = append(raw, fmt.Sprint(item))
		}
	case string:
		raw = strings.Split(typed, ",")
	default:
		raw = strings.Split(fmt.Sprint(typed), ",")
	}
	return cleanWords(raw)
}

func intOption(options map[string]interface{}, key string, fallback int) int {
	if options == nil {
		return fallback
	}
	value, ok := options[key]
	if !ok || value == nil {
		return fallback
	}
	switch typed := value.(type) {
	case int:
		return typed
	case int32:
		return int(typed)
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(typed))
		if err == nil {
			return parsed
		}
	}
	return fallback
}

func commandTimeout(options map[string]interface{}) time.Duration {
	seconds := intOption(options, "timeout_seconds", int(defaultCommandTimeout.Seconds()))
	if seconds <= 0 {
		return defaultCommandTimeout
	}
	return time.Duration(seconds) * time.Second
}

func renderArgs(args []string, target string, options map[string]interface{}) []string {
	rendered := make([]string, 0, len(args))
	for _, arg := range args {
		next := strings.ReplaceAll(arg, "{{target}}", target)
		for key, value := range options {
			placeholder := "{{" + key + "}}"
			next = strings.ReplaceAll(next, placeholder, fmt.Sprint(value))
		}
		rendered = append(rendered, next)
	}
	return rendered
}

func cleanWords(raw []string) []string {
	seen := make(map[string]struct{})
	words := make([]string, 0, len(raw))
	for _, line := range raw {
		scanner := bufio.NewScanner(strings.NewReader(line))
		for scanner.Scan() {
			word := strings.TrimSpace(scanner.Text())
			if word == "" {
				continue
			}
			if _, exists := seen[word]; exists {
				continue
			}
			seen[word] = struct{}{}
			words = append(words, word)
		}
	}
	return words
}

func joinURLPath(base, path string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	path = strings.TrimLeft(strings.TrimSpace(path), "/")
	if base == "" {
		return path
	}
	if path == "" {
		return base
	}
	return base + "/" + path
}
