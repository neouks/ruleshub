package engine

import (
	"crypto/tls"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/Knetic/govaluate"
)

// VeoRunner 引擎实现
type VeoRunner struct {
	client    *http.Client
	functions map[string]govaluate.ExpressionFunction
}

func NewVeoRunner() *VeoRunner {
	v := &VeoRunner{
		client: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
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
		// title and server depend on request context, so they are dynamic.
		// However, govaluate functions don't support closure context easily unless we rebuild map.
		// Wait, "title" and "server" access 'title' and 'server' variables from Scan scope.
		// This is why they were inside Scan.
		// To fix this, we need to pass parameters into the expression, not closure.
		// BUT the DSL usage is `title('...')`. govaluate functions receive args.
		// If the DSL was `title == '...'` it would be parameter.
		// Since it is a function call `title('foo')`, the function needs access to the actual title.
		// We can pass title/server as PARAMETERS to Evaluate, and the function can retrieve them from args?
		// No, ExpressionFunction only gets args passed in the DSL call.

		// Alternative: define generic helper functions here, and context-aware ones in Scan?
		// Or keep context-aware ones in Scan and merge?
	}
}

func (v *VeoRunner) Scan(target string, dsl []string) (bool, error) {
	resp, err := v.client.Get(target)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	// 读取Body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}
	body := string(bodyBytes)

	// 提取Title (简单正则)
	title := ""
	re := regexp.MustCompile(`(?i)<title>(.*?)</title>`)
	matches := re.FindStringSubmatch(body)
	if len(matches) > 1 {
		title = matches[1]
	}

	// 提取Server
	server := resp.Header.Get("Server")

	// 构造参数
	parameters := map[string]interface{}{
		"body":        body,
		"title_var":   title, // expose as variable if needed
		"server_var":  server,
		"status_code": resp.StatusCode,
		"header":      resp.Header,
		"url":         target,
	}

	// 复制基础函数并添加上下文相关函数
	functions := make(map[string]govaluate.ExpressionFunction, len(v.functions)+4)
	for k, f := range v.functions {
		functions[k] = f
	}

	// 添加上下文相关函数
	functions["title"] = func(args ...interface{}) (interface{}, error) {
		if len(args) == 0 {
			return false, nil
		}
		target, ok := args[0].(string)
		if !ok {
			return false, nil
		}
		return strings.Contains(strings.ToLower(title), strings.ToLower(target)), nil
	}

	functions["server"] = func(args ...interface{}) (interface{}, error) {
		if len(args) == 0 {
			return false, nil
		}
		target, ok := args[0].(string)
		if !ok {
			return false, nil
		}
		return strings.Contains(strings.ToLower(server), strings.ToLower(target)), nil
	}

	functions["header"] = func(args ...interface{}) (interface{}, error) {
		if len(args) == 0 {
			return false, nil
		}
		key, ok := args[0].(string)
		if !ok {
			return false, nil
		}

		val := resp.Header.Get(key)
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

	functions["icon"] = func(args ...interface{}) (interface{}, error) {
		return false, nil
	}

	for _, rule := range dsl {
		expr, err := govaluate.NewEvaluableExpressionWithFunctions(rule, functions)
		if err != nil {
			// Skip invalid rules
			// fmt.Printf("Invalid DSL: %s, error: %v\n", rule, err)
			continue
		}
		result, err := expr.Evaluate(parameters)
		if err != nil {
			continue
		}
		if resBool, ok := result.(bool); ok && resBool {
			return true, nil
		}
	}

	return false, nil
}
