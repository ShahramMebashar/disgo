// Package buildinfo identifies the Disgo build. It stands in for
// Discourse.git_version in cache keys (Site.json_for, all_categories_cache).
package buildinfo

import "runtime/debug"

// Commit is set at build time:
//
//	go build -ldflags "-X app/buildinfo.Commit=$(git describe --always --dirty)"
var Commit string

// Revision is Commit, else the VCS revision Go stamped into the binary, else
// "" (go test binaries and builds outside a checkout carry neither).
func Revision() string {
	if Commit != "" {
		return Commit
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	rev, dirty := "", false
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev != "" && dirty {
		rev += "-dirty"
	}
	return rev
}
