package engine

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestBuildFingerprintRequestURLs(t *testing.T) {
	urls := buildFingerprintRequestURLs("http://example.com/base", []string{
		"/admin",
		"api",
		"http://another.example/health",
		"/admin",
	})

	if len(urls) != 3 {
		t.Fatalf("unexpected url count: got=%d urls=%v", len(urls), urls)
	}

	if urls[0] != "http://example.com/admin" {
		t.Fatalf("unexpected absolute path url: %s", urls[0])
	}
	if urls[1] != "http://example.com/base/api" {
		t.Fatalf("unexpected relative path url: %s", urls[1])
	}
	if urls[2] != "http://another.example/health" {
		t.Fatalf("unexpected absolute custom url: %s", urls[2])
	}
}

func TestBuildFingerprintRequestURLs_FiltersInvalidAndLimitsCount(t *testing.T) {
	paths := []string{
		"/ok",
		"ftp://example.com/not-allowed",
		"javascript:alert(1)",
	}
	for i := 0; i < maxFingerprintURLCount+10; i++ {
		paths = append(paths, "/path-"+string(rune('a'+(i%26))))
	}

	urls := buildFingerprintRequestURLs("http://example.com", paths)
	if len(urls) > maxFingerprintURLCount {
		t.Fatalf("url count should be capped at %d, got=%d", maxFingerprintURLCount, len(urls))
	}
	for _, raw := range urls {
		if err := validateFingerprintRequestURL(raw); err != nil {
			t.Fatalf("invalid URL should have been filtered: %s err=%v", raw, err)
		}
	}
}

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestVeoRunnerScan_PathIsApplied(t *testing.T) {
	runner := NewVeoRunner()
	runner.client = &http.Client{
		Timeout: time.Second,
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			body := "home"
			if req.URL.Path == "/admin" {
				body = "admin-panel"
			}
			return &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	match, err := runner.Scan("http://example.local", []string{"contains(body, 'admin-panel')"}, []string{"/admin"}, "or")
	if err != nil {
		t.Fatalf("Scan() returned error: %v", err)
	}
	if !match {
		t.Fatalf("expected fingerprint to match /admin path")
	}

	match, err = runner.Scan("http://example.local", []string{"contains(body, 'admin-panel')"}, nil, "or")
	if err != nil {
		t.Fatalf("Scan() returned error: %v", err)
	}
	if match {
		t.Fatalf("expected fingerprint not to match root path")
	}
}

func TestVeoRunnerScan_ConditionANDAndOR(t *testing.T) {
	dsl := []string{
		"contains(body, 'foo')",
		"contains(body, 'bar')",
	}

	runner := NewVeoRunner()
	runner.client = &http.Client{
		Timeout: time.Second,
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(strings.NewReader("foo only")),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	match, err := runner.Scan("http://example.local", dsl, nil, "and")
	if err != nil {
		t.Fatalf("Scan(and) returned error: %v", err)
	}
	if match {
		t.Fatalf("expected AND condition to fail when one rule is false")
	}

	match, err = runner.Scan("http://example.local", dsl, nil, "or")
	if err != nil {
		t.Fatalf("Scan(or) returned error: %v", err)
	}
	if !match {
		t.Fatalf("expected OR condition to match when one rule is true")
	}
}

func TestVeoRunnerScan_ResponseBodyLimit(t *testing.T) {
	runner := NewVeoRunner()
	runner.maxBodyBytes = 4
	runner.client = &http.Client{
		Timeout: time.Second,
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(strings.NewReader("12345")),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	match, err := runner.Scan("http://example.local", []string{"contains(body, '12345')"}, nil, "or")
	if err == nil {
		t.Fatalf("expected response body limit error")
	}
	if match {
		t.Fatalf("expected no match when body exceeds limit")
	}
}
