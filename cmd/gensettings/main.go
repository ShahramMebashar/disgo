// Command gensettings generates domain/settings/zz_generated.go (every core and
// bundled-plugin site setting, in Discourse's load order) and
// domain/settings/zz_markers_test.go (one parity-marked test per client
// setting) and the oracle case comparing every client setting's value in the
// preload (oracle/corpus/layout/html-preload-site-settings.yaml) from the
// reference tree. With -check it exits 1 when any of them is stale.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	genPath     = "domain/settings/zz_generated.go"
	markersPath = "domain/settings/zz_markers_test.go"
	casePath    = "oracle/corpus/layout/html-preload-site-settings.yaml"
)

// computed are the client settings app/models/site_setting.rb appends after
// loading every YAML file (:146, :204, :414, :426, :428-436), in that order.
var computed = []string{
	"available_locales",
	"available_content_localization_locales",
	"require_invite_code",
	"site_logo_dimensions",
	"site_logo_url",
	"site_logo_small_url",
	"site_mobile_logo_url",
	"site_favicon_url",
	"site_logo_dark_url",
	"site_logo_small_dark_url",
	"site_mobile_logo_dark_url",
}

func main() {
	ref := flag.String("ref", "_reference/discourse", "Discourse reference tree")
	check := flag.Bool("check", false, "exit 1 if the generated files are stale")
	flag.Parse()
	stale, err := run(*ref, *check)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gensettings:", err)
		os.Exit(2)
	}
	if len(stale) > 0 {
		fmt.Fprintf(os.Stderr, "gensettings: stale %s; run go run ./cmd/gensettings\n", strings.Join(stale, ", "))
		os.Exit(1)
	}
}

func run(ref string, check bool) ([]string, error) {
	gen, markers, oracleCase, err := generate(ref)
	if err != nil {
		return nil, err
	}
	var stale []string
	for path, want := range map[string][]byte{genPath: gen, markersPath: markers, casePath: oracleCase} {
		if !check {
			if err := os.WriteFile(path, want, 0o644); err != nil {
				return nil, err
			}
			continue
		}
		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
			stale = append(stale, path)
		}
	}
	sort.Strings(stale)
	return stale, nil
}

func generate(ref string) (gen, markers, oracleCase []byte, err error) {
	defs, err := loadDefs(ref)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := checkSupported(defs); err != nil {
		return nil, nil, nil, err
	}
	if err := checkGlobals(ref, defs); err != nil {
		return nil, nil, nil, err
	}
	for _, name := range computed {
		defs = append(defs, def{Def: Def{Name: name, Client: true, Computed: true}})
	}
	plugins, err := pluginEnabledSettings(ref)
	if err != nil {
		return nil, nil, nil, err
	}
	locales, err := localeValues(ref)
	if err != nil {
		return nil, nil, nil, err
	}
	if gen, err = emitDefs(defs, plugins, locales); err != nil {
		return nil, nil, nil, err
	}
	if markers, err = emitMarkers(defs); err != nil {
		return nil, nil, nil, err
	}
	return gen, markers, emitCase(defs), nil
}

// checkSupported refuses definitions domain/settings cannot serve exactly.
func checkSupported(defs []def) error {
	for _, d := range defs {
		if d.Client && d.Type == "objects" {
			return fmt.Errorf("%s: client objects setting needs SchemaSettingsObjectValidator.hydrate_uploads, not ported", d.Name)
		}
	}
	return nil
}

// checkGlobals refuses settings GlobalSetting shadows by default
// (lib/site_setting_extension.rb:1497-1505): a key of config/global_settings.yml
// with a non-blank default. Shadowing through DISCOURSE_* env vars is
// deployment state and is not modelled.
func checkGlobals(ref string, defs []def) error {
	b, err := os.ReadFile(filepath.Join(ref, "config", "global_settings.yml"))
	if err != nil {
		return err
	}
	globals := map[string]any{}
	if err := yaml.Unmarshal(b, &globals); err != nil {
		return err
	}
	for _, d := range defs {
		if v, ok := globals[d.Name]; ok && v != nil && v != "" {
			return fmt.Errorf("%s is shadowed by GlobalSetting default %v, not modelled", d.Name, v)
		}
	}
	return nil
}

type localeValue struct{ Value, NativeName string }

// localeValues is LocaleSiteSetting.values (app/models/locale_site_setting.rb):
// config/locales/client.*.yml locales, sorted, with names.yml native names.
// No bundled plugin registers a locale.
func localeValues(ref string) ([]localeValue, error) {
	files, err := filepath.Glob(filepath.Join(ref, "config", "locales", "client.*.yml"))
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(ref, "config", "locales", "names.yml"))
	if err != nil {
		return nil, err
	}
	var names map[string]struct {
		NativeName string `yaml:"nativeName"`
	}
	if err := yaml.Unmarshal(b, &names); err != nil {
		return nil, err
	}
	var codes []string
	for _, f := range files {
		parts := strings.Split(filepath.Base(f), ".")
		codes = append(codes, parts[len(parts)-2])
	}
	sort.Strings(codes)
	out := make([]localeValue, 0, len(codes))
	for _, c := range codes {
		n, ok := names[c]
		if !ok {
			n = names[strings.Split(c, "_")[0]]
		}
		out = append(out, localeValue{c, n.NativeName})
	}
	return out, nil
}

func jsonText(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}
