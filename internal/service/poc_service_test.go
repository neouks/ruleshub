package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNormalizePOCFilePath(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		template string
		wantPath string
	}{
		{
			name:     "empty file path",
			filePath: "",
			template: "CVE-2026-0001",
			wantPath: "",
		},
		{
			name:     "category path appends template filename",
			filePath: "Web应用漏洞/泛微",
			template: "CVE-2026-0001",
			wantPath: "Web应用漏洞/泛微/CVE-2026-0001.yaml",
		},
		{
			name:     "full yaml path keeps original",
			filePath: "Web应用漏洞/泛微/custom-name.yaml",
			template: "CVE-2026-0001",
			wantPath: "Web应用漏洞/泛微/custom-name.yaml",
		},
		{
			name:     "normalize relative segments",
			filePath: "Web应用漏洞/../OA产品漏洞/泛微",
			template: "CVE-2026-0001",
			wantPath: "OA产品漏洞/泛微/CVE-2026-0001.yaml",
		},
		{
			name:     "sanitize template id for filename",
			filePath: "Web应用漏洞/泛微",
			template: "CVE/2026:0001",
			wantPath: "Web应用漏洞/泛微/CVE_2026_0001.yaml",
		},
		{
			name:     "reject traversal path",
			filePath: "../../etc/passwd",
			template: "CVE-2026-0001",
			wantPath: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizePOCFilePath(tt.filePath, tt.template)
			if got != tt.wantPath {
				t.Fatalf("normalizePOCFilePath() = %q, want %q", got, tt.wantPath)
			}
		})
	}
}

