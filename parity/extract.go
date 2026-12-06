package parity

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

type routeEntry struct {
	Verb         string `json:"verb"`
	Path         string `json:"path"`
	Controller   string `json:"controller"`
	Action       string `json:"action"`
	Alternatives []struct {
		Controller string `json:"controller"`
		Action     string `json:"action"`
	} `json:"alternatives"`
}

// Extract builds the inventory of units from the reference tree and routes.json.
func Extract(refRoot string, routesJSON io.Reader) ([]Unit, error) {
	x := &extractor{root: refRoot, seen: map[string]bool{}}
	var routes []routeEntry
	if err := json.NewDecoder(routesJSON).Decode(&routes); err != nil {
		return nil, fmt.Errorf("routes.json: %w", err)
	}
	for _, r := range routes {
		if oracleRoutePath(r.Path) {
			continue
		}
		var src Source
		if r.Controller != "" && r.Action != "" {
			src = x.controllerSource(r.Controller)
		}
		x.add(Route, "route:"+r.Verb+" "+r.Path, src)
		acts := [][2]string{{r.Controller, r.Action}}
		for _, a := range r.Alternatives {
			acts = append(acts, [2]string{a.Controller, a.Action})
		}
		for _, a := range acts {
			if a[0] == "" || a[1] == "" || oracleController(a[0]) {
				continue
			}
			x.add(Action, "action:"+a[0]+"#"+a[1], x.controllerSource(a[0]))
		}
	}
	steps := []func() error{
		func() error { return x.rbTree(Serializer, "app/serializers", "serializer:") },
		func() error { return x.rbTree(Model, "app/models", "model:") },
		x.jobs,
		x.siteSettings,
		x.migrations,
		x.specs,
		x.plugins,
	}
	for _, s := range steps {
		if err := s(); err != nil {
			return nil, err
		}
	}
	if x.dups > 0 {
		fmt.Fprintf(os.Stderr, "parity: warning: %d duplicate unit ids dropped during extraction\n", x.dups)
	}
	sortUnits(x.units)
	return x.units, nil
}

// The oracle helper plugin exists only in the reference image and is never
// shipped, so its routes and actions are not porting work.
func oracleController(c string) bool { return strings.HasPrefix(c, "disgo_oracle/") }

func oracleRoutePath(path string) bool { return strings.HasPrefix(path, "/disgo-oracle/") }

// IsOracleUnit reports whether a unit id belongs to the oracle helper plugin.
func IsOracleUnit(id string) bool {
	if rest, ok := strings.CutPrefix(id, "action:"); ok {
		return oracleController(rest)
	}
	if rest, ok := strings.CutPrefix(id, "route:"); ok {
		_, path, _ := strings.Cut(rest, " ")
		return oracleRoutePath(path)
	}
	return false
}

type extractor struct {
	root  string
	units []Unit
	seen  map[string]bool
	dups  int
	err   error
}

func (x *extractor) add(k Kind, id string, src Source) {
	if x.seen[id] {
		x.dups++
		return
	}
	x.seen[id] = true
	x.units = append(x.units, Unit{ID: id, Kind: k, Source: src, Status: Todo})
}

func (x *extractor) fileSource(rel string) Source {
	b, err := os.ReadFile(filepath.Join(x.root, rel))
	if err != nil {
		if x.err == nil {
			x.err = err
		}
		return Source{}
	}
	return Source{Path: rel, SHA256: sum(b)}
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// controllerSource finds the controller file in core, then in plugins.
func (x *extractor) controllerSource(ctrl string) Source {
	name := ctrl + "_controller.rb"
	cands := []string{filepath.Join("app/controllers", name)}
	if m, _ := filepath.Glob(filepath.Join(x.root, "plugins", "*", "app/controllers", name)); len(m) > 0 {
		for _, p := range m { // Glob output is sorted
			rel, _ := filepath.Rel(x.root, p)
			cands = append(cands, rel)
		}
	}
	for _, c := range cands {
		if st, err := os.Stat(filepath.Join(x.root, c)); err == nil && !st.IsDir() {
			return x.fileSource(c)
		}
	}
	return Source{}
}

func (x *extractor) walk(dir string, fn func(rel string, d fs.DirEntry)) error {
	base := filepath.Join(x.root, dir)
	if _, err := os.Stat(base); os.IsNotExist(err) {
		return nil // absent directory yields no units
	}
	return filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(x.root, p)
			fn(filepath.ToSlash(rel), d)
		}
		return nil
	})
}

