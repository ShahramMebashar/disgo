package parity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const dbTimeReport = "| Unit | Disgo p95 | Server time | DB time | DB share | Queries | Responses |\n|---|---|---|---|---|---|---|\n" +
	"| `a` | 1ms | 525µs | 254µs | 48% | 1.0 | 10 |\n| `b` | 1ms | 411µs | 235µs | 57% | 1.0 | 10 |\n"

// A profile's DB share must be the one the committed DB-time report
// measured, within rounding, and every profiled endpoint must be in it.
func TestProfileProblems(t *testing.T) {
	dir := t.TempDir()
	eps, rep := filepath.Join(dir, "endpoints.yaml"), filepath.Join(dir, "bench-dbtime-M1.md")
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(rep, dbTimeReport)
	write(eps, `- {unit: a, profile: "db 48%: cached"}
- {unit: b, profile: "db 56%: cached"}
- {unit: c}
`)
	if ps := ProfileProblems(eps, rep); len(ps) != 0 {
		t.Fatalf("matching profiles: %v", ps)
	}
	write(eps, `- {unit: a, profile: "db 57%: copied from b"}
- {unit: d, profile: "db 10%: never measured"}
`)
	ps := ProfileProblems(eps, rep)
	if len(ps) != 2 || !strings.Contains(ps[0].Msg, "measured 48%") || !strings.Contains(ps[1].Msg, "no measurement") {
		t.Fatalf("problems %v", ps)
	}
}
