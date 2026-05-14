package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"ruleshub/internal/model"
)

func TestToPOCSummaryResponseOmitsRawContent(t *testing.T) {
	poc := &model.POC{
		ID:         primitive.NewObjectID(),
		TemplateID: "CVE-2026-0001",
		Info: model.POCInfo{
			Name:     "Example",
			Severity: "high",
		},
		RawContent: "id: CVE-2026-0001\nsecret: should-not-be-in-list",
		Source:     "api",
		FilePath:   "web/CVE-2026-0001.yaml",
		CreatedAt:  time.Date(2026, 5, 6, 10, 0, 0, 0, time.UTC),
		UpdatedAt:  time.Date(2026, 5, 6, 10, 1, 0, 0, time.UTC),
	}

	payload, err := json.Marshal(toPOCSummaryResponse(poc))
	if err != nil {
		t.Fatalf("Marshal summary response: %v", err)
	}
	body := string(payload)
	if strings.Contains(body, "raw_content") || strings.Contains(body, "should-not-be-in-list") {
		t.Fatalf("summary response leaked raw content: %s", body)
	}
}

func TestBuildPOCShareURLUsesRequestOriginByDefault(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "https://rules.example/api/v1/pocs/abc/share", nil)

	got := buildPOCShareURL(c, "", "abc", "a+b/c")
	want := "https://rules.example/poc/abc?share_token=a%2Bb%2Fc"
	if got != want {
		t.Fatalf("buildPOCShareURL() = %q, want %q", got, want)
	}
}

func TestBuildPOCShareURLUsesForwardedHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "http://internal:8081/api/v1/pocs/abc/share", nil)
	c.Request.Header.Set("X-Forwarded-Proto", "https")
	c.Request.Header.Set("X-Forwarded-Host", "app.example.com")

	got := buildPOCShareURL(c, "", "abc", "token")
	want := "https://app.example.com/poc/abc?share_token=token"
	if got != want {
		t.Fatalf("buildPOCShareURL() = %q, want %q", got, want)
	}
}

func TestCollectSeverityQueryValuesSupportsLegacyAndPluralKeys(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(
		http.MethodGet,
		"/api/v1/pocs/nuclei-templates/check?severity=high,medium&severity[]=low&severities=critical&severities[]=info&severities[]=unknown",
		nil,
	)

	got := splitCommaList(collectSeverityQueryValues(c)...)
	want := []string{"high", "medium", "low", "critical", "info", "unknown"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("collectSeverityQueryValues() = %v, want %v", got, want)
	}
}
