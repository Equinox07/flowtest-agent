package assertion

import (
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/deeperlabs-tech/flowtest-agent/internal/config"
	"github.com/deeperlabs-tech/flowtest-agent/internal/runner"
	"github.com/deeperlabs-tech/flowtest-agent/internal/telemetry"
)

// Engine evaluates assertions against test results.
type Engine struct {
	parallelThreshold int
	maxConcurrent     int
}

// NewEngine creates a new assertion engine.
func NewEngine(cfg *config.Config) *Engine {
	maxConc := 8
	if cfg != nil && cfg.Concurrency.Assertions.MaxConcurrent > 0 {
		maxConc = cfg.Concurrency.Assertions.MaxConcurrent
	}
	return &Engine{
		parallelThreshold: 10, // from architecture doc
		maxConcurrent:     maxConc,
	}
}

// EvaluateAll evaluates a slice of assertions, optionally in parallel if threshold is met.
func (e *Engine) EvaluateAll(defs []Definition, result *runner.Result) []Result {
	if len(defs) == 0 {
		return nil
	}

	results := make([]Result, len(defs))

	if len(defs) < e.parallelThreshold {
		for i, def := range defs {
			results[i] = e.Evaluate(def, result)
		}
		return results
	}

	var eg errgroup.Group
	eg.SetLimit(e.maxConcurrent)

	for i, def := range defs {
		idx, d := i, def // capture loop variables
		eg.Go(func() error {
			results[idx] = e.Evaluate(d, result)
			return nil
		})
	}

	_ = eg.Wait()
	return results
}

// Evaluate runs a single assertion against a test result.
func (e *Engine) Evaluate(def Definition, result *runner.Result) Result {
	start := time.Now()
	
	res := Result{
		AssertionID: def.ID,
		Expected:    def.Target,
	}

	if result.Response == nil {
		res.Passed = false
		res.Message = "No response available to evaluate"
		res.Duration = time.Since(start)
		return res
	}

	var err error
	switch def.Type {
	// Status Assertions
	case StatusEquals:
		err = evaluateStatusEquals(def, result, &res)
	case StatusNotEquals:
		err = evaluateStatusNotEquals(def, result, &res)
	case StatusRange:
		err = evaluateStatusRange(def, result, &res)
		
	// Timing Assertions
	case ResponseTimeLessThan:
		err = evaluateResponseTimeLessThan(def, result, &res)
		
	// Header Assertions
	case HeaderExists:
		err = evaluateHeaderExists(def, result, &res)
	case HeaderEquals:
		err = evaluateHeaderEquals(def, result, &res)
	case HeaderContains:
		err = evaluateHeaderContains(def, result, &res)
		
	// Body Assertions
	case BodyContains:
		err = evaluateBodyContains(def, result, &res)
	case BodyNotContains:
		err = evaluateBodyNotContains(def, result, &res)
		
	// JSONPath Assertions
	case JsonPathExists, JsonPathNotExists, JsonPathEquals, JsonPathNotEquals, JsonPathContains, JsonPathRegex, JsonType, JsonArraySize:
		err = evaluateJSONPath(def, result, &res)
		
	case JsonSchema:
		err = evaluateJSONSchema(def, result, &res)

	default:
		res.Passed = false
		res.Message = fmt.Sprintf("Unsupported assertion type: %s", def.Type)
	}

	if err != nil {
		res.Passed = false
		res.Message = err.Error()
	}

	if res.Passed {
		telemetry.Inc(telemetry.AssertionsPassedTotal)
	} else {
		telemetry.Inc(telemetry.AssertionsFailedTotal)
	}

	res.Duration = time.Since(start)
	return res
}
