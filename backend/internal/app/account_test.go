package app

import "testing"

func TestValidatePasswordChange(t *testing.T) {
	tests := []struct {
		name    string
		current string
		next    string
		wantErr bool
	}{
		{"valid", "old-password", "new-password", false},
		{"empty current", "", "new-password", true},
		{"short new", "old-password", "short", true},
		{"same", "old-password", "old-password", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := validatePasswordChange(tc.current, tc.next)
			if (got != "") != tc.wantErr {
				t.Errorf("validatePasswordChange(%q, %q) = %q, wantErr %v", tc.current, tc.next, got, tc.wantErr)
			}
		})
	}
}
