package secrets

import (
	"strings"
)

// Masker safely scrubs sensitive information from outputs.
type Masker struct {
	store *Store
}

// NewMasker creates a new masker aware of current secrets.
func NewMasker(store *Store) *Masker {
	return &Masker{
		store: store,
	}
}

// MaskString replaces any known secret values in the input string with "********".
func (m *Masker) MaskString(input string) string {
	if input == "" {
		return ""
	}
	
	vals := m.store.ListValues()
	result := input
	for _, v := range vals {
		if v != "" {
			result = strings.ReplaceAll(result, v, "********")
		}
	}
	return result
}
