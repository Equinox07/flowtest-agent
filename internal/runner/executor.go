package runner

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"net/http/httptrace"
	"time"

	"github.com/deeperlabs-tech/flowtest-agent/internal/security"
)

// Executor runs HTTP tests against targets.
type Executor struct {
	client    *http.Client
	allowlist *security.Allowlist
}

// NewExecutor creates a new HTTP test executor.
func NewExecutor(timeout time.Duration, allowlist *security.Allowlist) *Executor {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		// Allow tests against local dev environments with self-signed certs
		//nolint:gosec
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: true}, 
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	return &Executor{
		client: &http.Client{
			Transport: transport,
			Timeout:   timeout,
			// Do not follow redirects by default for testing APIs
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		allowlist: allowlist,
	}
}

// Execute performs the HTTP request and captures the timing/results.
func (e *Executor) Execute(ctx context.Context, reqDef Request) *Result {
	result := &Result{
		Request: reqDef,
	}

	if e.allowlist != nil {
		allowed, err := e.allowlist.IsAllowed(reqDef.URL)
		if err != nil {
			result.Response = &Response{Error: "url parse error: " + err.Error()}
			return result
		}
		if !allowed {
			result.Response = &Response{Error: "forbidden by target allowlist"}
			return result
		}
	}

	var reqBody io.Reader
	if len(reqDef.Body) > 0 {
		reqBody = bytes.NewReader(reqDef.Body)
	}

	req, err := http.NewRequestWithContext(ctx, reqDef.Method, reqDef.URL, reqBody)
	if err != nil {
		result.Response = &Response{Error: err.Error()}
		return result
	}

	for k, v := range reqDef.Headers {
		req.Header.Set(k, v)
	}

	var (
		dnsStart, dnsDone       time.Time
		connStart, connDone     time.Time
		tlsStart, tlsDone       time.Time
		ttfb                    time.Time
	)

	trace := &httptrace.ClientTrace{
		DNSStart: func(_ httptrace.DNSStartInfo) { dnsStart = time.Now() },
		DNSDone:  func(_ httptrace.DNSDoneInfo) { dnsDone = time.Now() },
		ConnectStart: func(_, _ string) { connStart = time.Now() },
		ConnectDone: func(_, _ string, _ error) { connDone = time.Now() },
		TLSHandshakeStart: func() { tlsStart = time.Now() },
		TLSHandshakeDone:  func(_ tls.ConnectionState, _ error) { tlsDone = time.Now() },
		GotFirstResponseByte: func() { ttfb = time.Now() },
	}

	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))

	start := time.Now()
	resp, err := e.client.Do(req)
	end := time.Now()

	timing := &Timing{
		TotalTime: end.Sub(start),
	}

	if !dnsStart.IsZero() && !dnsDone.IsZero() {
		timing.DNSLookup = dnsDone.Sub(dnsStart)
	}
	if !connStart.IsZero() && !connDone.IsZero() {
		timing.TCPConnect = connDone.Sub(connStart)
	}
	if !tlsStart.IsZero() && !tlsDone.IsZero() {
		timing.TLSHandshake = tlsDone.Sub(tlsStart)
	}
	if !ttfb.IsZero() {
		timing.ServerTime = ttfb.Sub(start)
		timing.ResponseTime = end.Sub(ttfb)
	}
	
	result.Timing = timing

	if err != nil {
		result.Response = &Response{Error: err.Error()}
		return result
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	// Milestone 29: Response Body Limits (10MB max)
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024))
	if err != nil {
		result.Response = &Response{Error: "read body error: " + err.Error()}
		return result
	}
	
	headers := make(map[string]string)
	for k, v := range resp.Header {
		if len(v) > 0 {
			headers[k] = v[0]
		}
	}

	result.Response = &Response{
		StatusCode: resp.StatusCode,
		Headers:    headers,
		Body:       string(bodyBytes),
	}

	return result
}
