package engine

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// POCRunner implements POCScanner using external process
type POCRunner struct {
	BinaryPath string
}

func NewPOCRunner() *POCRunner {
	return &POCRunner{
		BinaryPath: "ruleshub-poc", // Default binary name, should be configurable
	}
}

// ValidateAndParse validates POC content and returns the parsed template
func (r *POCRunner) ValidateAndParse(templateContent string) (*POCTemplate, error) {
	var template POCTemplate
	if err := yaml.Unmarshal([]byte(templateContent), &template); err != nil {
		slog.Warn("POC YAML syntax error", slog.String("error", err.Error()))
		return nil, fmt.Errorf("syntax error: %w", err)
	}

	if template.Id == "" {
		slog.Warn("POC validation error: missing required field id")
		return nil, fmt.Errorf("missing required field: id")
	}

	if template.Info.Name == "" {
		slog.Warn("POC validation error: missing required field info.name", slog.String("template_id", template.Id))
		return nil, fmt.Errorf("missing required field: info.name")
	}

	validSeverities := map[string]bool{
		"critical": true, "high": true, "medium": true, "low": true, "info": true, "unknown": true,
	}
	if template.Info.Severity == "" {
		slog.Warn("POC validation error: missing required field info.severity", slog.String("template_id", template.Id))
		return nil, fmt.Errorf("missing required field: info.severity")
	}
	if !validSeverities[strings.ToLower(template.Info.Severity)] {
		slog.Warn("POC validation error: invalid severity",
			slog.String("template_id", template.Id),
			slog.String("severity", template.Info.Severity))
		return nil, fmt.Errorf("invalid severity: %s (allowed: critical, high, medium, low, info, unknown)", template.Info.Severity)
	}

	// slog.Info("POC validation passed", slog.String("template_id", template.Id), slog.String("name", template.Info.Name))
	return &template, nil
}

// Validate validates POC content
func (r *POCRunner) Validate(templateContent string) error {
	_, err := r.ValidateAndParse(templateContent)
	return err
}

// Scan executes the POC against the target using a forked process
func (r *POCRunner) Scan(target string, templateContent string) (*POCScanResult, error) {
	// 1. Prepare context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// 2. Here we would typically write the templateContent to a temporary file
	// or pass it via stdin to the binary.
	// For this architecture implementation, we define the command structure.

	// Example command construction (commented out until binary integration is finalized)
	// cmd := exec.CommandContext(ctx, r.BinaryPath, "-u", target, "-t", tempFilePath)

	// Mocking execution for now to demonstrate architecture
	// In reality, we would capture stdout/stderr and parse the result

	// Simulated check for "echo" just to show exec usage
	cmd := exec.CommandContext(ctx, "echo", "Scanning "+target)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &POCScanResult{
			Matched:       false,
			ConsoleOutput: fmt.Sprintf("Execution failed: %v", err),
		}, nil
	}

	return &POCScanResult{
		Matched:       false,
		ConsoleOutput: string(output),
	}, nil
}
