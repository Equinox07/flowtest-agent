package assertion

import (
	"fmt"
	"strings"

	"github.com/deeperlabs-tech/flowtest-agent/internal/runner"
)

func evaluateHeaderExists(def Definition, result *runner.Result, res *Result) error {
	if def.Property == "" {
		return fmt.Errorf("property (header name) is required")
	}

	_, exists := result.Response.Headers[def.Property]
	res.Passed = exists
	if !exists {
		res.Message = fmt.Sprintf("header '%s' not found", def.Property)
	}
	return nil
}

func evaluateHeaderEquals(def Definition, result *runner.Result, res *Result) error {
	if def.Property == "" {
		return fmt.Errorf("property (header name) is required")
	}
	expected, ok := def.Target.(string)
	if !ok {
		return fmt.Errorf("target must be a string")
	}

	actual, exists := result.Response.Headers[def.Property]
	if !exists {
		res.Passed = false
		res.Message = fmt.Sprintf("header '%s' not found", def.Property)
		return nil
	}

	res.Actual = actual
	res.Passed = actual == expected
	return nil
}

func evaluateHeaderContains(def Definition, result *runner.Result, res *Result) error {
	if def.Property == "" {
		return fmt.Errorf("property (header name) is required")
	}
	expected, ok := def.Target.(string)
	if !ok {
		return fmt.Errorf("target must be a string")
	}

	actual, exists := result.Response.Headers[def.Property]
	if !exists {
		res.Passed = false
		res.Message = fmt.Sprintf("header '%s' not found", def.Property)
		return nil
	}

	res.Actual = actual
	res.Passed = strings.Contains(actual, expected)
	return nil
}
