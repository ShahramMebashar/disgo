package users

import (
	"encoding/json"
	"fmt"

	"app/domain/category"
	"app/domain/guardian"
	"app/store/categories"
)

// rowFacts are the visibility columns of an activity row's topic and post,
// selected next to the row so the guardian rechecks every row the SQL
// filters let through.
type rowFacts struct {
	TopicID        int64  `json:"t"`
	TopicUserID    *int64 `json:"tu"`
	CategoryID     *int64 `json:"c"`
	ReadRestricted *bool  `json:"r"`
	Visible        bool   `json:"v"`
	TopicDeleted   bool   `json:"td"`
	PrivateMessage bool   `json:"pm"`
	SharedDraft    bool   `json:"sd"`
	PostID         *int64 `json:"p"`
	PostType       *int   `json:"pt"`
	PostDeleted    bool   `json:"pd"`
	Hidden         bool   `json:"h"`
}

// factsSQL is the json object of rowFacts for topic alias t and post p (""
// for a row without a post). It reads the category in a subquery, so adding
// it to a query changes neither its joins nor its order.
func factsSQL(t, p string) string {
	post := "'p', null, 'pt', null, 'pd', false, 'h', false"
	if p != "" {
		post = fmt.Sprintf("'p', %[1]s.id, 'pt', %[1]s.post_type, 'pd', %[1]s.deleted_at is not null, 'h', coalesce(%[1]s.hidden, false)", p)
	}
	return fmt.Sprintf(`json_build_object('t', %[1]s.id, 'tu', %[1]s.user_id, 'c', %[1]s.category_id, 'r', (select fc.read_restricted from categories fc where fc.id = %[1]s.category_id),
		'v', %[1]s.visible, 'td', %[1]s.deleted_at is not null, 'pm', %[1]s.archetype = 'private_message',
		'sd', exists (select 1 from shared_drafts sd where sd.topic_id = %[1]s.id), %[2]s)`, t, post)
}

func (f rowFacts) topic() guardian.TopicFacts {
	t := guardian.TopicFacts{ID: f.TopicID, Visible: f.Visible, Deleted: f.TopicDeleted,
		PrivateMessage: f.PrivateMessage, SharedDraft: f.SharedDraft}
	if f.TopicUserID != nil {
		t.UserID = *f.TopicUserID
	}
	if f.CategoryID != nil && f.ReadRestricted != nil {
		t.Category = &category.Category{ID: *f.CategoryID, ReadRestricted: *f.ReadRestricted}
	}
	return t
}

// discoverable is the guardian's verdict on the row: a topic the visitor
// may find in lists and, when the row has a post, a post of it they may
// see (hidden posts count, as in a topic's stream).
func (f rowFacts) discoverable(g *guardian.Guardian) bool {
	t := f.topic()
	if !g.CanDiscoverTopic(t) {
		return false
	}
	if f.PostID == nil {
		return true
	}
	return g.CanSeeStreamPost(f.post(&t))
}

// readable is discoverable with the hidden clause: the row shows the
// post's content (an excerpt).
func (f rowFacts) readable(g *guardian.Guardian) bool {
	t := f.topic()
	if !g.CanDiscoverTopic(t) {
		return false
	}
	return f.PostID == nil || g.CanSeePost(f.post(&t))
}

func (f rowFacts) post(t *guardian.TopicFacts) guardian.PostFacts {
	p := guardian.PostFacts{ID: *f.PostID, Topic: t, Deleted: f.PostDeleted, Hidden: f.Hidden}
	if f.PostType != nil {
		p.PostType = *f.PostType
	}
	return p
}

func decodeFacts(s string) (rowFacts, error) {
	var f rowFacts
	err := json.Unmarshal([]byte(s), &f)
	return f, err
}

// visibleCount counts the rows of a json array of rowFacts the guardian
// lets through.
func visibleCount(g *guardian.Guardian, list string) (int, error) {
	var fs []rowFacts
	if err := json.Unmarshal([]byte(list), &fs); err != nil {
		return 0, err
	}
	n := 0
	for _, f := range fs {
		if f.discoverable(g) {
			n++
		}
	}
	return n, nil
}

// listableSecured is Topic.listable_topics.visible.secured(guardian) over
// topic alias t.
func listableSecured(g *guardian.Guardian, t string) (string, []any) {
	secured, args := categories.Secured(g)
	return t + `.deleted_at is null and ` + t + `.archetype <> 'private_message' and ` + t + `.visible = true
		and (` + t + `.category_id is null or ` + t + `.category_id in (select categories.id from categories where ` + secured + `))`, args
}
