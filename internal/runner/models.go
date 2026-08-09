package runner

import (
	"encoding/json"
	"time"
)

// Request defines an HTTP test step.
type Request struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    json.RawMessage   `json:"body,omitempty"`
}

// Timing encapsulates the network timings of an HTTP request.
type Timing struct {
	DNSLookup    time.Duration `json:"dnsLookup"`
	TCPConnect   time.Duration `json:"tcpConnect"`
	TLSHandshake time.Duration `json:"tlsHandshake"`
	ServerTime   time.Duration `json:"serverTime"` // Time to First Byte (TTFB)
	ResponseTime time.Duration `json:"responseTime"` // Time to Last Byte
	TotalTime    time.Duration `json:"totalTime"`
}

// Response captures the result of an HTTP execution.
type Response struct {
	StatusCode int               `json:"statusCode"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"` // Store body as string for assertions
	Error      string            `json:"error,omitempty"`
}

// Result represents the outcome of executing a test step.
type Result struct {
	Request  Request   `json:"request"`
	Response *Response `json:"response,omitempty"`
	Timing   *Timing   `json:"timing,omitempty"`
}