func TestExtractPOCCategories(t *testing.T) {
	filePaths := []string{
		"OA产品漏洞/泛微/CVE-2026-0001.yaml",
		"OA产品漏洞/泛微/CVE-2026-0002.yaml",
		"Web应用漏洞/中间件/test.yml",
		"Web应用漏洞/中间件",
		"root.yaml",
		"",
		"../../etc/passwd",
	}

	got := extractPOCCategories(filePaths)
	want := []string{
		"OA产品漏洞/泛微",
		"Web应用漏洞/中间件",
	}

	if len(got) != len(want) {
		t.Fatalf("extractPOCCategories() len = %d, want %d, got=%v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("extractPOCCategories()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestFilterPOCCategoriesByKeyword(t *testing.T) {
	categories := []string{
		"OA产品漏洞/泛微",
		"Web应用漏洞/Struts",
		"网络设备漏洞/H3C",
	}

	got := filterPOCCategoriesByKeyword(categories, "漏洞")
	if len(got) != 3 {
		t.Fatalf("filter by 漏洞 should keep 3 items, got=%v", got)
	}

	got = filterPOCCategoriesByKeyword(categories, "h3c")
	if len(got) != 1 || got[0] != "网络设备漏洞/H3C" {
		t.Fatalf("filter by h3c failed, got=%v", got)
	}

	got = filterPOCCategoriesByKeyword(categories, "struts")
	if len(got) != 1 || got[0] != "Web应用漏洞/Struts" {
		t.Fatalf("filter by struts failed, got=%v", got)
	}

	got = filterPOCCategoriesByKeyword(categories, "not-found")
	if len(got) != 0 {
		t.Fatalf("filter by not-found should be empty, got=%v", got)
	}
}

func TestNormalizePOCCategoryPath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "normal category", input: "OA产品漏洞/泛微", expected: "OA产品漏洞/泛微"},
		{name: "category with yaml file", input: "OA产品漏洞/泛微/CVE-2026-0001.yaml", expected: "OA产品漏洞/泛微"},
		{name: "relative cleanup", input: "./Web应用漏洞/../OA产品漏洞/泛微", expected: "OA产品漏洞/泛微"},
		{name: "invalid traversal", input: "../../etc/passwd", expected: ""},
		{name: "empty", input: "", expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizePOCCategoryPath(tt.input)
			if got != tt.expected {
				t.Fatalf("normalizePOCCategoryPath() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestMergePOCCategories(t *testing.T) {
	left := []string{"OA产品漏洞/泛微", "Web应用漏洞/Struts"}
	right := []string{"Web应用漏洞/Struts", "网络设备漏洞/H3C"}

	got := mergePOCCategories(left, right)
	want := []string{"OA产品漏洞/泛微", "Web应用漏洞/Struts", "网络设备漏洞/H3C"}
	if len(got) != len(want) {
		t.Fatalf("mergePOCCategories() len = %d, want %d, got=%v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("mergePOCCategories()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestDiffMissingFilePaths(t *testing.T) {
	remote := []string{
		"http/cves/2026/a.yaml",
		"http/cves/2026/b.yaml",
		"http/cves/2026/a.yaml",
		`http\cves\2026\c.yaml`,
	}
	local := []string{
		"http/cves/2026/a.yaml",
	}

	got := diffMissingFilePaths(remote, local)
	want := []string{
		"http/cves/2026/b.yaml",
		"http/cves/2026/c.yaml",
	}
	if len(got) != len(want) {
		t.Fatalf("diffMissingFilePaths() len = %d, want %d, got=%v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("diffMissingFilePaths()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestNormalizeNucleiTemplateSeverities(t *testing.T) {
	got, err := normalizeNucleiTemplateSeverities(nil)
	if err != nil {
		t.Fatalf("normalizeNucleiTemplateSeverities(nil) error = %v", err)
	}
	want := []string{"critical", "high", "medium", "low"}
	if len(got) != len(want) {
		t.Fatalf("normalizeNucleiTemplateSeverities(nil) len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("normalizeNucleiTemplateSeverities(nil)[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	got, err = normalizeNucleiTemplateSeverities([]string{"high", "info", "HIGH", " unknown "})
	if err != nil {
		t.Fatalf("normalizeNucleiTemplateSeverities(valid) error = %v", err)
	}
	want = []string{"high", "info", "unknown"}
	if len(got) != len(want) {
		t.Fatalf("normalizeNucleiTemplateSeverities(valid) len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("normalizeNucleiTemplateSeverities(valid)[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	if _, err := normalizeNucleiTemplateSeverities([]string{"", "foo", "  "}); !errors.Is(err, ErrInvalidNucleiTemplateSeverity) {
		t.Fatalf("normalizeNucleiTemplateSeverities(invalid) error = %v, want %v", err, ErrInvalidNucleiTemplateSeverity)
	}
}

func TestIsAllowedNucleiTemplateSeverity(t *testing.T) {
	allowed := buildNucleiTemplateSeveritySet([]string{"critical", "info"})
	tests := []struct {
		severity string
		want     bool
	}{
		{severity: "critical", want: true},
		{severity: "info", want: true},
		{severity: "High", want: false},
		{severity: " medium ", want: false},
		{severity: "LOW", want: false},
		{severity: "unknown", want: false},
		{severity: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.severity, func(t *testing.T) {
			got := isAllowedNucleiTemplateSeverity(tt.severity, allowed)
			if got != tt.want {
				t.Fatalf("isAllowedNucleiTemplateSeverity(%q) = %v, want %v", tt.severity, got, tt.want)
			}
		})
	}
}

func TestListPOCs_InvalidCategory(t *testing.T) {
	s := &POCService{}

	_, _, err := s.ListPOCs(
		context.Background(),
		1,
		20,
		"",
		"",
		"../../etc/passwd",
		nil,
		nil,
		"",
		"",
		"",
		"",
		-1,
	)
	if !errors.Is(err, ErrInvalidPOCCategory) {
		t.Fatalf("ListPOCs() error = %v, want %v", err, ErrInvalidPOCCategory)
	}
}

func TestUpdatePOCCategory_InvalidCategory(t *testing.T) {
	s := &POCService{}

	_, _, err := s.UpdatePOCCategory(context.Background(), "../../etc/passwd", "safe/path")
	if !errors.Is(err, ErrInvalidPOCCategory) {
		t.Fatalf("UpdatePOCCategory() error = %v, want %v", err, ErrInvalidPOCCategory)
	}

	_, _, err = s.UpdatePOCCategory(context.Background(), "safe/path", "../../etc/passwd")
	if !errors.Is(err, ErrInvalidPOCCategory) {
		t.Fatalf("UpdatePOCCategory() error = %v, want %v", err, ErrInvalidPOCCategory)
	}
}

func TestDeletePOCCategory_InvalidCategory(t *testing.T) {
	s := &POCService{}

	_, _, err := s.DeletePOCCategory(context.Background(), "../../etc/passwd")
	if !errors.Is(err, ErrInvalidPOCCategory) {
		t.Fatalf("DeletePOCCategory() error = %v, want %v", err, ErrInvalidPOCCategory)
	}
}

func TestNormalizePOCShareExpireDuration(t *testing.T) {
	d, err := normalizePOCShareExpireDuration(nil)
	if err != nil {
		t.Fatalf("normalizePOCShareExpireDuration(nil) error = %v", err)
	}
	if d != 6*time.Hour {
		t.Fatalf("normalizePOCShareExpireDuration(nil) = %v, want %v", d, 6*time.Hour)
	}

	h := 12
	d, err = normalizePOCShareExpireDuration(&h)
	if err != nil {
		t.Fatalf("normalizePOCShareExpireDuration(12) error = %v", err)
	}
	if d != 12*time.Hour {
		t.Fatalf("normalizePOCShareExpireDuration(12) = %v, want %v", d, 12*time.Hour)
	}

	zero := 0
	_, err = normalizePOCShareExpireDuration(&zero)
	if !errors.Is(err, ErrInvalidPOCShareExpireHours) {
		t.Fatalf("normalizePOCShareExpireDuration(0) error = %v, want %v", err, ErrInvalidPOCShareExpireHours)
	}
}
