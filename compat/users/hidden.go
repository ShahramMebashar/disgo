// Derived from Discourse app/serializers/hidden_profile_serializer.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package users

import (
	"app/domain/rbjson"
	"app/store/topics"
	"app/store/users"
)

// hiddenJSON is HiddenProfileSerializer: who the user is, nothing of the
// profile.
func (h *handler) hiddenJSON(p *users.Profile, card bool) rbjson.Object {
	o := append(h.basicProfile(p), rbjson.Member{Key: "profile_hidden", Val: true},
		rbjson.Member{Key: "title", Val: nullable(p.Title)})
	if card {
		o = h.withTopicPostCount(o, p)
	}
	var primary any
	if p.PrimaryGroupID != nil {
		groups, err := topics.Groups(h.r.Context(), []int64{*p.PrimaryGroupID})
		if g, ok := groups[*p.PrimaryGroupID]; err == nil && ok {
			primary = g.Name
		}
	}
	return append(o, rbjson.Member{Key: "primary_group_name", Val: primary},
		rbjson.Member{Key: "can_send_private_message_to_user", Val: false})
}
