package handler

import (
	"strings"
	"testing"

	"ruleshub/internal/model"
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
