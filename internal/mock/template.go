package mock

import (
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// DefaultTemplater provides basic token replacement for mock responses.
type DefaultTemplater struct{}

// NewDefaultTemplater creates a new string replacement templater.
func NewDefaultTemplater() *DefaultTemplater {
	return &DefaultTemplater{}
}

// Render processes a string and replaces template tokens with dynamic values.
func (t *DefaultTemplater) Render(input string) string {
	if !strings.Contains(input, "{{") {
		return input
	}

	// {{uuid}}
	for strings.Contains(input, "{{uuid}}") {
		input = strings.Replace(input, "{{uuid}}", uuid.New().String(), 1)
	}

	// {{timestamp}}
	for strings.Contains(input, "{{timestamp}}") {
		ts := time.Now().UTC().Format(time.RFC3339)
		input = strings.Replace(input, "{{timestamp}}", ts, 1)
	}
	
	// {{timestamp_ms}}
	for strings.Contains(input, "{{timestamp_ms}}") {
		ts := time.Now().UnixMilli()
		input = strings.Replace(input, "{{timestamp_ms}}", strconv.FormatInt(ts, 10), 1)
	}

	// {{random_int}}
	for strings.Contains(input, "{{random_int}}") {
		//nolint:gosec // weak random is acceptable for mock UUID templating
		val := rand.Intn(10000)
		input = strings.Replace(input, "{{random_int}}", strconv.Itoa(val), 1)
	}

	return input
}
