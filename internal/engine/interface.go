package engine

import "ruleshub/internal/model"

type POCScanResult struct {
	HTTPRequest   string   `json:"http_request"`
	HTTPResponse  string   `json:"http_response"`
	Matchers      []string `json:"matchers"`
	Matched       bool     `json:"matched"`
	ConsoleOutput string   `json:"console_output"`
}

// POCTemplate defines the structure for POC validation
type POCTemplate struct {
	Id   string `yaml:"id"`
	Info struct {
		Name        string                    `yaml:"name"`
		Author      string                    `yaml:"author"`
		Severity    string                    `yaml:"severity"`
		Description string                    `yaml:"description"`
		Tags        model.FlexibleStringSlice `yaml:"tags"`
		Reference   model.FlexibleStringSlice `yaml:"reference"`
	} `yaml:"info"`
}

type POCScanner interface {
	Scan(target string, templateContent string) (*POCScanResult, error)
	Validate(templateContent string) error
	ValidateAndParse(templateContent string) (*POCTemplate, error)
}

type FingerprintScanner interface {
	Scan(target string, dsl []string, paths []string, condition string) (bool, error)
}
