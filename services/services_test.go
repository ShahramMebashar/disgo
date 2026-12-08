package services

import (
	"strings"
	"testing"
	"testing/fstest"

	"go.laravel.com/config"
)

func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		r := recover()
		if s, _ := r.(string); !strings.Contains(s, want) {
			t.Fatalf("panic %v, want one containing %q", r, want)
		}
	}()
	f()
}

// Startup refuses missing server strings and, in production, a binary that
// does not know its revision; elsewhere the revision is "dev".
func TestNewRefusesToStartWithoutStringsOrRevision(t *testing.T) {
	if s := New(config.NewEnv(map[string]string{"APP_ENV": "testing"}), nil); s.Revision == "" || s.BaseURL != "http://localhost" {
		t.Fatalf("services %+v", s)
	}
	mustPanic(t, "no build revision", func() { New(config.NewEnv(map[string]string{"APP_ENV": "production"}), nil) })
	saved := locales
	defer func() { locales = saved }()
	locales = fstest.MapFS{}
	mustPanic(t, "server strings", func() { New(config.NewEnv(nil), nil) })
	locales = fstest.MapFS{"rebrand.yaml": {Data: []byte("[]\n")}, "server.en.yml": {Data: []byte("en: [unclosed\n")}}
	mustPanic(t, "server strings", func() { New(config.NewEnv(nil), nil) })
}
