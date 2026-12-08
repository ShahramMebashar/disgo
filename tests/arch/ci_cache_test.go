package arch

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The cached vol_small dump is rebuilt only when its key changes, so the key
// hashes every input of oracle/bin/ci-templates' volume build: the bulk
// importer and the fixture loader (Go module included), the reference image
// and compose file, the snapshot it starts from, Disgo's migrations and the
// pinned reference.
func TestVolumeCacheKeyCoversItsInputs(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "actions", "oracle", "action.yml"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`key: vol-small-\$\{\{ hashFiles\(([^)]*)\) \}\}`).FindSubmatch(b)
	if m == nil {
		t.Fatal("no vol-small cache key in the oracle action")
	}
	for _, in := range []string{
		"oracle/bin/volume", "oracle/bin/ci-templates", "oracle/bin/snapshot", "oracle/docker-compose.yml",
		"oracle/discourse/**", "fixtures/_baseline.yaml", "database/**", "buildinfo/upstream.go",
		"cmd/fixture/**", "go.mod", "go.sum",
	} {
		if !strings.Contains(string(m[1]), "'"+in+"'") {
			t.Errorf("vol-small cache key does not hash %s", in)
		}
	}
}
