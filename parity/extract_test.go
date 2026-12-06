package parity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustExtract(t *testing.T, ref, routes string) []Unit {
	t.Helper()
	f, err := os.Open(routes)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	us, err := Extract(ref, f)
	if err != nil {
		t.Fatal(err)
	}
	return us
}

func assertHas(t *testing.T, us []Unit, id string, k Kind) {
	t.Helper()
	for _, u := range us {
		if u.ID == id {
			if u.Kind != k {
				t.Fatalf("%s kind %s, want %s", id, u.Kind, k)
			}
			return
		}
	}
	t.Fatalf("missing unit %s", id)
}

func find(us []Unit, id string) Unit {
	for _, u := range us {
		if u.ID == id {
			return u
		}
	}
	return Unit{}
}

func TestExtractFindsSrvStatusRouteAndAction(t *testing.T) {
	us := mustExtract(t, "testdata/ref", "testdata/routes.json")
	assertHas(t, us, "route:GET /srv/status", Route)
	assertHas(t, us, "action:forums#status", Action)
	assertHas(t, us, "scheduled_job:scheduled/about_stats", ScheduledJob)
	assertHas(t, us, "site_setting:title", SiteSetting)
	assertHas(t, us, "action:qunit#theme", Action)
	assertHas(t, us, "route:ANY /mount", Route)
	assertHas(t, us, "job:onceoff/fix", Job)
	assertHas(t, us, "serializer:about_serializer", Serializer)
	assertHas(t, us, "model:user", Model)
	assertHas(t, us, "migration:20120311163914", Migration)
	assertHas(t, us, "migration:20260112082200", Migration)
	assertHas(t, us, "spec:spec/requests/forums_spec.rb", Spec)
	assertHas(t, us, "plugin:poll", Plugin)
	assertHas(t, us, "site_setting:poll_maximum_options", SiteSetting)
	if s := find(us, "site_setting:poll_enabled").Source; s.Path != "plugins/poll/config/settings.yml" || len(s.SHA256) != 64 {
		t.Fatalf("plugin setting source %+v", s)
	}
	if s := find(us, "route:GET /srv/status").Source; s.Path != "app/controllers/forums_controller.rb" || len(s.SHA256) != 64 {
		t.Fatalf("route source %+v", s)
	}
	if s := find(us, "route:ANY /mount").Source; s != (Source{}) {
		t.Fatalf("mount source %+v", s)
	}
	if s := find(us, "action:qunit#theme").Source; s != (Source{}) {
		t.Fatalf("missing controller should leave empty source: %+v", s)
	}
	for _, u := range us {
		if strings.HasPrefix(u.ID, "action:") && u.ID == "action:#" {
			t.Fatal("empty action unit")
		}
	}
}

func TestSiteSettingHashIsPerSetting(t *testing.T) {
	dir := t.TempDir()
	write := func(body string) Unit {
		must(t, os.MkdirAll(filepath.Join(dir, "config"), 0o755))
		must(t, os.WriteFile(filepath.Join(dir, "config/site_settings.yml"), []byte(body), 0o644))
		us, err := Extract(dir, strings.NewReader("[]"))
		if err != nil {
			t.Fatal(err)
		}
		return find(us, "site_setting:a")
	}
	a1 := write("g:\n  a:\n    default: 1\n  b:\n    default: 2\n")
	a2 := write("g:\n  a:\n    default: 1\n  b:\n    default: 3\n")
	a3 := write("g:\n  a:\n    default: 9\n  b:\n    default: 3\n")
	if a1.Source.SHA256 == "" || a1.Source.SHA256 != a2.Source.SHA256 || a1.Source.SHA256 == a3.Source.SHA256 {
		t.Fatal("setting hash not scoped to its own node")
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestExtractExcludesOracle(t *testing.T) {
	for _, u := range mustExtract(t, "testdata/ref", "testdata/routes.json") {
		if strings.Contains(u.ID, "disgo") && strings.Contains(u.ID, "oracle") {
			t.Fatalf("oracle unit leaked: %s", u.ID)
		}
	}
}
