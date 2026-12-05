package arch

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// Specs must import `test` from ../fixtures, which resets the databases from the
// spec's declared fixture; importing it from @playwright/test skips that reset.
var directPlaywrightTest = regexp.MustCompile(`(?m)^\s*import\s*\{[^}]*\btest\b[^}]*\}\s*from\s*['"]@playwright/test['"]`)

// fixture-required.spec.ts checks that a spec without a fixture fails, so it
// must use the raw runner.
var rawTestAllowed = map[string]bool{"fixture-required.spec.ts": true}

func TestE2ESpecsImportTestFromFixtures(t *testing.T) {
	specs, err := filepath.Glob(filepath.Join(repoRoot(t), "e2e", "specs", "*.spec.ts"))
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) == 0 {
		t.Fatal("no e2e specs found")
	}
	for _, p := range specs {
		if rawTestAllowed[filepath.Base(p)] {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if directPlaywrightTest.Match(b) {
			t.Errorf("%s imports test from @playwright/test; import it from ../fixtures", p)
		}
	}
}

func TestDirectPlaywrightTestPattern(t *testing.T) {
	for s, want := range map[string]bool{
		"import { test, expect } from '@playwright/test';": true,
		"import {expect, test} from \"@playwright/test\"":  true,
		"import { test, expect } from '../fixtures';":      false,
		"import { expect } from '@playwright/test';":       false,
		"import type { Page } from '@playwright/test';":    false,
	} {
		if got := directPlaywrightTest.MatchString(s); got != want {
			t.Errorf("%q: got %v want %v", s, got, want)
		}
	}
}
