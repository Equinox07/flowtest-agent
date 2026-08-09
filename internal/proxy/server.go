package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"go.uber.org/zap"

	"github.com/deeperlabs-tech/flowtest-agent/internal/security"
)

// Server handles inbound HTTP traffic and decides whether to route it to the 
// mock runtime, reverse proxy it to a target, or a combination of both.
type Server struct {
	logger      *zap.Logger
	routes      []Route
	mockHandler http.Handler
	allowlist   *security.Allowlist
}

// NewServer creates a new proxy server.
func NewServer(logger *zap.Logger, routes []Route, mockHandler http.Handler, allowlist *security.Allowlist) *Server {
	return &Server{
		logger:      logger,
		routes:      routes,
		mockHandler: mockHandler,
		allowlist:   allowlist,
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Find matching route by prefix
	var matchedRoute *Route
	for _, route := range s.routes {
		if strings.HasPrefix(r.URL.Path, route.Prefix) {
			matchedRoute = &route
			break
		}
	}

	if matchedRoute == nil {
		// Fallback to mock only if no route is defined
		s.mockHandler.ServeHTTP(w, r)
		return
	}

	s.logger.Debug("Matched proxy route", zap.String("route", matchedRoute.Name), zap.String("mode", string(matchedRoute.Mode)))

	switch matchedRoute.Mode {
	case ModeMockOnly:
		s.mockHandler.ServeHTTP(w, r)
	case ModeProxyOnly:
		s.proxyRequest(w, r, matchedRoute)
	case ModeMockThenProxy:
		// Not fully implementable with standard http.Handler unless we capture the response.
		// For MVP, we'll try mock, and if it's 404, we'll proxy. (Simplified).
		// A full implementation requires a ResponseWriter wrapper.
		// For now, proxy fallback is fine.
		cw := &captureWriter{w: w}
		s.mockHandler.ServeHTTP(cw, r)
		if cw.statusCode == http.StatusNotFound {
			s.proxyRequest(w, r, matchedRoute)
		}
	case ModeProxyThenMock:
		// Try proxy, if 404, try mock
		cw := &captureWriter{w: w}
		s.proxyRequest(cw, r, matchedRoute)
		if cw.statusCode == http.StatusNotFound {
			s.mockHandler.ServeHTTP(w, r)
		}
	default:
		http.Error(w, "Invalid route mode", http.StatusInternalServerError)
	}
}

func (s *Server) proxyRequest(w http.ResponseWriter, r *http.Request, route *Route) {
	allowed, err := s.allowlist.IsAllowed(route.Target)
	if err != nil || !allowed {
		s.logger.Warn("Proxy target denied by allowlist", zap.String("target", route.Target), zap.Error(err))
		http.Error(w, "Forbidden: Target not allowlisted", http.StatusForbidden)
		return
	}

	targetURL, err := url.Parse(route.Target)
	if err != nil {
		http.Error(w, "Invalid proxy target", http.StatusInternalServerError)
		return
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	
	// Strip prefix before forwarding
	r.URL.Path = strings.TrimPrefix(r.URL.Path, route.Prefix)
	
	proxy.ServeHTTP(w, r)
}

// captureWriter is a simple ResponseWriter wrapper to catch 404s for fallback logic.
type captureWriter struct {
	w          http.ResponseWriter
	statusCode int
}

func (cw *captureWriter) Header() http.Header {
	return cw.w.Header()
}

func (cw *captureWriter) Write(b []byte) (int, error) {
	if cw.statusCode == 0 {
		cw.statusCode = http.StatusOK
	}
	if cw.statusCode == http.StatusNotFound {
		return len(b), nil // discard
	}
	return cw.w.Write(b)
}

func (cw *captureWriter) WriteHeader(statusCode int) {
	cw.statusCode = statusCode
	if statusCode != http.StatusNotFound {
		cw.w.WriteHeader(statusCode)
	}
}
