package buildinfo

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// Every file that names the pinned reference commit names UpstreamCommit:
// a re-pin that misses one would build the oracle at another commit.
func TestPinnedCommitIsTheSameEverywhere(t *testing.T) {
	sha := regexp.MustCompile(`\b[0-9a-f]{40}\b`)
	for _, f := range []string{
		".github/actions/oracle/action.yml", "oracle/discourse/Dockerfile", "oracle/docker-compose.yml",
		"cook/corpus/NOTICE", "spike/cook/bundle/NOTICE",
	} {
		b, err := os.ReadFile(filepath.Join("..", f))
		if err != nil {
			t.Fatal(err)
		}
		found := sha.FindAllString(string(b), -1)
		if len(found) == 0 {
			t.Errorf("%s names no commit", f)
		}
		for _, s := range found {
			if s != UpstreamCommit {
				t.Errorf("%s pins %s, buildinfo.UpstreamCommit is %s", f, s, UpstreamCommit)
			}
		}
	}
}
