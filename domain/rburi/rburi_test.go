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

func TestEncodeComponent(t *testing.T) {
	for s, want := range map[string]string{
		"admin1": "admin1", "zoë": "zo%C3%AB", "a b%": "a%20b%25", "x.y-z_~": "x.y-z_~", "a<b>\"": "a%3Cb%3E%22", "a/b?c": "a/b?c",
	} {
		if got := rburi.EncodeComponent(s); got != want {
			t.Errorf("EncodeComponent(%q) = %q, want %q", s, got, want)
		}
	}
}

func TestRootDomain(t *testing.T) {
	for link, want := range map[string]string{
		"https://www.example.co.uk/a": "example.co.uk", " http://sub.example.com ": "example.com", "http://localhost:3000/x": "localhost", "": "",
	} {
		if got, _ := rburi.RootDomain(link); got != want {
			t.Errorf("RootDomain(%q) = %q, want %q", link, got, want)
		}
	}
}
