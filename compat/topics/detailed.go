// Derived from Discourse app/controllers/topics_controller.rb (show's InvalidAccess rescue, deleted_for_permalink?) and app/models/topic.rb (access_topic_via_group) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

package topics

import (
	"go.laravel.com/web"

	"app/compat/exceptions"
	compatusers "app/compat/users"
	storeusers "app/store/users"
)

// invalidAccess is show's rescue of TopicView's InvalidAccess: without
// detailed_404 the topic is not found (permalinks are not checked, an M1
// follow-up). With it, a deleted topic the visitor could otherwise see is
// 410 Gone, a topic a group admits members to names the group, and any
// other is 403.
func (h *handler) invalidAccess(v *topicView) *web.Response {
	if !h.s.Bool("detailed_404") {
		return h.notFound()
	}
	group, err := h.accessGroup(v)
	if err != nil {
		return web.Fail(err)
	}
	locale := h.s.String("default_locale")
	if h.deletedForPermalink(v, group != nil) {
		return h.fail(failure{extras: true, detail: func(o exceptions.Options) exceptions.Options {
			return exceptions.DeletedTopic(o, locale)
		}})
	}
	if group != nil {
		return h.fail(failure{extras: true, detail: func(o exceptions.Options) exceptions.Options {
			return exceptions.NotInGroup(o, locale, "title_topic", group)
		}})
	}
	return h.fail(failure{forbidden: true, extras: true})
}

// deletedForPermalink is deleted_for_permalink?: the topic is visible but
// for its deletion, or it is deleted and a group would admit the visitor.
func (h *handler) deletedForPermalink(v *topicView, viaGroup bool) bool {
	return h.g.CanSeeTopicIgnoringDeleted(v.facts) || (!h.g.CanSeeTopic(v.facts) && viaGroup && v.facts.Deleted)
}

// accessGroup is Topic#access_topic_via_group as BasicGroupSerializer
// serializes it; nil for a topic without a category or such a group.
func (h *handler) accessGroup(v *topicView) (*exceptions.Group, error) {
	if v.topic.CategoryID == nil {
		return nil, nil
	}
	g, err := storeusers.AccessGroup(h.r.Context(), *v.topic.CategoryID)
	if err != nil || g == nil {
		return nil, err
	}
	return &exceptions.Group{Name: g.Name, AllowMembershipRequests: g.AllowMembershipRequests,
		PublicAdmission: g.PublicAdmission, JSON: compatusers.BasicGroup(h.s, h.g, g)}, nil
}
