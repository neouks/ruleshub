package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
)

func TestRegisterFrontendRoutesServesUnderscoreAsset(t *testing.T) {
	r := setupFrontendTestRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/assets/_plugin-vue_export-helper-test.js", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "export default") {
		t.Fatalf("expected JavaScript asset body, got %q", w.Body.String())
	}
	if !strings.Contains(w.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("expected JavaScript content type, got %q", w.Header().Get("Content-Type"))
	}
}

func TestRegisterFrontendRoutesDoesNotFallbackForMissingAsset(t *testing.T) {
	r := setupFrontendTestRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "app") {
		t.Fatalf("missing asset fell back to index.html: %q", w.Body.String())
	}
}

func setupFrontendTestRouter() http.Handler {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	registerFrontendRoutes(r, fstest.MapFS{
		"index.html": {
			Data: []byte(`<html><body><div id="app"></div></body></html>`),
		},
		"assets/_plugin-vue_export-helper-test.js": {
			Data: []byte(`export default {};`),
		},
	})
	return r
}
