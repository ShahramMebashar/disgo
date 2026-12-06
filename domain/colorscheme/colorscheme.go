// Package colorscheme is Discourse's ColorScheme palette logic: base colors,
// built-in palettes, resolved colors and darkness.
//
// Derived from Discourse (GPLv2): app/models/color_scheme.rb, lib/color_math.rb,
// app/assets/stylesheets/common/foundation/colors.scss,
// app/serializers/color_scheme_{serializer,selectable_serializer,color_serializer}.rb.
package colorscheme

import (
	"math"
	"strconv"
)

// Color is a color_scheme_colors row (name, hex).
type Color struct{ Name, Hex string }

// Scheme is a color_schemes row with its colors in id order.
type Scheme struct {
	ID             int64
	Name           string
	BaseSchemeID   *int64
	ThemeID        *int64
	ThemeName      *string
	UserSelectable bool
	Colors         []Color
}

// BaseColors is ColorScheme.base_colors: the $name: #hex lines of colors.scss.
var BaseColors = []Color{
	{"primary", "222"}, {"secondary", "fff"}, {"tertiary", "08c"}, {"quaternary", "e45735"},
	{"header_background", "fff"}, {"header_primary", "333"}, {"highlight", "ffff4d"},
	{"selected", "d1f0ff"}, {"hover", "f2f2f2"}, {"danger", "c80001"}, {"success", "090"},
	{"love", "fa6c8d"},
}

// namesToID is ColorScheme::NAMES_TO_ID_MAP inverted (built-in palettes only).
var idToName = map[int64]string{
	-2: "Dark", -3: "Neutral", -4: "Grey Amber", -5: "Shades of Blue", -6: "Latte", -7: "Summer",
	-8: "Dark Rose", -9: "WCAG", -10: "WCAG Dark", -11: "Dracula", -12: "Solarized Light",
	-13: "Solarized Dark", -14: "Neutral Dark", -15: "Grey Amber Light", -16: "Shades of Blue Dark",
	-17: "Latte Light", -18: "Summer Dark", -19: "Rose", -20: "Dracula Light",
}

// colorsOrder is ColorScheme::COLORS_ORDER.
var colorsOrder = []string{
	"primary", "secondary", "tertiary", "quaternary", "header_background", "header_primary",
	"selected", "hover", "highlight", "danger", "success", "love",
}

func lookup(cs []Color, name string) (string, bool) {
	for _, c := range cs {
		if c.Name == name {
			return c.Hex, true
		}
	}
	return "", false
}

// merge is Hash#merge on ordered color lists.
func merge(into []Color, from []Color) []Color {
	out := append([]Color(nil), into...)
	for _, c := range from {
		replaced := false
		for i := range out {
			if out[i].Name == c.Name {
				out[i].Hex, replaced = c.Hex, true
				break
			}
		}
		if !replaced {
			out = append(out, c)
		}
	}
	return out
}

// BaseSchemeColors is ColorScheme#base_colors. Positive base ids (copies of
// theme schemes) are not modelled: they yield none, as an absent base scheme does.
func (s Scheme) BaseSchemeColors() ([]Color, bool) {
	if s.BaseSchemeID == nil {
		return BaseColors, true
	}
	if name, ok := idToName[*s.BaseSchemeID]; ok {
		return builtIn[name], true
	}
	return nil, false
}

// DefaultHex is ColorSchemeColorSerializer#default_hex.
func (s Scheme) DefaultHex(c Color) *string {
	if s.BaseSchemeID == nil {
		return &c.Hex
	}
	base, _ := s.BaseSchemeColors()
	if hex, ok := lookup(base, c.Name); ok {
		return &hex
	}
	return nil
}

// IsAdvanced is ColorSchemeColorSerializer#is_advanced.
func IsAdvanced(name string) bool {
	_, ok := lookup(BaseColors, name)
	return !ok
}

// Resolved is ColorScheme#resolved_colors.
func (s Scheme) Resolved() []Color {
	base, _ := s.BaseSchemeColors()
	merged := merge(BaseColors, base)
	var resolved []Color
	for _, c := range merged {
		if c.Name != "hover" && c.Name != "selected" {
			resolved = append(resolved, c)
		}
	}
	resolved = merge(resolved, s.Colors)
	primary, _ := lookup(resolved, "primary")
	secondary, _ := lookup(resolved, "secondary")
	if _, ok := lookup(resolved, "hover"); !ok {
		resolved = append(resolved, Color{"hover", darkLightDiff(primary, secondary, 0.94, -0.78)})
	}
	if _, ok := lookup(resolved, "selected"); !ok {
		resolved = append(resolved, Color{"selected", darkLightDiff(primary, secondary, 0.9, -0.8)})
	}
	return resolved
}

