package repository

import (
	"regexp"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"ruleshub/internal/model"
)

func TestBuildPOCFindFilter_WithCategory(t *testing.T) {
	filter := buildPOCFindFilter(model.POCFilter{
		Category: "国外产品/CMS漏洞/wordpress",
	})

	raw, ok := filter["file_path"]
	if !ok {
		t.Fatalf("expected file_path filter to exist")
	}

	filePathFilter, ok := raw.(bson.M)
	if !ok {
		t.Fatalf("expected file_path filter to be bson.M, got %T", raw)
	}

	gotRegex, ok := filePathFilter["$regex"].(string)
	if !ok {
		t.Fatalf("expected $regex to be string, got %T", filePathFilter["$regex"])
	}

	wantRegex := "^国外产品/CMS漏洞/wordpress(?:/|$)"
	if gotRegex != wantRegex {
		t.Fatalf("unexpected category regex: got=%q want=%q", gotRegex, wantRegex)
	}
}

func TestBuildPOCFindFilter_EscapesCategoryForRegex(t *testing.T) {
	filter := buildPOCFindFilter(model.POCFilter{
		Category: "a.b/c++",
	})

	filePathFilter, ok := filter["file_path"].(bson.M)
	if !ok {
		t.Fatalf("expected file_path filter to be bson.M")
	}

	gotRegex, ok := filePathFilter["$regex"].(string)
	if !ok {
		t.Fatalf("expected $regex to be string")
	}

	wantRegex := "^a\\.b/c\\+\\+(?:/|$)"
	if gotRegex != wantRegex {
		t.Fatalf("unexpected escaped regex: got=%q want=%q", gotRegex, wantRegex)
	}
}

func TestBuildPOCFindFilter_WithoutCategory(t *testing.T) {
	filter := buildPOCFindFilter(model.POCFilter{
		Keyword: "wordpress",
	})

	if _, exists := filter["file_path"]; exists {
		t.Fatalf("file_path filter should not exist when category is empty")
	}

	if _, exists := filter["$or"]; !exists {
		t.Fatalf("keyword filter should still be present")
	}
}

func TestBuildPOCFindFilter_EscapesKeywordAndContentForRegex(t *testing.T) {
	keyword := "admin+(test)"
	content := "author: a.b"
	filter := buildPOCFindFilter(model.POCFilter{
		Keyword: keyword,
		Content: content,
	})

	orClause, ok := filter["$or"].([]bson.M)
	if !ok || len(orClause) != 2 {
		t.Fatalf("keyword $or malformed, got=%v", filter["$or"])
	}
	for _, item := range orClause {
		for _, value := range item {
			fieldFilter, ok := value.(bson.M)
			if !ok {
				t.Fatalf("keyword field filter malformed, got=%T", value)
			}
			gotRegex, ok := fieldFilter["$regex"].(string)
			if !ok {
				t.Fatalf("keyword $regex malformed, got=%T", fieldFilter["$regex"])
			}
			if gotRegex != regexp.QuoteMeta(keyword) {
				t.Fatalf("keyword $regex = %q, want %q", gotRegex, regexp.QuoteMeta(keyword))
			}
		}
	}

	rawContentFilter, ok := filter["raw_content"].(bson.M)
	if !ok {
		t.Fatalf("raw_content filter malformed, got=%T", filter["raw_content"])
	}
	if gotRegex := rawContentFilter["$regex"]; gotRegex != regexp.QuoteMeta(content) {
		t.Fatalf("content $regex = %q, want %q", gotRegex, regexp.QuoteMeta(content))
	}
}

func TestBuildPOCFindFilter_TagsUseAND(t *testing.T) {
	filter := buildPOCFindFilter(model.POCFilter{
		Tags: []string{"rce", "cve"},
	})

	raw, ok := filter["info.tags"]
	if !ok {
		t.Fatalf("expected info.tags filter to exist")
	}

	tagsFilter, ok := raw.(bson.M)
	if !ok {
		t.Fatalf("expected info.tags filter to be bson.M, got %T", raw)
	}

	rawAll, ok := tagsFilter["$all"]
	if !ok {
		t.Fatalf("expected tags filter to use $all (AND), got %v", tagsFilter)
	}

	values, ok := rawAll.([]string)
	if !ok {
		t.Fatalf("expected $all values to be []string, got %T", rawAll)
	}

	if len(values) != 2 || values[0] != "rce" || values[1] != "cve" {
		t.Fatalf("unexpected $all values: got=%v", values)
	}

	if _, hasIn := tagsFilter["$in"]; hasIn {
		t.Fatalf("tags filter should not use $in (OR)")
	}
}

func TestReplacePOCFilePathCategoryPrefix(t *testing.T) {
	tests := []struct {
		name       string
		filePath   string
		oldPath    string
		newPath    string
		wantResult string
	}{
		{
			name:       "replace prefix with nested path",
			filePath:   "国外产品/CMS漏洞/wordpress/poc.yaml",
			oldPath:    "国外产品/CMS漏洞/wordpress",
			newPath:    "国外产品/CMS漏洞/wordpress_new",
			wantResult: "国外产品/CMS漏洞/wordpress_new/poc.yaml",
		},
		{
			name:       "exact match",
			filePath:   "国外产品/CMS漏洞/wordpress",
			oldPath:    "国外产品/CMS漏洞/wordpress",
			newPath:    "国外产品/CMS漏洞/wordpress_new",
			wantResult: "国外产品/CMS漏洞/wordpress_new",
		},
		{
			name:       "no match",
			filePath:   "国外产品/CMS漏洞/drupal/poc.yaml",
			oldPath:    "国外产品/CMS漏洞/wordpress",
			newPath:    "国外产品/CMS漏洞/wordpress_new",
			wantResult: "国外产品/CMS漏洞/drupal/poc.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := replacePOCFilePathCategoryPrefix(tt.filePath, tt.oldPath, tt.newPath)
			if got != tt.wantResult {
				t.Fatalf("replacePOCFilePathCategoryPrefix() = %q, want %q", got, tt.wantResult)
			}
		})
	}
}

func TestRemovePOCFilePathCategoryPrefix(t *testing.T) {
	tests := []struct {
		name       string
		filePath   string
		category   string
		wantResult string
	}{
		{
			name:       "remove prefix from file path",
			filePath:   "国外产品/CMS漏洞/wordpress/poc.yaml",
			category:   "国外产品/CMS漏洞/wordpress",
			wantResult: "poc.yaml",
		},
		{
			name:       "remove prefix from nested path",
			filePath:   "国外产品/CMS漏洞/wordpress/sub/poc.yaml",
			category:   "国外产品/CMS漏洞/wordpress",
			wantResult: "sub/poc.yaml",
		},
		{
			name:       "exact category path",
			filePath:   "国外产品/CMS漏洞/wordpress",
			category:   "国外产品/CMS漏洞/wordpress",
			wantResult: "",
		},
		{
			name:       "no match",
			filePath:   "国外产品/CMS漏洞/drupal/poc.yaml",
			category:   "国外产品/CMS漏洞/wordpress",
			wantResult: "国外产品/CMS漏洞/drupal/poc.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := removePOCFilePathCategoryPrefix(tt.filePath, tt.category)
			if got != tt.wantResult {
				t.Fatalf("removePOCFilePathCategoryPrefix() = %q, want %q", got, tt.wantResult)
			}
		})
	}
}
