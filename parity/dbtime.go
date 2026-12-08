package parity

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
)

var (
	profileShareRe = regexp.MustCompile(`^db (\d{1,3})%:`)
	// dbTimeRowRe is a row of the DB-time table of a cmd/bench -db-time
	// report: unit, p95, server time, DB time, DB share, ...
	dbTimeRowRe = regexp.MustCompile("(?m)^\\| `([^`]+)` \\| [^|]+ \\| [^|]+ \\| [^|]+ \\| (\\d{1,3})% \\|")
)

// ProfileProblems checks every profile: line of the endpoints file against
// the committed DB-time report (cmd/bench -db-time): the endpoint must be in
// it and the profile's DB share must be the measured one, within rounding.
func ProfileProblems(endpointsFile, reportFile string) []Problem {
	profiles, err := LoadBenchProfiles(endpointsFile)
	if err != nil {
		return []Problem{{"", err.Error()}}
	}
	measured := map[string]int{}
	if b, err := os.ReadFile(reportFile); err == nil {
		for _, m := range dbTimeRowRe.FindAllStringSubmatch(string(b), -1) {
			measured[m[1]], _ = strconv.Atoi(m[2])
		}
	}
	var ps []Problem
	for _, unit := range sortedProfileUnits(profiles) {
		m := profileShareRe.FindStringSubmatch(profiles[unit])
		if m == nil {
			continue
		}
		want, _ := strconv.Atoi(m[1])
		got, ok := measured[unit]
		switch {
		case !ok:
			ps = append(ps, Problem{unit, fmt.Sprintf("profile has no measurement in %s (run make bench-dbtime and commit its report)", filepath.ToSlash(reportFile))})
		case want-got > 1 || got-want > 1:
			ps = append(ps, Problem{unit, fmt.Sprintf("profile says db %d%%, %s measured %d%%", want, filepath.ToSlash(reportFile), got)})
		}
	}
	return ps
}

func sortedProfileUnits(m map[string]string) []string {
	units := make([]string, 0, len(m))
	for u, p := range m {
		if p != "" {
			units = append(units, u)
		}
	}
	sort.Strings(units)
	return units
}
