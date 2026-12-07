// Derived from Discourse app/controllers/topics_controller.rb (show's detailed_404 rescue), app/controllers/application_controller.rb (rescue_discourse_actions) and app/views/exceptions/not_found.html.erb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

package exceptions

import (
	"app/domain/i18n"
	"app/domain/rbjson"
)

// Group is the group a visitor could join to see the resource: the page's
// membership button and BasicGroupSerializer's JSON in extras.group.
type Group struct {
	Name                                     string
	AllowMembershipRequests, PublicAdmission bool
	JSON                                     rbjson.Object
}

// DeletedTopic is detailed_404's NotFound for a deleted topic: 410 Gone
// with the deleted_topic message.
func DeletedTopic(o Options, locale string) Options {
	o.Status, o.CustomMessage = 410, i18n.T(locale, "deleted_topic", nil)
	return o
}

// NotInGroup is detailed_404's InvalidAccess "not in group": 403 with the
// not_in_group message (title_topic or title_category) and the group.
func NotInGroup(o Options, locale, key string, g *Group) Options {
	o.Status, o.Group = 403, g
	o.CustomMessage = i18n.T(locale, "not_in_group."+key, map[string]any{"group": g.Name})
	return o
}
