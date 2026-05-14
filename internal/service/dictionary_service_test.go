package service

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
)

func TestNormalizeDictionaryCategory(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "normal", input: "password", expected: "password"},
		{name: "trim spaces", input: "  general  ", expected: "general"},
		{name: "empty", input: "   ", expected: ""},
		{name: "slash hierarchy kept", input: "web/password", expected: "web/password"},
		{name: "backslash hierarchy kept", input: `web\password`, expected: `web\password`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeDictionaryCategory(tt.input)
			if got != tt.expected {
				t.Fatalf("normalizeDictionaryCategory() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestMergeDictionaryCategories(t *testing.T) {
	left := []string{"general", "password"}
	right := []string{"password", "token"}

	got := mergeDictionaryCategories(left, right)
	want := []string{"general", "password", "token"}
	if len(got) != len(want) {
		t.Fatalf("mergeDictionaryCategories() len = %d, want %d, got=%v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("mergeDictionaryCategories()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestFilterDictionaryCategoriesByKeyword(t *testing.T) {
	categories := []string{"general", "password", "token"}

	got := filterDictionaryCategoriesByKeyword(categories, "pass")
	if len(got) != 1 || got[0] != "password" {
		t.Fatalf("filterDictionaryCategoriesByKeyword() got=%v", got)
	}

	got = filterDictionaryCategoriesByKeyword(categories, "GEN")
	if len(got) != 1 || got[0] != "general" {
		t.Fatalf("filterDictionaryCategoriesByKeyword() got=%v", got)
	}

	got = filterDictionaryCategoriesByKeyword(categories, "none")
	if len(got) != 0 {
		t.Fatalf("filterDictionaryCategoriesByKeyword() should be empty, got=%v", got)
	}
}

func TestNormalizeDictionaryContent(t *testing.T) {
	lines, text := normalizeDictionaryContent(nil, "admin\r\nroot\n\nuser")
	if len(lines) != 3 {
		t.Fatalf("normalizeDictionaryContent(text) len = %d, want 3, lines=%v", len(lines), lines)
	}
	if text != "admin\nroot\nuser" {
		t.Fatalf("normalizeDictionaryContent(text) text = %q, want %q", text, "admin\nroot\nuser")
	}

	lines, text = normalizeDictionaryContent([]string{" admin ", "", "root"}, "")
	if len(lines) != 2 {
		t.Fatalf("normalizeDictionaryContent(lines) len = %d, want 2, lines=%v", len(lines), lines)
	}
	if text != "admin\nroot" {
		t.Fatalf("normalizeDictionaryContent(lines) text = %q, want %q", text, "admin\nroot")
	}
}

func TestNormalizeDictionaryCategory_EmptyFallsBackAtServiceBoundary(t *testing.T) {
	if got := normalizeDictionaryCategory("   "); got != "" {
		t.Fatalf("normalizeDictionaryCategory(empty) = %q, want empty", got)
	}
}

func TestUpdateDictionaryCategory_InvalidCategory(t *testing.T) {
	s := &DictionaryService{}

	_, err := s.UpdateDictionaryCategory(context.Background(), "   ", "new")
	if !errors.Is(err, ErrInvalidDictionaryCategory) {
		t.Fatalf("UpdateDictionaryCategory() error = %v, want %v", err, ErrInvalidDictionaryCategory)
	}

	_, err = s.UpdateDictionaryCategory(context.Background(), "old", "   ")
	if !errors.Is(err, ErrInvalidDictionaryCategory) {
		t.Fatalf("UpdateDictionaryCategory() error = %v, want %v", err, ErrInvalidDictionaryCategory)
	}
}

func TestDeleteDictionaryCategory_InvalidCategory(t *testing.T) {
	s := &DictionaryService{}

	err := s.DeleteDictionaryCategory(context.Background(), "   ")
	if !errors.Is(err, ErrInvalidDictionaryCategory) {
		t.Fatalf("DeleteDictionaryCategory() error = %v, want %v", err, ErrInvalidDictionaryCategory)
	}
}

func TestBuildDictionaryListFilter_KeywordEscapedForRegex(t *testing.T) {
	keyword := "admin+(test)"
	filter := buildDictionaryListFilter(keyword, "")

	orClause, ok := filter["$or"].([]bson.M)
	if !ok || len(orClause) != 3 {
		t.Fatalf("buildDictionaryListFilter() $or malformed, got=%v", filter["$or"])
	}

	expected := regexp.QuoteMeta(keyword)
	for _, item := range orClause {
		for _, value := range item {
			fieldFilter, ok := value.(bson.M)
			if !ok {
				t.Fatalf("field filter malformed, got=%T", value)
			}
			gotRegex, ok := fieldFilter["$regex"].(string)
			if !ok {
				t.Fatalf("$regex malformed, got=%T", fieldFilter["$regex"])
			}
			if gotRegex != expected {
				t.Fatalf("$regex = %q, want %q", gotRegex, expected)
			}
		}
	}
}
