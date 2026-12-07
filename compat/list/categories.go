// Derived from Discourse app/controllers/categories_controller.rb (fetch_topic_list), app/serializers/category_and_topic_lists_serializer.rb, app/serializers/listable_topic_serializer.rb and app/serializers/basic_user_serializer.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package list

import (
	"errors"
	"net/url"

	"go.laravel.com/web"

	"app/compat/exceptions"
	"app/domain/guardian"
	"app/domain/rbjson"
	"app/domain/settings"
	"app/domain/topicquery"
	"app/domain/user"
	"app/store/categories"
	"app/store/topics"
)

// Serializer serializes topics and users as the list serializers do, for
// the categories pages.
type Serializer struct{ x *listContext }

// NewSerializer is the list serializers' context for a JSON request.
func NewSerializer(r *web.Request, s *settings.Settings) *Serializer {
	h := &handler{r: r, s: s}
	return &Serializer{x: h.jsonContext()}
}

// Listable is ListableTopicSerializer for an anonymous visitor.
func (z *Serializer) Listable(t *topics.ListTopic) rbjson.Object { return listableJSON(z.x, t) }

// BasicUser is BasicUserSerializer (a topic's last_poster).
func (z *Serializer) BasicUser(u topics.Poster) rbjson.Object {
	o := rbjson.Object{{Key: "id", Val: u.ID}, {Key: "username", Val: u.Username}}
	if z.x.s.Bool("enable_names") {
		o = append(o, rbjson.Member{Key: "name", Val: nullable(u.Name)})
	}
	return append(o, rbjson.Member{Key: "avatar_template", Val: user.AvatarTemplate(z.x.avatar,
		user.Avatar{ID: u.ID, Username: u.Username, UploadedAvatarID: u.UploadedAvatarID})})
}

// TopicList is a topic list a categories page shows beside its categories.
type TopicList struct {
	l *topicList
	x *listContext
}

// CategoryTopics is CategoriesController#fetch_topic_list's list for an
// anonymous visitor: latest or top (top_page_default_timeframe) with
// per_page topics, no category definitions, and the request's list
// options over them; order "created" for the created-date page style.
// moreURL is the list's more_topics_url. A non-nil response answers an
// error the action rescues (invalid parameters, a search rate limit).
func CategoryTopics(r *web.Request, s *settings.Settings, cats *categories.Lists, route, filter string, perPage int, order, moreURL string) (*TopicList, *web.Response) {
	h := &handler{r: r, a: action{name: filter, filter: filter, controllerRoute: route}, s: s,
		g: guardian.New(guardian.Anonymous(s), s), json: true, cats: cats}
	l, err := h.categoryTopics(perPage, order)
	if res, ok := h.listError(err); ok {
		return nil, res
	}
	var invalid *topicquery.InvalidParameters
	if errors.As(err, &invalid) {
		return nil, h.fail(exceptions.Options{InvalidParameters: invalid.Message})
	}
	if err != nil {
		return nil, web.Fail(err)
	}
	l.moreTopicsURL = moreURL
	return &TopicList{l: l, x: h.jsonContext()}, nil
}

func (h *handler) categoryTopics(perPage int, order string) (*topicList, error) {
	var err error
	if h.opts, err = topicquery.ParseOptions(h.r.URL.Query(), int(h.s.Int("max_topic_query_page_param"))); err != nil {
		return nil, err
	}
	if h.opts.PerPage == 0 {
		h.opts.PerPage = perPage
	}
	if order != "" {
		h.opts.Order = order
	}
	var q topics.ListQuery
	var opts urlOptions
	period := ""
	if h.a.filter == "top" {
		period = h.s.String("top_page_default_timeframe")
		q, opts, err = h.topQuery(period)
	} else {
		q, opts, err = h.latestQuery()
	}
	if err != nil {
		return nil, err
	}
	q.NoDefinitions = true
	// for_period is set by ListController's top actions, not by list_top_for.
	return h.load(q, opts, h.a.filter, "")
}

// MoreURL is url_for(<filter>_path(sort: order)).
func MoreURL(filter, order string) string {
	if order == "" {
		return "/" + filter
	}
	return "/" + filter + "?sort=" + url.QueryEscape(order)
}

// Empty is @topic_list.topics.blank?.
func (t *TopicList) Empty() bool { return len(t.l.topics) == 0 }

// JSON is TopicListSerializer.
func (t *TopicList) JSON() ([]byte, error) { return t.l.JSON(t.x) }

// Embedded is CategoryAndTopicListsSerializer's topic_list (without the
// roots TopicListSerializer embeds), users (PosterSerializer) and
// primary_groups.
func (t *TopicList) Embedded() (topicList rbjson.Object, users, primaryGroups []rbjson.Object) {
	r := t.l.render(t.x)
	return r.topicList, orEmpty(r.users), orEmpty(r.primary)
}
