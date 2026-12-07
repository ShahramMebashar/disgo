// Derived from Discourse app/views/common/_discourse_splash.html.erb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package layout

import (
	"strings"
	"text/template"
)

var splashTemplate = template.Must(template.ParseFS(templateFiles, "templates/splash.html"))

// splash renders common/_discourse_splash without a custom splash image
// (splash_screen_image needs the upload store): the palette rules for a dark
// default palette, a forced mode, or light then dark by media query.
func (sh *Shell) splash() (string, error) {
	var b strings.Builder
	err := splashTemplate.Execute(&b, struct{ Schemes, Nonce string }{sh.splashSchemes(), sh.Nonce})
	return b.String(), err
}

func (sh *Shell) splashSchemes() string {
	switch {
	case sh.darkScheme():
		return splashPalette("      ", sh.lightHex("secondary"), sh.lightHex("tertiary"))
	case sh.forcedMode() == "light":
		return splashPalette("      ", sh.lightHex("secondary"), sh.lightHex("tertiary"))
	case sh.forcedMode() == "dark":
		return splashPalette("      ", sh.darkHex("secondary"), sh.darkHex("tertiary"))
	}
	return "      /* user picked a theme a light scheme and also enabled a dark scheme */\n\n" +
		"      /* deal with light scheme first */\n" +
		"      @media (prefers-color-scheme: light) {\n" +
		splashPalette("        ", sh.lightHex("secondary"), sh.lightHex("tertiary")) +
		"      }\n\n" +
		"      /* then deal with dark scheme */\n" +
		"      @media (prefers-color-scheme: dark) {\n" +
		splashPalette("        ", sh.darkHex("secondary"), sh.darkHex("tertiary")) +
		"      }\n"
}

// splashPalette is the html background and #d-splash dot colour rules.
func splashPalette(indent, background, dot string) string {
	return indent + "html {\n" +
		indent + "  background-color: #" + hexOnly(background) + ";\n" +
		indent + "}\n\n" +
		indent + "#d-splash {\n" +
		indent + "  --dot-color: #" + hexOnly(dot) + ";\n" +
		indent + "}\n"
}

// hexOnly keeps a colour's hex digits: the value lands in a <style> block.
func hexOnly(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F' {
			return r
		}
		return -1
	}, s)
}
