package rburi_test

import (
	"testing"

	"app/domain/rburi"
)

func TestValid(t *testing.T) {
	for s, want := range map[string]bool{
		"https://www.example.com/a?b=c#d": true, "https://example.com/%E2%9C%93": true,
		"https://exämple.com": false, "https://example.com/a b": false, "https://x.com/<y>": false, "https://x.com/%zz": false,
	} {
		if got := rburi.Valid(s); got != want {
			t.Errorf("Valid(%q) = %v, want %v", s, got, want)
		}
	}
}
