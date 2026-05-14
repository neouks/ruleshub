package api

import (
	"testing"

	"ruleshub/internal/api/handler"
	"ruleshub/internal/config"
)

func TestSetupRouterRegistersNucleiTemplateRoutes(t *testing.T) {
	r := SetupRouter(
		config.AuthConfig{Secret: "test-secret"},
		handler.NewPOCHandler(nil),
		handler.NewFingerprintHandler(nil),
		handler.NewDictionaryHandler(nil),
		handler.NewDashboardHandler(nil),
		handler.NewTaskHandler(nil),
		nil,
		handler.NewAuthHandler(nil),
		handler.NewImportHandler(nil, nil, nil),
	)

	expected := map[string]bool{
		"GET /api/v1/pocs/nuclei-templates/check":   false,
		"POST /api/v1/pocs/nuclei-templates/start":  false,
		"GET /api/v1/pocs/nuclei-templates/status":  false,
		"POST /api/v1/pocs/nuclei-templates/cancel": false,
		"POST /api/v1/pocs/nuclei-templates/update": false,
		"GET /api/v1/pocs/import/status":            false,
		"POST /api/v1/pocs/import/cancel":           false,
	}
	for _, route := range r.Routes() {
		key := route.Method + " " + route.Path
		if _, ok := expected[key]; ok {
			expected[key] = true
		}
	}

	for route, found := range expected {
		if !found {
			t.Fatalf("%s route was not registered", route)
		}
	}
}
