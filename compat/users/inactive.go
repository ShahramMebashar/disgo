// Derived from Discourse app/serializers/inactive_user_serializer.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package users

import (
	"app/domain/rbjson"
	"app/store/users"
)

// inactiveJSON is InactiveUserSerializer: who the user is and that the
// account is not active.
func (h *handler) inactiveJSON(p *users.Profile, card bool) rbjson.Object {
	o := append(h.basicProfile(p), rbjson.Member{Key: "inactive", Val: true})
	if card {
		o = h.withTopicPostCount(o, p)
	}
	return o
}
