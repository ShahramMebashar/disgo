// Package parity inventories every Discourse unit to port and tracks its status.
package parity

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

// Kind classifies an upstream Discourse feature unit.
type Kind string

// Kind values.
const (
	Route        Kind = "route"
	Action       Kind = "action"
	Serializer   Kind = "serializer"
	Model        Kind = "model"
	Job          Kind = "job"
	ScheduledJob Kind = "scheduled_job"
	SiteSetting  Kind = "site_setting"
	Migration    Kind = "migration"
	Spec         Kind = "spec"
	Plugin       Kind = "plugin"
)

// Kinds lists every kind in a fixed order.
var Kinds = []Kind{Route, Action, Serializer, Model, Job, ScheduledJob, SiteSetting, Migration, Spec, Plugin}

// Status is a unit's claimed port state.
type Status string

// Status values.
const (
	Todo            Status = "todo"
	InProgress      Status = "in_progress"
	Ported          Status = "ported"
	Deferred        Status = "deferred"
	WontPort        Status = "wontport"
	ChangedUpstream Status = "changed_upstream"
	RemovedUpstream Status = "removed_upstream"
)

// Source locates a unit in the upstream reference tree.
type Source struct {
	Path   string `yaml:"path"`
	SHA256 string `yaml:"sha256"`
}

// Unit is one tracked upstream feature.
type Unit struct {
	ID        string `yaml:"id"`
	Kind      Kind   `yaml:"kind"`
	Source    Source `yaml:"source,omitempty"`
	Milestone string `yaml:"milestone,omitempty"`
	Status    Status `yaml:"status"`
	Ticket    string `yaml:"ticket,omitempty"`
	Disgo     string `yaml:"disgo,omitempty"`
	Reason    string `yaml:"reason,omitempty"`
	ADR       string `yaml:"adr,omitempty"`
}

func kindFile(dir string, k Kind) string { return filepath.Join(dir, string(k)+".yaml") }

// LoadUnits reads every <kind>.yaml in dir; a missing dir yields no units.
func LoadUnits(dir string) ([]Unit, error) {
	var all []Unit
	for _, k := range Kinds {
		b, err := os.ReadFile(kindFile(dir, k))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var us []Unit
		if err := yaml.Unmarshal(b, &us); err != nil {
			return nil, fmt.Errorf("%s: %w", kindFile(dir, k), err)
		}
		all = append(all, us...)
	}
	sortUnits(all)
	return all, nil
}

func sortUnits(us []Unit) {
	sort.SliceStable(us, func(i, j int) bool { return us[i].ID < us[j].ID })
}

// SaveUnits writes one deterministic file per kind, sorted by ID. Files of
// kinds without units are removed.
func SaveUnits(dir string, us []Unit) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	by := map[Kind][]Unit{}
	for _, u := range us {
		by[u.Kind] = append(by[u.Kind], u)
	}
	for k := range by {
		known := false
		for _, kk := range Kinds {
			known = known || kk == k
		}
		if !known {
			return fmt.Errorf("unknown kind %q", k)
		}
	}
	for _, k := range Kinds {
		list := by[k]
		if len(list) == 0 {
			if err := os.Remove(kindFile(dir, k)); err != nil && !os.IsNotExist(err) {
				return err
			}
			continue
		}
		sortUnits(list)
		var buf bytes.Buffer
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(2)
		if err := enc.Encode(list); err != nil {
			return err
		}
		if err := os.WriteFile(kindFile(dir, k), buf.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return nil
}
