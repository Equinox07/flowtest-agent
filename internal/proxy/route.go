package proxy

type Mode string

const (
	ModeMockOnly      Mode = "MOCK_ONLY"
	ModeProxyOnly     Mode = "PROXY_ONLY"
	ModeMockThenProxy Mode = "MOCK_THEN_PROXY"
	ModeProxyThenMock Mode = "PROXY_THEN_MOCK"
)

// Route defines how traffic for a specific prefix should be handled.
type Route struct {
	Name   string `yaml:"name"`
	Prefix string `yaml:"prefix"`
	Target string `yaml:"target"`
	Mode   Mode   `yaml:"mode"`
}
