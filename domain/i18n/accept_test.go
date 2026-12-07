package i18n

import "testing"

func TestParseAcceptLanguage(t *testing.T) {
	available := []string{"en", "fr", "pt_BR", "zh_TW"}
	for _, c := range []struct{ header, want string }{
		{"", "en"},
		{"fr-CA,fr;q=0.9", "fr"},
		{"de;q=0.9,pt-BR;q=0.5", "pt_BR"},
		{"zh_TW", "zh_TW"},
		{"ja, *", "en"},
		{"en;q=0.1, fr;q=0.8", "fr"},
	} {
		if got := ParseAcceptLanguage(c.header, available, "en"); got != c.want {
			t.Errorf("ParseAcceptLanguage(%q) = %q, want %q", c.header, got, c.want)
		}
	}
}