func (x *extractor) rbTree(k Kind, dir, prefix string) error {
	err := x.walk(dir, func(rel string, _ fs.DirEntry) {
		if !strings.HasSuffix(rel, ".rb") {
			return
		}
		x.add(k, prefix+strings.TrimSuffix(strings.TrimPrefix(rel, dir+"/"), ".rb"), x.fileSource(rel))
	})
	if err != nil {
		return err
	}
	return x.err
}

func (x *extractor) jobs() error {
	err := x.walk("app/jobs", func(rel string, _ fs.DirEntry) {
		if !strings.HasSuffix(rel, ".rb") {
			return
		}
		sub := strings.TrimSuffix(strings.TrimPrefix(rel, "app/jobs/"), ".rb")
		k := Job
		if strings.HasPrefix(sub, "scheduled/") {
			k = ScheduledJob
		}
		x.add(k, string(k)+":"+sub, x.fileSource(rel))
	})
	if err != nil {
		return err
	}
	return x.err
}

// siteSettings emits a unit per setting of core and bundled-plugin settings
// files; each unit hashes only its own YAML node.
func (x *extractor) siteSettings() error {
	files, err := SettingsFiles(x.root)
	if err != nil {
		return err
	}
	for _, rel := range files {
		if err := x.settingsFile(rel); err != nil {
			return err
		}
	}
	return nil
}

func (x *extractor) settingsFile(rel string) error {
	b, err := os.ReadFile(filepath.Join(x.root, rel))
	if err != nil {
		return err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return fmt.Errorf("%s: %w", rel, err)
	}
	if len(doc.Content) == 0 {
		return nil // an empty plugin settings file
	}
	if doc.Content[0].Kind != yaml.MappingNode {
		return fmt.Errorf("%s: want top-level mapping", rel)
	}
	for i := 0; i+1 < len(doc.Content[0].Content); i += 2 {
		cat := doc.Content[0].Content[i+1]
		if cat.Kind != yaml.MappingNode {
			continue
		}
		for j := 0; j+1 < len(cat.Content); j += 2 {
			key, node := cat.Content[j], cat.Content[j+1]
			nb, err := yaml.Marshal(node)
			if err != nil {
				return err
			}
			x.add(SiteSetting, "site_setting:"+key.Value, Source{Path: rel, SHA256: sum(nb)})
		}
	}
	return nil
}

var migVersion = regexp.MustCompile(`^(\d+)_.*\.rb$`)

func (x *extractor) migrations() error {
	for _, dir := range []string{"db/migrate", "db/post_migrate"} {
		err := x.walk(dir, func(rel string, d fs.DirEntry) {
			if m := migVersion.FindStringSubmatch(d.Name()); m != nil {
				x.add(Migration, "migration:"+m[1], x.fileSource(rel))
			}
		})
		if err != nil {
			return err
		}
	}
	return x.err
}

func (x *extractor) specs() error {
	for _, d := range []string{"requests", "models", "services", "lib", "jobs", "serializers"} {
		dir := "spec/" + d
		if _, err := os.Stat(filepath.Join(x.root, dir)); os.IsNotExist(err) {
			continue
		}
		err := x.walk(dir, func(rel string, _ fs.DirEntry) {
			if strings.HasSuffix(rel, "_spec.rb") {
				x.add(Spec, "spec:"+rel, x.fileSource(rel))
			}
		})
		if err != nil {
			return err
		}
	}
	return x.err
}

func (x *extractor) plugins() error {
	es, err := os.ReadDir(filepath.Join(x.root, "plugins"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range es {
		if !e.IsDir() {
			continue
		}
		var src Source
		if _, err := os.Stat(filepath.Join(x.root, "plugins", e.Name(), "plugin.rb")); err == nil {
			src = x.fileSource("plugins/" + e.Name() + "/plugin.rb")
		}
		x.add(Plugin, "plugin:"+e.Name(), src)
	}
	return x.err
}
