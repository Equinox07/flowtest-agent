package enrollment

import (
	"fmt"
	"strings"
)

// tokenPrefix is the required prefix for one-time enrollment tokens issued
// by FlowTest Cloud.
const tokenPrefix = "ft_enroll_"

// ValidateTokenFormat performs cheap, local validation of an enrollment
// token's shape before it is ever sent over the network. It cannot detect
// expiry or reuse — those are authoritative on the cloud side.
func ValidateTokenFormat(token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("enrollment token must not be empty")
	}
	if !strings.HasPrefix(token, tokenPrefix) {
		return fmt.Errorf("enrollment token must start with %q", tokenPrefix)
	}
	if len(token) <= len(tokenPrefix) {
		return fmt.Errorf("enrollment token is missing its identifier suffix")
	}
	return nil
}
