package assets

import (
	"slices"
	"testing"
)

// The reference home page (oracle, basic fixture) preloads exactly these
// modules for the "discourse" entrypoint, in this order
// (module_preloads_for "discourse", EmberAssets.script_chunks).
var referenceDiscoursePreloads = []string{
	"js/discourse-b1w9vrqr.digested", "js/chunk-kfw24a1s.digested", "js/chunk-bvw0pxne.digested",
	"js/chunk-d9oq8lwy.digested", "js/chunk-kq0u1cap.digested", "js/chunk-nqq9v65e.digested",
	"js/chunk-gbfcjdoa.digested", "js/chunk-mrdqk0re.digested", "js/chunk-l4a8y5ko.digested",
	"js/chunk-abe491nr.digested", "js/chunk-jb0sxrk5.digested", "js/chunk-0nk97b1p.digested",
	"js/chunk-ijoyl76d.digested", "js/chunk-etnbx1o5.digested", "js/chunk-d9q8eoxe.digested",
	"js/chunk-eky906mv.digested", "js/chunk-jumm3ehq.digested", "js/chunk-gc64aevx.digested",
	"js/chunk-juqoksaw.digested", "js/chunk-gu5bx66n.digested", "js/chunk-gviz8klq.digested",
	"js/chunk-d5m7k797.digested", "js/chunk-blhg1o24.digested",
}

// parity:spec:spec/lib/ember_assets_spec.rb
func TestEmberScriptChunksMatchManifest(t *testing.T) {
	e, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if got := e.ScriptChunks("discourse"); !slices.Equal(got, referenceDiscoursePreloads) {
		t.Fatalf("ScriptChunks(discourse) = %v", got)
	}
	if got := e.ScriptChunks("admin/compat-modules"); len(got) == 0 || got[0] != "js/admin-eojijsrt.digested" {
		t.Fatalf("dynamic entrypoint chunks = %v", got)
	}
	if e.ScriptChunks("nope") != nil {
		t.Fatal("unknown entrypoint has chunks")
	}
	if got := e.ImportMap()["js/discourse-16vfrns5.digested"]; got != "js/discourse-b1w9vrqr.digested" {
		t.Fatalf("import map discourse = %q", got)
	}
	if got := AssetPath("js/discourse-b1w9vrqr.digested"); got != "/assets/js/discourse-b1w9vrqr.digested.js" {
		t.Fatalf("AssetPath = %q", got)
	}
}

func TestEmberAssetsReadsManifestFromDisk(t *testing.T) {
	e, err := EmberAssets("../../resources/frontend/ember/manifest/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(e.ScriptChunks("discourse")) != len(referenceDiscoursePreloads) {
		t.Fatal("disk manifest differs from the embedded one")
	}
	if _, err := EmberAssets("missing.json"); err == nil {
		t.Fatal("missing manifest loaded")
	}
}
