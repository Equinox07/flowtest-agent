package environment

import (
	"regexp"
)

var templateRegex = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_\-\.]+)\s*\}\}`)

// Interpolator handles substituting variables within strings.
type Interpolator struct {
	store *Store
}

// NewInterpolator creates a new Interpolator bounded to a specific Store.
func NewInterpolator(store *Store) *Interpolator {
	return &Interpolator{store: store}
}

// Render replaces all occurrence of {{variable}} in the input string 
// with the resolved value from the environment store.
// Unresolved variables are left intact.
func (i *Interpolator) Render(input string) string {
	return templateRegex.ReplaceAllStringFunc(input, func(match string) string {
		submatches := templateRegex.FindStringSubmatch(match)
		if len(submatches) < 2 {
			return match
		}
		key := submatches[1]

		if val, ok := i.store.Get(key); ok {
			return val
		}

		// Keep original if not found
		return match
	})
}
