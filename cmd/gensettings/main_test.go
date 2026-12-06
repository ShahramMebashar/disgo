package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeYAML(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "settings.yml")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadFileKeepsPsychKinds(t *testing.T) {
	defs, err := loadFile(writeYAML(t, `
area:
  a: 150_000
  b:
    default: 1.0
    client: true
  c:
    type: float
    default: 2
  d: "5"
  e:
    default: x
    enum: SomeEnum
`), "")
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name, def, typ string
		kind           Kind
	}{
		{"a", "150000", "integer", KindInt},
		{"b", "1", "float", KindFloat},
		{"c", "2", "float", KindInt},
		{"d", "5", "string", KindString},
		{"e", "x", "enum", KindString},
	}
	for i, w := range want {
		d := defs[i]
		if d.Name != w.name || d.Default != w.def || d.Type != w.typ || d.DefaultKind != w.kind {
			t.Errorf("%d: got %s %q %s %d, want %+v", i, d.Name, d.Default, d.Type, d.DefaultKind, w)
		}
	}
	if !defs[1].Client {
		t.Error("b should be client")
	}
}

func TestLoadFileRefusesYAML11Booleans(t *testing.T) {
	_, err := loadFile(writeYAML(t, "area:\n  a: yes\n"), "")
	if err == nil || !strings.Contains(err.Error(), "YAML 1.1") {
		t.Fatalf("err = %v", err)
	}
}

func TestRedefineKeepsPositionAndAccumulates(t *testing.T) {
	old := def{Def: Def{Name: "s", Type: "bool", Default: "true", DefaultKind: KindBool, Client: true, Secret: true}}
	err := redefine(&old, def{Def: Def{Name: "s", Type: "bool", Default: "false", DefaultKind: KindBool, Hidden: true, Plugin: "p"}})
	if err != nil {
		t.Fatal(err)
	}
	if old.Default != "false" || !old.Client || !old.Hidden || !old.Secret || old.Plugin != "p" {
		t.Errorf("merged = %+v", old.Def)
	}
	notClient := def{Def: Def{Name: "s"}}
	if err := redefine(&notClient, def{Def: Def{Name: "s", Client: true}}); err == nil {
		t.Error("adding client: true on redefinition must be refused")
	}
}
