package mock

import (
	"net/http"
	"strings"
)

// Matcher evaluates if an HTTP request matches a mock definition.
type Matcher struct {
	Registry *Registry
	Scenarios *ScenarioStore
}

// Match finds the first active mock that matches the given HTTP request.
// If no mock matches, it returns nil.
func (m *Matcher) Match(req *http.Request) *Definition {
	mocks := m.Registry.GetAll()
	
	// Very basic matching for MVP: Method and exact Path match
	// In the future, this will support path parameters, query params, headers, and body regex.
	for _, def := range mocks {
		if strings.EqualFold(req.Method, def.Method) && req.URL.Path == def.Path {
			// Milestone 10: Check Scenario State
			if def.ScenarioName != "" {
				currentState := m.Scenarios.GetState(def.ScenarioName)
				required := def.RequiredState
				if required == "" {
					required = ScenarioStateStarted
				}
				
				if currentState != required {
					continue // state mismatch, skip this mock
				}
			}

			// Check required headers if specified
			headersMatch := true
			for k, v := range def.Headers {
				if req.Header.Get(k) != v {
					headersMatch = false
					break
				}
			}
			
			if headersMatch {
				return &def
			}
		}
	}
	
	return nil
}
