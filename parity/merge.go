package parity

import "os"

// Merge folds a fresh extraction into the existing inventory. Human fields
// (status, ticket, disgo, reason, adr, milestone) are preserved. Units whose
// source changed after work started become changed_upstream (keeping the SHA
// that was ported against); units gone from fresh become removed_upstream.
func Merge(existing, fresh []Unit) []Unit {
	old := make(map[string]Unit, len(existing))
	for _, u := range existing {
		old[u.ID] = u
	}
	seen := make(map[string]bool, len(fresh))
	out := make([]Unit, 0, len(fresh))
	for _, f := range fresh {
		if seen[f.ID] {
			continue
		}
		seen[f.ID] = true
		o, ok := old[f.ID]
		if !ok {
			f.Status = Todo
			out = append(out, f)
			continue
		}
		u := o
		u.Kind = f.Kind
		switch {
		case o.Status == RemovedUpstream:
			u.Status = Todo
			u.Source = f.Source
		case o.Source.SHA256 == f.Source.SHA256:
			u.Source.Path = f.Source.Path
		case o.Status == Ported || o.Status == InProgress:
			u.Status = ChangedUpstream
			u.Source.Path = f.Source.Path
		case o.Status == ChangedUpstream:
			u.Source.Path = f.Source.Path
		default:
			u.Source = f.Source
		}
		out = append(out, u)
	}
	for _, o := range existing {
		if !seen[o.ID] {
			o.Status = RemovedUpstream
			out = append(out, o)
		}
	}
	sortUnits(out)
	return out
}

// RunInventory extracts, merges with units already in unitsDir, assigns
// milestones and saves.
func RunInventory(ref, routesPath, unitsDir, milestonesPath string) error {
	f, err := os.Open(routesPath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	fresh, err := Extract(ref, f)
	if err != nil {
		return err
	}
	loaded, err := LoadUnits(unitsDir)
	if err != nil {
		return err
	}
	existing := loaded[:0]
	for _, u := range loaded {
		if !IsOracleUnit(u.ID) {
			existing = append(existing, u)
		}
	}
	ms, err := LoadMilestones(milestonesPath)
	if err != nil {
		return err
	}
	return SaveUnits(unitsDir, Assign(Merge(existing, fresh), ms))
}
