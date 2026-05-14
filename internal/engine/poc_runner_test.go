package engine

import "testing"

func TestParseNucleiJSONOutputMatched(t *testing.T) {
	output := []byte(`{"template-id":"demo","matcher-status":true,"matched-at":"https://example.com","request":"GET / HTTP/1.1","response":"HTTP/1.1 200 OK","timestamp":"2026-05-13T10:00:00+08:00","duration":"120ms","matcher-name":"word"}`)

	result := parseNucleiJSONOutput(output)
	if result == nil {
		t.Fatalf("expected result")
	}
	if !result.Matched {
		t.Fatalf("expected matched result")
	}
	if result.MatcherStatus == nil || !*result.MatcherStatus {
		t.Fatalf("expected matcher-status to be parsed")
	}
	if result.MatchedAt != "https://example.com" {
		t.Fatalf("unexpected matched-at: %s", result.MatchedAt)
	}
	if result.HTTPRequest == "" || result.HTTPResponse == "" {
		t.Fatalf("expected request and response to be parsed")
	}
	if len(result.RawJSON) != 1 {
		t.Fatalf("expected raw json to be retained")
	}
}

func TestParseNucleiJSONOutputNoMatcherStatusMeansNotVulnerable(t *testing.T) {
	output := []byte(`{"type":"stats","templates":1}`)

	result := parseNucleiJSONOutput(output)
	if result == nil {
		t.Fatalf("expected result")
	}
	if result.Matched {
		t.Fatalf("expected no match")
	}
	if result.MatcherStatus != nil {
		t.Fatalf("expected matcher-status to remain nil")
	}
	if result.MatchedAt != "" || result.HTTPRequest != "" || result.HTTPResponse != "" {
		t.Fatalf("expected match-only fields to remain empty")
	}
}
