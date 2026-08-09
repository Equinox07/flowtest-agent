package environment

import (
	"os"
)

// Store encapsulates different layers of variable scopes.
type Store struct {
	ProjectDefaults map[string]string
	EnvironmentVars map[string]string
	TestVariables   map[string]string
	RuntimeValues   map[string]string
}

// NewStore creates an empty environment store.
func NewStore() *Store {
	return &Store{
		ProjectDefaults: make(map[string]string),
		EnvironmentVars: make(map[string]string),
		TestVariables:   make(map[string]string),
		RuntimeValues:   make(map[string]string),
	}
}

// Get resolves a variable based on precedence rules.
// 1. Runtime Values
// 2. Test Variables
// 3. Environment Variables (Agent's OS Env)
// 4. Cloud Environment Variables
// 5. Project Defaults
func (s *Store) Get(key string) (string, bool) {
	if val, ok := s.RuntimeValues[key]; ok {
		return val, true
	}
	if val, ok := s.TestVariables[key]; ok {
		return val, true
	}
	
	// Check OS environment variables
	if val, ok := os.LookupEnv(key); ok {
		return val, true
	}
	
	if val, ok := s.EnvironmentVars[key]; ok {
		return val, true
	}
	if val, ok := s.ProjectDefaults[key]; ok {
		return val, true
	}
	
	return "", false
}
