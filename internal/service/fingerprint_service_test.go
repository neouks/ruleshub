package service

import (
	"testing"

	"ruleshub/internal/model"
)

func TestApplyFingerprintUpdate_PreservesOmittedFields(t *testing.T) {
	fp := &model.Fingerprint{
		Name:      "old-name",
		DSL:       []string{"contains(body, 'old')"},
		Tags:      []string{"cms", "web"},
		Path:      []string{"/login"},
		Condition: "and",
	}

	name := "new-name"
	dsl := []string{"contains(body, 'new')"}
	applyFingerprintUpdate(fp, FingerprintUpdateInput{
		Name: &name,
		DSL:  &dsl,
	})

	if fp.Name != name {
		t.Fatalf("Name = %q, want %q", fp.Name, name)
	}
	if len(fp.DSL) != 1 || fp.DSL[0] != dsl[0] {
		t.Fatalf("DSL = %v, want %v", fp.DSL, dsl)
	}
	if len(fp.Tags) != 2 || fp.Tags[0] != "cms" || fp.Tags[1] != "web" {
		t.Fatalf("Tags should be preserved, got %v", fp.Tags)
	}
	if len(fp.Path) != 1 || fp.Path[0] != "/login" {
		t.Fatalf("Path should be preserved, got %v", fp.Path)
	}
	if fp.Condition != "and" {
		t.Fatalf("Condition should be preserved, got %q", fp.Condition)
	}
}

func TestApplyFingerprintUpdate_AllowsExplicitEmptySlices(t *testing.T) {
	fp := &model.Fingerprint{
		Name:      "name",
		DSL:       []string{"contains(body, 'x')"},
		Tags:      []string{"tag"},
		Path:      []string{"/"},
		Condition: "and",
	}

	emptyTags := []string{}
	emptyPath := []string{}
	condition := ""
	applyFingerprintUpdate(fp, FingerprintUpdateInput{
		Tags:      &emptyTags,
		Path:      &emptyPath,
		Condition: &condition,
	})

	if len(fp.Tags) != 0 {
		t.Fatalf("Tags = %v, want empty", fp.Tags)
	}
	if len(fp.Path) != 0 {
		t.Fatalf("Path = %v, want empty", fp.Path)
	}
	if fp.Condition != "or" {
		t.Fatalf("Condition = %q, want default or", fp.Condition)
	}
}
