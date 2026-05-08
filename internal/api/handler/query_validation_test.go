package handler

import "testing"

func TestNormalizePagination(t *testing.T) {
	page, pageSize, err := normalizePagination(0, 0)
	if err != nil {
		t.Fatalf("normalizePagination default failed: %v", err)
	}
	if page != defaultQueryPage || pageSize != defaultQueryPageSize {
		t.Fatalf("normalizePagination default = (%d,%d)", page, pageSize)
	}

	if _, _, err := normalizePagination(-1, 10); err == nil {
		t.Fatalf("negative page should fail")
	}
	if _, _, err := normalizePagination(1, maxQueryPageSize+1); err == nil {
		t.Fatalf("oversized page_size should fail")
	}
}

func TestNormalizeSortField(t *testing.T) {
	field, err := normalizeSortField("name", map[string]string{"name": "info.name"})
	if err != nil {
		t.Fatalf("normalizeSortField failed: %v", err)
	}
	if field != "info.name" {
		t.Fatalf("normalizeSortField = %q", field)
	}

	if _, err := normalizeSortField("$where", map[string]string{"name": "info.name"}); err == nil {
		t.Fatalf("unsupported sort field should fail")
	}
}

func TestNormalizeDateRange(t *testing.T) {
	if _, _, err := normalizeDateRange("2026-04-01", "2026-04-30"); err != nil {
		t.Fatalf("valid date range failed: %v", err)
	}
	if _, _, err := normalizeDateRange("2026-99-01", ""); err == nil {
		t.Fatalf("invalid start date should fail")
	}
	if _, _, err := normalizeDateRange("2026-04-30", "2026-04-01"); err == nil {
		t.Fatalf("reversed date range should fail")
	}
}
