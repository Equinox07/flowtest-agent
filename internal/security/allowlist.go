package security

import (
	"fmt"
	"net"
	"net/url"
)

// Allowlist restricts outbound connections (for tests and proxies) to approved destinations.
type Allowlist struct {
	allowedIPs   map[string]bool
	allowedHosts map[string]bool
}

// NewAllowlist creates an allowlist with safe defaults for local agent access.
func NewAllowlist() *Allowlist {
	al := &Allowlist{
		allowedIPs:   make(map[string]bool),
		allowedHosts: make(map[string]bool),
	}

	// Default allow local loopback
	al.AddIP("127.0.0.1")
	al.AddIP("::1")
	al.AddHost("localhost")

	return al
}

// AddIP explicitly allows an IP.
func (a *Allowlist) AddIP(ip string) {
	a.allowedIPs[ip] = true
}

// AddHost explicitly allows a hostname.
func (a *Allowlist) AddHost(host string) {
	a.allowedHosts[host] = true
}

// IsAllowed checks if the target URL is permitted by the allowlist.
// It also blocks known dangerous IP ranges by default (e.g. AWS metadata 169.254.169.254).
func (a *Allowlist) IsAllowed(targetURL string) (bool, error) {
	u, err := url.Parse(targetURL)
	if err != nil {
		return false, fmt.Errorf("invalid url: %w", err)
	}

	host := u.Hostname()

	// 1. Check dangerous metadata IPs explicitly
	if host == "169.254.169.254" {
		return false, nil
	}

	// 2. Check exact host match
	if a.allowedHosts[host] {
		return true, nil
	}

	// 3. Resolve and check IP match
	ips, err := net.LookupIP(host)
	if err != nil {
		// If it's an IP address itself, LookupIP parses it correctly.
		// If it fails to resolve, we cannot guarantee safety, so deny.
		return false, fmt.Errorf("failed to resolve host: %w", err)
	}

	for _, ip := range ips {
		if a.allowedIPs[ip.String()] {
			return true, nil
		}
	}

	return false, nil
}
