package model

import (
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// FlexibleStringSlice supports both:
// 1) a single string (comma separated)
// 2) a list of strings ([]string)
// for both YAML and JSON.
//
// Examples:
// tags: "cve,rce"
// tags: ["cve", "rce"]
type FlexibleStringSlice []string

func (s *FlexibleStringSlice) UnmarshalJSON(data []byte) error {
	var multi []string
	if err := json.Unmarshal(data, &multi); err == nil {
		*s = multi
		return nil
	}

	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*s = splitAndTrimCommaSeparated(single)
		return nil
	}

	return fmt.Errorf("expected string or list of strings")
}

func (s *FlexibleStringSlice) UnmarshalYAML(value *yaml.Node) error {
	var multi []string
	if err := value.Decode(&multi); err == nil {
		*s = multi
		return nil
	}

	var single string
	if err := value.Decode(&single); err == nil {
		*s = splitAndTrimCommaSeparated(single)
		return nil
	}

	return fmt.Errorf("expected string or list of strings")
}

func splitAndTrimCommaSeparated(in string) []string {
	in = strings.TrimSpace(in)
	if in == "" {
		return []string{}
	}

	parts := strings.Split(in, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
