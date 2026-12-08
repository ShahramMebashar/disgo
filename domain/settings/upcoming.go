package settings

import (
	"slices"
	"sort"

	"app/domain/rbconv"
)

// statuses is UpcomingChanges.statuses.
var statuses = map[string]int{
	"conceptual": -100, "experimental": 0, "alpha": 100, "beta": 200,
	"stable": 300, "permanent": 500, "never": 9999,
}

// Group::AUTO_GROUPS ids used by upcoming-change audiences.
const (
	groupEveryone       = 0
	groupAnonymousUsers = 4
	groupLoggedInUsers  = 5
)

// upcomingEnabled is UpcomingChanges.enabled? (lib/upcoming_changes.rb:240-292).
// Bundled plugins are always configurable, so that guard is omitted.
func (s *Settings) upcomingEnabled(d *Def) bool {
	if !s.owningPluginEnabled(d) || !s.dependenciesMet(d) {
		return false
	}
	status := d.Upcoming.Status
	// Any stored row counts as an admin opt-in or opt-out, even one equal to
	// the default (refresh! never rejects upcoming changes from modified).
	if raw, ok := s.values.Get(d.Name); ok && status != "permanent" {
		return castDB(d, raw) == true
	}
	promote := s.String("promote_upcoming_changes_on_status")
	if statuses[status] >= statuses[promote] || status == "permanent" {
		return true
	}
	return literalValue(d.Default, d.DefaultKind) == true
}

// owningPluginEnabled is UpcomingChanges.owning_plugin_enabled?.
func (s *Settings) owningPluginEnabled(d *Def) bool {
	if !d.Upcoming.RequiresPluginEnabled || d.Plugin == "" {
		return true
	}
	enabled := pluginEnabledSettings[d.Plugin]
	if enabled == "" || enabled == d.Name {
		return true
	}
	return s.Value(enabled) != false
}

// dependenciesMet is UpcomingChanges.change_dependencies_met?.
func (s *Settings) dependenciesMet(d *Def) bool {
	for _, dep := range d.DependsOn {
		v := s.Value(dep)
		if allowed, ok := d.DependsValues[dep]; ok {
			if !slices.Contains(allowed, rubyString(v)) {
				return false
			}
		} else if v != true {
			return false
		}
	}
	return true
}

// enabledForAnonymous is UpcomingChanges.enabled_for_user?(name, nil);
// groups is SiteSettingGroup.setting_group_ids (site_setting_groups rows).
func (s *Settings) enabledForAnonymous(d *Def, groups map[string][]int) bool {
	enabled := s.upcomingEnabled(d)
	if ids, restricted := s.audience(d, groups); restricted {
		return enabled && slices.Contains(ids, groupAnonymousUsers)
	}
	return enabled
}

// audience is UpcomingChanges.group_ids_for and whether has_groups? holds.
func (s *Settings) audience(d *Def, groups map[string][]int) ([]int, bool) {
	u := d.Upcoming
	if u.GroupSetting != "" {
		if gd, ok := s.byName[u.GroupSetting]; ok && gd.Type == TypeGroupList {
			return s.GroupListMap(u.GroupSetting), true
		}
		return nil, true
	}
	var ids []int
	switch {
	case len(u.AllowEnabledFor) == 1 && u.AllowEnabledFor[0] == "logged_in_users":
		ids = []int{groupLoggedInUsers}
	case u.Status == "permanent":
	default:
		ids = groups[d.Name]
	}
	return ids, len(ids) > 0
}

// GroupListMap is the `<group_list>_map` getter: ids, with everyone (0)
// read as logged_in_users (5) while
// granular_anonymous_and_logged_in_groups_permissions is enabled.
func (s *Settings) GroupListMap(name string) []int {
	var ids []int
	for _, p := range rbconv.Split(s.String(name)) {
		ids = append(ids, int(rbconv.ToI(p)))
	}
	if !slices.Contains(ids, groupEveryone) || !s.Bool("granular_anonymous_and_logged_in_groups_permissions") {
		return ids
	}
	var out []int
	for _, id := range ids {
		if id == groupEveryone {
			id = groupLoggedInUsers
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// UpcomingChangesJSON is the upcomingChanges preload for an anonymous visitor
// (lib/application_layout_preloader.rb:141-148): every upcoming change, by
// name, and whether it is enabled. groups is site_setting_groups by setting name.
func UpcomingChangesJSON(defs []Def, v Values, groups map[string][]int) ([]byte, error) {
	s := New(defs, v, nil)
	var names []string
	for name, d := range s.byName {
		if d.Upcoming != nil {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	obj := make(object, 0, len(names))
	for _, n := range names {
		obj = append(obj, member{Key: n, Val: s.enabledForAnonymous(s.byName[n], groups)})
	}
	return encode(obj, true)
}
