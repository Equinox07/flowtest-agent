package enrollment

import "testing"

func TestValidateTokenFormat(t *testing.T) {
	cases := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{"valid", "ft_enroll_abc123", false},
		{"empty", "", true},
		{"wrong prefix", "enroll_abc123", true},
		{"prefix only", "ft_enroll_", true},
		{"whitespace only", "   ", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateTokenFormat(tc.token)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateTokenFormat(%q) error = %v, wantErr %v", tc.token, err, tc.wantErr)
			}
		})
	}
}
