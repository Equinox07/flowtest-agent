package mock

import "sync"

const (
	ScenarioStateStarted = "STARTED"
)

// ScenarioStore manages state transitions for mock scenarios.
type ScenarioStore struct {
	mu     sync.RWMutex
	states map[string]string
}

// NewScenarioStore creates a new in-memory state store for scenarios.
func NewScenarioStore() *ScenarioStore {
	return &ScenarioStore{
		states: make(map[string]string),
	}
}

// GetState returns the current state of a scenario. 
// If the scenario hasn't started or is unknown, it returns "STARTED".
func (s *ScenarioStore) GetState(scenarioName string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	state, exists := s.states[scenarioName]
	if !exists {
		return ScenarioStateStarted
	}
	return state
}

// SetState updates the state of a scenario.
// A scenario's state can be cleared by passing an empty string or "STARTED".
func (s *ScenarioStore) SetState(scenarioName, state string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if state == "" || state == ScenarioStateStarted {
		delete(s.states, scenarioName)
	} else {
		s.states[scenarioName] = state
	}
}

// ClearAll removes all scenario state, returning them to "STARTED".
func (s *ScenarioStore) ClearAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.states = make(map[string]string)
}
