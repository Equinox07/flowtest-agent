package assertion

import (
	"fmt"
	"strings"

	"github.com/deeperlabs-tech/flowtest-agent/internal/runner"
)

func evaluateBodyContains(def Definition, result *runner.Result, res *Result) error {
	expected, ok := def.Target.(string)
	if !ok {
		return fmt.Errorf("target must be a string")
	}

	body := result.Response.Body
	res.Passed = strings.Contains(body, expected)
	return nil
}

func evaluateBodyNotContains(def Definition, result *runner.Result, res *Result) error {
	expected, ok := def.Target.(string)
	if !ok {
		return fmt.Errorf("target must be a string")
	}

	body := result.Response.Body
	res.Passed = !strings.Contains(body, expected)
	return nil
}

func evaluateJSONPath(def Definition, result *runner.Result, res *Result) error {
	// MVP: Deferred full JSONPath evaluation
	res.Passed = false
	return fmt.Errorf("JSONPath assertions not fully implemented in MVP")
}

func evaluateJSONSchema(def Definition, result *runner.Result, res *Result) error {
	// MVP: Deferred full JSONSchema evaluation
	res.Passed = false
	return fmt.Errorf("JSONSchema assertion not fully implemented in MVP")
}
