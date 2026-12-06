package colorscheme

import "testing"

func TestDarkLightDiffMatchesColorMath(t *testing.T) {
	// The base palette's hover (f2f2f2, colors.scss) and the Dark built-in's
	// hover (313131, BUILT_IN_SCHEMES) are what dark_light_diff derives.
	if got := darkLightDiff("222222", "ffffff", 0.94, -0.78); got != "f2f2f2" {
		t.Errorf("light hover = %s, want f2f2f2", got)
	}
	if got := darkLightDiff("dddddd", "222222", 0.94, -0.78); got != "313131" {
		t.Errorf("dark hover = %s, want 313131", got)
	}
}

func TestResolvedFillsHoverAndSelectedAndSorts(t *testing.T) {
	base := int64(-2)
	s := Scheme{BaseSchemeID: &base, Colors: []Color{{"primary", "dddddd"}, {"secondary", "222222"}, {"love_low", "4b3f50"}}}
	got := Sorted(s.Resolved())
	if got[0].Name != "primary" || got[6].Name != "selected" || got[7].Name != "hover" || got[len(got)-1].Name != "love_low" {
		t.Fatalf("sorted resolved order %v", got)
	}
	if d := s.IsDark(); d == nil || !*d {
		t.Error("a light-on-dark palette is dark")
	}
	if hex := *s.DefaultHex(Color{"tertiary", "000000"}); hex != "099dd7" {
		t.Errorf("default_hex from the Dark built-in = %s", hex)
	}
	if s.DefaultHex(Color{"love_low", "4b3f50"}) != nil {
		t.Error("a color absent from the base palette has no default_hex")
	}
	if (Scheme{}).IsDark() != nil {
		t.Error("is_dark? is nil without colors")
	}
}

func TestHexForNameFallsBackToBasePalette(t *testing.T) {
	if hex, _ := HexForName(nil, "header_primary"); hex != "333" {
		t.Errorf("base header_primary = %s", hex)
	}
	s := &Scheme{Colors: []Color{{"header_primary", "abcdef"}}}
	if hex, _ := HexForName(s, "header_primary"); hex != "abcdef" {
		t.Errorf("scheme header_primary = %s", hex)
	}
}
