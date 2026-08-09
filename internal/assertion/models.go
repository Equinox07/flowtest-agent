package assertion

import "time"

// Type defines the kind of assertion to run.
type Type string

const (
	StatusEquals         Type = "STATUS_EQUALS"
	StatusNotEquals      Type = "STATUS_NOT_EQUALS"
	StatusRange          Type = "STATUS_RANGE"
	ResponseTimeLessThan Type = "RESPONSE_TIME_LESS_THAN"
	HeaderExists         Type = "HEADER_EXISTS"
	HeaderEquals         Type = "HEADER_EQUALS"
	HeaderContains       Type = "HEADER_CONTAINS"
	BodyContains         Type = "BODY_CONTAINS"
	BodyNotContains      Type = "BODY_NOT_CONTAINS"
	JsonPathExists       Type = "JSON_PATH_EXISTS"
	JsonPathNotExists    Type = "JSON_PATH_NOT_EXISTS"
	JsonPathEquals       Type = "JSON_PATH_EQUALS"
	JsonPathNotEquals    Type = "JSON_PATH_NOT_EQUALS"
	JsonPathContains     Type = "JSON_PATH_CONTAINS"
	JsonPathRegex        Type = "JSON_PATH_REGEX"
	JsonType             Type = "JSON_TYPE"
	JsonArraySize        Type = "JSON_ARRAY_SIZE"
	JsonSchema           Type = "JSON_SCHEMA"
)

// Definition represents a single assertion against a test result.
type Definition struct {
	ID       string `json:"id"`
	Type     Type   `json:"type"`
	Property string `json:"property,omitempty"` // E.g., Header name, JSONPath
	Target   any    `json:"target,omitempty"`   // Expected value
}

// Result is the outcome of evaluating a single assertion.
type Result struct {
	AssertionID string        `json:"assertionId"`
	Passed      bool          `json:"passed"`
	Actual      any           `json:"actual,omitempty"`
	Expected    any           `json:"expected,omitempty"`
	Message     string        `json:"message,omitempty"`
	Duration    time.Duration `json:"durationMs"` // Kept as duration for Go, marshal as ms later
}
