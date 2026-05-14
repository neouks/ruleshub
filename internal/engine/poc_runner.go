package engine

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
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
		BinaryPath: "./config/nuclei_darwin_arm64",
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
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	templatePath, cleanup, err := writeTempPOCTemplate(templateContent)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	binaryPath := strings.TrimSpace(r.BinaryPath)
	if binaryPath == "" {
		binaryPath = "./config/nuclei_darwin_arm64"
	}
	cmd := exec.CommandContext(ctx, binaryPath, "-j", "--stats", "-duc", "-u", target, "-t", templatePath)
	output, err := cmd.CombinedOutput()
	result := parseNucleiJSONOutput(output)
	if err != nil {
		result.ConsoleOutput = strings.TrimSpace(string(output))
		if result.ConsoleOutput == "" {
			result.ConsoleOutput = fmt.Sprintf("Execution failed: %v", err)
		}
		return result, nil
	}
	result.ConsoleOutput = strings.TrimSpace(string(output))
	return result, nil
}

func writeTempPOCTemplate(templateContent string) (string, func(), error) {
	dir, err := os.MkdirTemp("", "ruleshub-poc-*")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() {
		_ = os.RemoveAll(dir)
	}

	path := filepath.Join(dir, "template.yaml")
	if err := os.WriteFile(path, []byte(templateContent), 0600); err != nil {
		cleanup()
		return "", func() {}, err
	}
	return path, cleanup, nil
}

func parseNucleiJSONOutput(output []byte) *POCScanResult {
	result := &POCScanResult{
		Matched:       false,
		ConsoleOutput: strings.TrimSpace(string(output)),
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	// Nuclei request/response fields can be large.
	scanner.Buffer(make([]byte, 0, 64*1024), 20*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "{") {
			continue
		}

		var item map[string]interface{}
		if err := json.Unmarshal([]byte(line), &item); err != nil {
			continue
		}
		result.RawJSON = append(result.RawJSON, item)

		matcherStatus, ok := readBool(item, "matcher-status")
		if !ok {
			continue
		}
		result.MatcherStatus = &matcherStatus
		result.Matched = matcherStatus
		result.MatchedAt = readString(item, "matched-at")
		result.HTTPRequest = readString(item, "request")
		result.HTTPResponse = readString(item, "response")
		result.Timestamp = readString(item, "timestamp")
		result.Duration = readString(item, "duration")
		result.Matchers = readStringSlice(item, "matcher-name", "matcher_name", "matchers")
		break
	}
	return result
}

func readBool(item map[string]interface{}, key string) (bool, bool) {
	value, ok := item[key]
	if !ok {
		return false, false
	}
	switch typed := value.(type) {
	case bool:
		return typed, true
	case string:
		switch strings.ToLower(strings.TrimSpace(typed)) {
		case "true":
			return true, true
		case "false":
			return false, true
		}
	}
	return false, false
}

func readString(item map[string]interface{}, key string) string {
	value, ok := item[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	default:
		return fmt.Sprint(typed)
	}
}

func readStringSlice(item map[string]interface{}, keys ...string) []string {
	for _, key := range keys {
		value, ok := item[key]
		if !ok || value == nil {
			continue
		}
		switch typed := value.(type) {
		case []string:
			return typed
		case []interface{}:
			out := make([]string, 0, len(typed))
			for _, one := range typed {
				out = append(out, fmt.Sprint(one))
			}
			return out
		case string:
			if typed == "" {
				return nil
			}
			return []string{typed}
		default:
			return []string{fmt.Sprint(typed)}
		}
	}
	return nil
}
