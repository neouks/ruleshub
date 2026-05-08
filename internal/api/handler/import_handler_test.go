package handler

import (
	"bytes"
	"ruleshub/internal/model"
	"strings"
	"testing"
)

func TestBuildFingerprintExportYAML_UsesDoubleQuotedSequences(t *testing.T) {
	fps := []*model.Fingerprint{
		{
			Name: "mobileiron",
			DSL: []string{
				"title('MobileIron User Portal: Sign In')",
			},
			Path: []string{
				"/mobileiron/login",
			},
		},
	}

	data, err := buildFingerprintExportYAML(fps)
	if err != nil {
		t.Fatalf("buildFingerprintExportYAML failed: %v", err)
	}

	out := string(data)
	if strings.Contains(out, "''MobileIron User Portal: Sign In''") {
		t.Fatalf("unexpected doubled single quotes in output:\n%s", out)
	}
	if !strings.Contains(out, "- \"title('MobileIron User Portal: Sign In')\"") {
		t.Fatalf("dsl should be exported as double-quoted YAML string, got:\n%s", out)
	}
	if !strings.Contains(out, "- \"/mobileiron/login\"") {
		t.Fatalf("path should be exported as double-quoted YAML string, got:\n%s", out)
	}
}

func TestBuildFingerprintExportYAML_ConditionAND(t *testing.T) {
	fps := []*model.Fingerprint{
		{
			Name:      "test-fp",
			DSL:       []string{"contains(body, 'test')", "contains(body, 'ok')"},
			Condition: "and",
		},
	}

	data, err := buildFingerprintExportYAML(fps)
	if err != nil {
		t.Fatalf("buildFingerprintExportYAML failed: %v", err)
	}

	out := string(data)
	if !strings.Contains(out, "condition: and") {
		t.Fatalf("expected condition: and in export output, got:\n%s", out)
	}
}

func TestReadAllWithLimit(t *testing.T) {
	okPayload := bytes.NewBufferString("12345")
	data, err := readAllWithLimit(okPayload, 5)
	if err != nil {
		t.Fatalf("readAllWithLimit should not fail within limit: %v", err)
	}
	if string(data) != "12345" {
		t.Fatalf("unexpected payload: %s", string(data))
	}

	overflowPayload := bytes.NewBufferString("123456")
	if _, err := readAllWithLimit(overflowPayload, 5); err == nil {
		t.Fatalf("readAllWithLimit should fail when payload exceeds limit")
	}
}

func TestBuildDictionaryExportFilename(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "normal", input: "common-passwords", expected: "common-passwords.txt"},
		{name: "sanitize slash", input: "common/passwords", expected: "common_passwords.txt"},
		{name: "already txt", input: "dict.txt", expected: "dict.txt"},
		{name: "empty fallback", input: "   ", expected: "dictionary.txt"},
		{name: "non ascii fallback", input: "中文 字典", expected: "dictionary.txt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildDictionaryExportFilename(tt.input); got != tt.expected {
				t.Fatalf("buildDictionaryExportFilename() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestBuildDictionaryExportText(t *testing.T) {
	dictWithContent := &model.Dictionary{
		Content: []string{" actuator ", "", "gateway/actuator"},
	}
	got := buildDictionaryExportText(dictWithContent)
	expected := " actuator \n\ngateway/actuator"
	if got != expected {
		t.Fatalf("buildDictionaryExportText(content) = %q", got)
	}

	dictWithContentText := &model.Dictionary{
		ContentText: "actuator\r\ngateway/actuator\n\n",
	}
	got = buildDictionaryExportText(dictWithContentText)
	if got != dictWithContentText.ContentText {
		t.Fatalf("buildDictionaryExportText(content_text) = %q", got)
	}

	if got = buildDictionaryExportText(nil); got != "" {
		t.Fatalf("buildDictionaryExportText(nil) = %q, want empty", got)
	}
}