// Sorted is ColorScheme.sort_colors.
func Sorted(cs []Color) []Color {
	var out []Color
	for _, name := range colorsOrder {
		if hex, ok := lookup(cs, name); ok {
			out = append(out, Color{name, hex})
		}
	}
	for _, c := range cs {
		if _, ok := lookup(out, c.Name); !ok {
			out = append(out, c)
		}
	}
	return out
}

// IsDark is ColorScheme#is_dark?: nil without colors.
func (s Scheme) IsDark() *bool {
	if len(s.Colors) == 0 {
		return nil
	}
	r := s.Resolved()
	primary, _ := lookup(r, "primary")
	secondary, _ := lookup(r, "secondary")
	dark := brightness(primary) > brightness(secondary)
	return &dark
}

// HexForName is ColorScheme.lookup_hex_for_name: the default theme's scheme, else the base palette.
func HexForName(defaultThemeScheme *Scheme, name string) (string, bool) {
	if defaultThemeScheme != nil {
		return lookup(defaultThemeScheme.Colors, name)
	}
	return lookup(BaseColors, name)
}

func hexToRGB(c string) (int, int, int) {
	if len(c) == 3 {
		c = string([]byte{c[0], c[0], c[1], c[1], c[2], c[2]})
	}
	if len(c) != 6 {
		return 0, 0, 0
	}
	n, _ := strconv.ParseUint(c, 16, 32)
	return int(n >> 16), int(n >> 8 & 0xff), int(n & 0xff)
}

// brightness is ColorMath.brightness.
func brightness(c string) float64 {
	r, g, b := hexToRGB(c)
	return float64(r*299+g*587+b*114) / 1000.0
}

// darkLightDiff is ColorMath.dark_light_diff.
func darkLightDiff(adjusted, comparison string, lightness, darkness float64) string {
	r1, g1, b1 := hexToRGB(adjusted)
	r2, g2, b2 := hexToRGB(comparison)
	adj := darkness
	if r1*299+g1*587+b1*114 < r2*299+g2*587+b2*114 {
		adj = lightness
	}
	h, s, l := rgbToHSL(r1, g1, b1)
	if adj > 0 {
		l += (100 - l) * adj
	} else {
		l += l * adj
	}
	r, g, b := hslToRGB(h, s, l)
	return strconv.FormatInt(int64(1<<24|r<<16|g<<8|b), 16)[1:]
}

func rgbToHSL(ri, gi, bi int) (float64, float64, float64) {
	r, g, b := float64(ri)/255, float64(gi)/255, float64(bi)/255
	hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l := (hi + lo) / 2
	var h, s float64
	if hi != lo {
		d := hi - lo
		if l >= 0.5 {
			s = d / (2 - hi - lo)
		} else {
			s = d / (hi + lo)
		}
		switch hi {
		case r:
			h = (g - b) / d
			if g < b {
				h += 6
			}
		case g:
			h = (b-r)/d + 2
		default:
			h = (r-g)/d + 4
		}
		h /= 6
	}
	return math.Round(h * 360), math.Round(s * 100), math.Round(l * 100)
}

func hslToRGB(h, s, l float64) (int, int, int) {
	h, s, l = h/360, s/100, l/100
	r, g, b := l, l, l
	if s != 0 {
		q := l + s - l*s
		if l < 0.5 {
			q = l * (1 + s)
		}
		p := 2*l - q
		r, g, b = hueToRGB(p, q, h+1.0/3), hueToRGB(p, q, h), hueToRGB(p, q, h-1.0/3)
	}
	return int(math.Round(r * 255)), int(math.Round(g * 255)), int(math.Round(b * 255))
}

func hueToRGB(p, q, t float64) float64 {
	if t < 0 {
		t++
	}
	if t > 1 {
		t--
	}
	switch {
	case t < 1.0/6:
		return p + (q-p)*6*t
	case t < 0.5:
		return q
	case t < 2.0/3:
		return p + (q-p)*(2.0/3-t)*6
	}
	return p
}
