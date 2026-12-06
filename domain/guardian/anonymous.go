package guardian

import (
	"slices"

	"app/domain/settings"
)

// anonymousUser is Guardian::AnonymousUser (lib/guardian.rb:40-118).
type anonymousUser struct{ s *settings.Settings }

// Anonymous is the principal of a visitor who is not logged in.
func Anonymous(s *settings.Settings) Principal { return anonymousUser{s} }

func (anonymousUser) Anonymous() bool            { return true }
func (anonymousUser) Admin() bool                { return false }
func (anonymousUser) Staff() bool                { return false }
func (anonymousUser) Moderator() bool            { return false }
func (anonymousUser) Whisperer() bool            { return false }
func (anonymousUser) HasTrustLevel(int) bool     { return false }
func (anonymousUser) SecureCategoryIDs() []int64 { return nil }

// InAnyGroups is AnonymousUser#in_any_groups? (lib/guardian.rb:96-107):
// everyone or anonymous_users, or only anonymous_users once
// granular_anonymous_and_logged_in_groups_permissions is on.
func (a anonymousUser) InAnyGroups(groupIDs []int) bool {
	if !a.s.Bool("granular_anonymous_and_logged_in_groups_permissions") {
		return slices.Contains(groupIDs, GroupEveryone) || slices.Contains(groupIDs, GroupAnonymousUsers)
	}
	return slices.Contains(groupIDs, GroupAnonymousUsers)
}
