package engine

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/Knetic/govaluate"
)

// VeoRunner 引擎实现
type VeoRunner struct {
	client       *http.Client
	functions    map[string]govaluate.ExpressionFunction
	maxBodyBytes int64
}

const (
	defaultVeoHTTPTimeout   = 10 * time.Second
	defaultVeoMaxBodyBytes  = 2 << 20 // 2 MiB
	maxFingerprintURLCount  = 50
	maxFingerprintPathCount = 50
)

type veoResponseContext struct {
	targetURL  string
	body       string
	title      string
	server     string
	header     http.Header
	statusCode int
}

func NewVeoRunner() *VeoRunner {
	v := &VeoRunner{
		client: &http.Client{
			Timeout: defaultVeoHTTPTimeout,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
		maxBodyBytes: defaultVeoMaxBodyBytes,
	}
	v.initFunctions()
	return v
}

func (v *VeoRunner) initFunctions() {
	v.functions = map[string]govaluate.ExpressionFunction{
		"contains": func(args ...interface{}) (interface{}, error) {
			if len(args) < 2 {
				return false, nil
			}
			source, ok := args[0].(string)
			if !ok {
				// Handle header map special case or other types
				if headerMap, ok := args[0].(http.Header); ok {
					// flatten headers to string for search
					var sb strings.Builder
					for k, val := range headerMap {
						sb.WriteString(k + ": " + strings.Join(val, " ") + "\n")
					}
					source = sb.String()
				} else {
					return false, nil
				}
			}
			source = strings.ToLower(source)

			// OR logic: any subsequent arg matches
			for _, arg := range args[1:] {
				target, ok := arg.(string)
				if ok && strings.Contains(source, strings.ToLower(target)) {
					return true, nil
				}
			}
			return false, nil
		},
		"contains_all": func(args ...interface{}) (interface{}, error) {
			if len(args) < 2 {
				return false, nil
			}
			source, ok := args[0].(string)
			if !ok {
				return false, nil
			}
			source = strings.ToLower(source)

			// AND logic: all subsequent args must match
			for _, arg := range args[1:] {
				target, ok := arg.(string)
				if !ok || !strings.Contains(source, strings.ToLower(target)) {
					return false, nil
				}
			}
			return true, nil
		},
		"regex": func(args ...interface{}) (interface{}, error) {
			if len(args) < 2 {
				return false, nil
			}
			source, ok := args[0].(string)
			if !ok {
				return false, nil
			}
			pattern, ok := args[1].(string)
			if !ok {
				return false, nil
			}
			matched, _ := regexp.MatchString(pattern, source)
			return matched, nil
		},
	}
}

func (v *VeoRunner) Scan(target string, dsl []string, paths []string, condition string) (bool, error) {
	urls := buildFingerprintRequestURLs(target, paths)
	if len(urls) == 0 {
		return false, fmt.Errorf("no valid fingerprint target URL")
	}

	var lastErr error
	for _, requestURL := range urls {
		respCtx, err := v.fetchResponseContext(requestURL)
		if err != nil {
			lastErr = err
			continue
		}

		if v.evaluateDSL(respCtx, dsl, condition) {
			return true, nil
		}
	}

	if lastErr != nil {
		return false, lastErr
	}
	return false, nil
}

func (v *VeoRunner) fetchResponseContext(targetURL string) (*veoResponseContext, error) {
	if err := validateFingerprintRequestURL(targetURL); err != nil {
		return nil, err
	}
	client := v.client
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Get(targetURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	maxBodyBytes := v.maxBodyBytes
	if maxBodyBytes <= 0 {
		maxBodyBytes = defaultVeoMaxBodyBytes
	}
	limitedBody := &io.LimitedReader{R: resp.Body, N: maxBodyBytes + 1}
	bodyBytes, err := io.ReadAll(limitedBody)
	if err != nil {
		return nil, err
	}
	if int64(len(bodyBytes)) > maxBodyBytes {
		return nil, fmt.Errorf("fingerprint response body exceeds %d bytes", maxBodyBytes)
	}
	body := string(bodyBytes)

	title := ""
	titleRegex := regexp.MustCompile(`(?i)<title>(.*?)</title>`)
	if matches := titleRegex.FindStringSubmatch(body); len(matches) > 1 {
		title = matches[1]
	}

	return &veoResponseContext{
		targetURL:  targetURL,
		body:       body,
		title:      title,
		server:     resp.Header.Get("Server"),
		header:     resp.Header,
		statusCode: resp.StatusCode,
	}, nil
}

func (v *VeoRunner) evaluateDSL(respCtx *veoResponseContext, dsl []string, condition string) bool {
	if len(dsl) == 0 {
		return false
	}

	parameters := map[string]interface{}{
		"body":        respCtx.body,
		"title_var":   respCtx.title,
		"server_var":  respCtx.server,
		"status_code": respCtx.statusCode,
		"header":      respCtx.header,
		"url":         respCtx.targetURL,
	}

	functions := make(map[string]govaluate.ExpressionFunction, len(v.functions)+4)
	for k, f := range v.functions {
		functions[k] = f
	}

	functions["title"] = func(args ...interface{}) (interface{}, error) {
		if len(args) == 0 {
			return false, nil
		}
		target, ok := args[0].(string)
		if !ok {
			return false, nil
		}
		return strings.Contains(strings.ToLower(respCtx.title), strings.ToLower(target)), nil
	}

	functions["server"] = func(args ...interface{}) (interface{}, error) {
		if len(args) == 0 {
			return false, nil
		}
		target, ok := args[0].(string)
		if !ok {
			return false, nil
		}
		return strings.Contains(strings.ToLower(respCtx.server), strings.ToLower(target)), nil
	}

	functions["header"] = func(args ...interface{}) (interface{}, error) {
		if len(args) == 0 {
			return false, nil
		}
		key, ok := args[0].(string)
		if !ok {
			return false, nil
		}

		val := respCtx.header.Get(key)
		if val == "" {
			return false, nil
		}

		if len(args) >= 2 {
			expect, ok := args[1].(string)
			if ok && !strings.Contains(strings.ToLower(val), strings.ToLower(expect)) {
				return false, nil
			}
		}
		return true, nil
	}

	// TODO: icon hash detection is not implemented yet.
	functions["icon"] = func(args ...interface{}) (interface{}, error) {
		return false, nil
	}

	isAND := strings.EqualFold(strings.TrimSpace(condition), "and")
	if isAND {
		for _, rule := range dsl {
			if !v.evaluateRule(rule, functions, parameters) {
				return false
			}
		}
		return true
	}

	for _, rule := range dsl {
		if v.evaluateRule(rule, functions, parameters) {
			return true
		}
	}
	return false
}

func (v *VeoRunner) evaluateRule(rule string, functions map[string]govaluate.ExpressionFunction, parameters map[string]interface{}) bool {
	rule = strings.TrimSpace(rule)
	if rule == "" {
		return false
	}

	expr, err := govaluate.NewEvaluableExpressionWithFunctions(rule, functions)
	if err != nil {
		return false
	}
	result, err := expr.Evaluate(parameters)
	if err != nil {
		return false
	}
	resBool, ok := result.(bool)
	return ok && resBool
}

func buildFingerprintRequestURLs(target string, paths []string) []string {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil
	}

	seen := make(map[string]struct{})
	out := make([]string, 0, len(paths)+1)

	appendURL := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		if len(out) >= maxFingerprintURLCount {
			return
		}
		if err := validateFingerprintRequestURL(raw); err != nil {
			return
		}
		if _, exists := seen[raw]; exists {
			return
		}
		seen[raw] = struct{}{}
		out = append(out, raw)
	}

	if len(paths) == 0 {
		appendURL(target)
		return out
	}

	baseURL, err := url.Parse(target)
	if err != nil {
		appendURL(target)
		return out
	}

	for idx, rawPath := range paths {
		if idx >= maxFingerprintPathCount {
			break
		}
		candidate, joinErr := joinTargetAndFingerprintPath(baseURL, rawPath)
		if joinErr != nil {
			continue
		}
		appendURL(candidate)
	}

	if len(out) == 0 {
		appendURL(target)
	}
	return out
}

func validateFingerprintRequestURL(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("unsupported URL scheme: %s", parsed.Scheme)
	}
	if parsed.Host == "" {
		return errors.New("missing URL host")
	}
	return nil
}

func joinTargetAndFingerprintPath(baseURL *url.URL, rawPath string) (string, error) {
	rawPath = strings.TrimSpace(rawPath)
	if rawPath == "" {
		return baseURL.String(), nil
	}

	parsedPathURL, err := url.Parse(rawPath)
	if err == nil && parsedPathURL.IsAbs() {
		return parsedPathURL.String(), nil
	}

	if baseURL == nil || baseURL.Scheme == "" || baseURL.Host == "" {
		return "", errors.New("invalid target url")
	}

	cloned := *baseURL
	if strings.HasPrefix(rawPath, "/") {
		cloned.Path = path.Clean(rawPath)
	} else {
		basePath := cloned.Path
		if basePath == "" {
			basePath = "/"
		}
		cloned.Path = path.Clean(path.Join(basePath, rawPath))
	}

	cloned.RawPath = ""
	cloned.RawQuery = ""
	cloned.Fragment = ""
	return cloned.String(), nil
}
