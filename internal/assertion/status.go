package assertion

import (
	"fmt"

	"github.com/deeperlabs-tech/flowtest-agent/internal/runner"
)

func evaluateStatusEquals(def Definition, result *runner.Result, res *Result) error {
	expected, ok := def.Target.(float64) // JSON unmarshals numbers to float64
	if !ok {
		return fmt.Errorf("target must be a number")
	}

	res.Actual = result.Response.StatusCode
	res.Passed = result.Response.StatusCode == int(expected)
	return nil
}

func evaluateStatusNotEquals(def Definition, result *runner.Result, res *Result) error {
	expected, ok := def.Target.(float64)
	if !ok {
		return fmt.Errorf("target must be a number")
	}

	res.Actual = result.Response.StatusCode
	res.Passed = result.Response.StatusCode != int(expected)
	return nil
}

func evaluateStatusRange(def Definition, result *runner.Result, res *Result) error {
	// For simplicity in MVP, assume Target is a string like "200-299"
	// and we'll implement a simple check.
	// We'll skip complex parsing for now and just fail.
	res.Actual = result.Response.StatusCode
	res.Passed = false
	return fmt.Errorf("STATUS_RANGE not fully implemented in MVP")
}

func evaluateResponseTimeLessThan(def Definition, result *runner.Result, res *Result) error {
	expectedMs, ok := def.Target.(float64)
	if !ok {
		return fmt.Errorf("target must be a number (milliseconds)")
	}

	if result.Timing == nil {
		return fmt.Errorf("no timing data available")
	}

	actualMs := float64(result.Timing.TotalTime.Milliseconds())
	res.Actual = actualMs
	res.Passed = actualMs < expectedMs
	return nil
}
