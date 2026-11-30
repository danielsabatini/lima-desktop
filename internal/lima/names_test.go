package lima

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		valid bool
	}{
		{name: "simple", input: "default", valid: true},
		{name: "digits and mixed case", input: "Dev2", valid: true},
		{name: "every separator", input: "a.b_c-d", valid: true},
		{name: "maximum length", input: strings.Repeat("a", 76), valid: true},
		{name: "too long", input: strings.Repeat("a", 77)},
		{name: "empty", input: ""},
		{name: "leading hyphen looks like a flag", input: "-f"},
		{name: "trailing separator", input: "dev-"},
		{name: "double separator", input: "dev--1"},
		{name: "space", input: "dev 1"},
		{name: "path traversal", input: ".."},
		{name: "slash", input: "a/b"},
		{name: "shell metacharacters", input: "a;rm"},
		{name: "trailing newline", input: "dev\n"},
		{name: "non ASCII letter", input: "ação"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateName(tt.input)

			if tt.valid && err != nil {
				t.Fatalf("ValidateName(%q) error = %v, want nil", tt.input, err)
			}
			if !tt.valid && !errors.Is(err, ErrInvalidName) {
				t.Fatalf("ValidateName(%q) error = %v, want %v", tt.input, err, ErrInvalidName)
			}
		})
	}
}
