package bench

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// ProcessRSS returns the resident set size of pid in bytes.
func ProcessRSS(pid int) (uint64, error) {
	out, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return 0, fmt.Errorf("ps %d: %w", pid, err)
	}
	kb, err := strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("ps %d: %w", pid, err)
	}
	return kb * 1024, nil
}

// ContainerRSS returns the memory usage of a container in bytes (docker stats).
func ContainerRSS(name string) (uint64, error) {
	out, err := exec.Command("docker", "stats", "--no-stream", "--format", "{{.MemUsage}}", name).Output()
	if err != nil {
		return 0, fmt.Errorf("docker stats %s: %w", name, err)
	}
	return parseMemUsage(strings.TrimSpace(string(out)))
}

var units = []struct {
	suffix string
	mult   float64
}{{"GiB", 1 << 30}, {"MiB", 1 << 20}, {"KiB", 1 << 10}, {"kB", 1000}, {"MB", 1e6}, {"GB", 1e9}, {"B", 1}}

// parseMemUsage parses the used half of "12.5MiB / 1GiB".
func parseMemUsage(s string) (uint64, error) {
	used, _, _ := strings.Cut(s, "/")
	used = strings.TrimSpace(used)
	for _, u := range units {
		if num, ok := strings.CutSuffix(used, u.suffix); ok {
			v, err := strconv.ParseFloat(strings.TrimSpace(num), 64)
			if err != nil {
				break
			}
			return uint64(v * u.mult), nil
		}
	}
	return 0, fmt.Errorf("cannot parse memory usage %q", s)
}
