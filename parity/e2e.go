package parity

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// E2EProjects are the Playwright projects (e2e/playwright.config.ts) the
// gate needs results from: the reference and Disgo.
var E2EProjects = []string{"ref", "disgo"}

// stampedReport is what `parity stamp` writes around a JSON report.
type stampedReport struct {
	Commit string          `json:"commit"`
	Report json.RawMessage `json:"report"`
}

type pwSuite struct {
	Suites []pwSuite `json:"suites"`
	Specs  []struct {
		Title string `json:"title"`
		Tests []struct {
			ProjectName string `json:"projectName"`
			Status      string `json:"status"`
		} `json:"tests"`
	} `json:"specs"`
}

// E2EFresh checks the stamped Playwright JSON report in file (oracle/bin/e2e)
// for a gate at HEAD of root: the stamp is fresh (StampStale) and every test
// of every project in E2EProjects ran and passed (status "expected"; a
// flaky, failed or skipped test refuses). It returns the passes per project.
func E2EFresh(root, file string) (string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	var s stampedReport
	if err := json.Unmarshal(b, &s); err != nil {
		return "", fmt.Errorf("%s: %w", file, err)
	}
	ps, err := StampStale(root, "e2e", s.Commit)
	if err != nil {
		return "", err
	}
	var rep struct {
		Suites []pwSuite `json:"suites"`
	}
	if err := json.Unmarshal(s.Report, &rep); err != nil {
		return "", fmt.Errorf("%s: report: %w", file, err)
	}
	passed := map[string]int{}
	walkSuites(rep.Suites, func(spec, project, status string) {
		if status == "expected" {
			passed[project]++
			return
		}
		ps = append(ps, fmt.Sprintf("e2e %s [%s] is %s", spec, project, status))
	})
	var summary []string
	for _, p := range E2EProjects {
		if passed[p] == 0 {
			ps = append(ps, "e2e project "+p+" has no passing test")
		}
		summary = append(summary, fmt.Sprintf("%s %d", p, passed[p]))
	}
	if len(ps) > 0 {
		sort.Strings(ps)
		return "", fmt.Errorf("e2e evidence %s:\n  %s", file, strings.Join(ps, "\n  "))
	}
	return "e2e passed: " + strings.Join(summary, ", "), nil
}

func walkSuites(ss []pwSuite, fn func(spec, project, status string)) {
	for _, s := range ss {
		for _, sp := range s.Specs {
			for _, t := range sp.Tests {
				fn(sp.Title, t.ProjectName, t.Status)
			}
		}
		walkSuites(s.Suites, fn)
	}
}
