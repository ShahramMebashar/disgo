// Derived from Discourse app/serializers/about_serializer.rb, app/serializers/category_badge_serializer.rb and app/models/about.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

package about

import (
	"context"
	"slices"

	"app/buildinfo"
	compatusers "app/compat/users"
	"app/domain/category"
	"app/domain/guardian"
	"app/domain/i18n"
	"app/domain/rbjson"
	"app/domain/settings"
	"app/domain/user"
	"app/store/categories"
	storesettings "app/store/settings"
	storesite "app/store/site"
	"app/store/stats"
	"app/store/users"
)

// categoryModsLimit is About#category_mods_limit.
const categoryModsLimit = 100

// about is an About for an anonymous visitor.
type about struct {
	ctx    context.Context
	s      *settings.Settings
	snap   *storesettings.Snapshot
	g      *guardian.Guardian
	locale string
	avatar user.Context

	moderators, admins []users.AboutUser
	categoryMods       []categoryMods
	categories         map[int64]category.Category
}

// categoryMods is About::CategoryMods.
type categoryMods struct {
	category   category.Category
	moderators []users.AboutUser
}

// staffFilter is apply_hidden_profile and apply_excluded_groups.
func (a *about) staffFilter() users.StaffFilter {
	return users.StaffFilter{HideProfiles: a.hideProfiles(), HiddenGroups: a.s.GroupListMap("about_page_hidden_groups")}
}

func (a *about) hideProfiles() bool { return !a.g.IsStaff() && a.s.Bool("allow_users_to_hide_profile") }

// loadStaff is About#moderators and About#admins: nobody when profiles are
// hidden from the public.
func (a *about) loadStaff() error {
	if !a.g.PublicCanSeeProfiles() {
		return nil
	}
	var err error
	if a.moderators, err = users.Staff(a.ctx, false, a.staffFilter()); err != nil {
		return err
	}
	a.admins, err = users.Staff(a.ctx, true, a.staffFilter())
	return err
}

// loadCategoryMods is About#category_moderators: the visible moderation
// groups' members for the categories the visitor may see. The moderation
// groups are read first, so a site without any skips the categories.
func (a *about) loadCategoryMods() error {
	if !a.g.PublicCanSeeProfiles() {
		return nil
	}
	groupIDs, withMods, err := users.ModerationGroupIDs(a.ctx)
	if err != nil || len(groupIDs) == 0 {
		return err
	}
	version, err := storesite.DataVersion(a.ctx)
	if err != nil {
		return err
	}
	all, err := categories.All(a.ctx, a.locale, version)
	if err != nil {
		return err
	}
	allowed := a.g.AllowedCategoryIDs(all)
	var ids []int64
	for _, id := range withMods {
		if slices.Contains(allowed, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	a.categories = make(map[int64]category.Category, len(all))
	for _, c := range all {
		a.categories[c.ID] = c
	}
	return a.assembleCategoryMods(ids, groupIDs)
}

// assembleCategoryMods runs the moderators query for the categories and
// pairs each category with its moderators.
func (a *about) assembleCategoryMods(ids, groupIDs []int64) error {
	rows, err := users.CategoryModerators(a.ctx, ids, groupIDs, max(categoryModsLimit/len(ids), 1), a.hideProfiles())
	if err != nil {
		return err
	}
	var userIDs []int64
	for _, r := range rows {
		userIDs = append(userIDs, r.UserIDs...)
	}
	mods, err := users.AboutUsers(a.ctx, userIDs)
	if err != nil {
		return err
	}
	for _, r := range rows {
		cm := categoryMods{category: a.categories[r.CategoryID]}
		for _, id := range r.UserIDs {
			if u, ok := mods[id]; ok { // a user deleted since the query
				cm.moderators = append(cm.moderators, u)
			}
		}
		a.categoryMods = append(a.categoryMods, cm)
	}
	return nil
}

// sideloads is AMS's root side-loading: each object once, in the order
// the serializers include them.
type sideloads struct {
	users, categories []any
	seenUsers         map[int64]bool
	seenCategories    map[int64]bool
}

// JSON is AboutSerializer's root: the side-loaded users (and categories),
// then the about object. stats is About.fetch_cached_stats' JSON.
func (a *about) JSON(stats string) (rbjson.Object, error) {
	side := &sideloads{users: []any{}, seenUsers: map[int64]bool{}, seenCategories: map[int64]bool{}}
	o := rbjson.Object{}
	if a.g.CanSeeAboutStats() {
		o = append(o, rbjson.Member{Key: "stats", Val: rbjson.Raw(stats)})
	}
	creation, err := storesite.CreationDate(a.ctx)
	if err != nil {
		return nil, err
	}
	var created any
	if creation != nil {
		created = rbjson.Time(*creation)
	}
	o = append(o,
		rbjson.Member{Key: "description", Val: a.s.String("site_description")},
		rbjson.Member{Key: "extended_site_description", Val: a.s.String("extended_site_description_cooked")},
		rbjson.Member{Key: "banner_image", Val: a.bannerImage()},
		rbjson.Member{Key: "site_creation_date", Val: created},
		rbjson.Member{Key: "title", Val: a.s.String("title")},
		rbjson.Member{Key: "locale", Val: a.s.String("default_locale")},
		rbjson.Member{Key: "version", Val: buildinfo.UpstreamVersion},
		rbjson.Member{Key: "https", Val: a.s.Bool("force_https")},
		rbjson.Member{Key: "can_see_about_stats", Val: a.g.CanSeeAboutStats()},
	)
	if a.g.CanSeeSiteContactDetails() {
		o = append(o, rbjson.Member{Key: "contact_url", Val: a.s.String("contact_url")},
			rbjson.Member{Key: "contact_email", Val: a.s.String("contact_email")})
	}
	o = append(o, rbjson.Member{Key: "moderator_ids", Val: side.addUsers(a, a.moderators)},
		rbjson.Member{Key: "admin_ids", Val: side.addUsers(a, a.admins)})
	mods := make([]any, len(a.categoryMods))
	for i, cm := range a.categoryMods {
		mods[i] = rbjson.Object{{Key: "category_id", Val: side.addCategory(a, cm.category)},
			{Key: "moderator_ids", Val: side.addUsers(a, cm.moderators)}}
	}
	o = append(o, rbjson.Member{Key: "category_moderators", Val: mods})
	root := rbjson.Object{{Key: "users", Val: side.users}}
	if side.categories != nil {
		root = append(root, rbjson.Member{Key: "categories", Val: side.categories})
	}
	return append(root, rbjson.Member{Key: "about", Val: o}), nil
}

// bannerImage is About#banner_image: the upload's full URL, nil without one.
func (a *about) bannerImage() any {
	url, ok := a.s.UploadURL("about_banner_image")
	if !ok || url == "" {
		return nil
	}
	return a.snap.FullURL(url)
}

// addUsers side-loads users with UserAboutSerializer and returns their ids.
func (side *sideloads) addUsers(a *about, list []users.AboutUser) []int64 {
	ids := make([]int64, len(list))
	for i, u := range list {
		ids[i] = u.ID
		if side.seenUsers[u.ID] {
			continue
		}
		side.seenUsers[u.ID] = true
		var lastSeen any
		if u.LastSeenAt != nil {
			lastSeen = rbjson.Time(*u.LastSeenAt)
		}
		var title any
		if u.Title != nil {
			title = *u.Title
		}
		side.users = append(side.users, append(compatusers.BasicUser(a.avatar, u.ID, u.Username, u.Name, u.UploadedAvatarID),
			rbjson.Member{Key: "title", Val: title}, rbjson.Member{Key: "last_seen_at", Val: lastSeen}))
	}
	return ids
}

// addCategory side-loads a category with CategoryAboutSerializer (its
// parent first, as serializing it includes the parent) and returns its id.
func (side *sideloads) addCategory(a *about, c category.Category) int64 {
	if side.seenCategories[c.ID] {
		return c.ID
	}
	side.seenCategories[c.ID] = true
	o := a.categoryBadge(c)
	var parent any
	if c.ParentCategoryID != 0 {
		parent = c.ParentCategoryID
		if p, ok := a.categories[c.ParentCategoryID]; ok {
			side.addCategory(a, p)
		}
	}
	o.Set("parent_category_id", parent) // the has_one :parent_category id
	side.categories = append(side.categories, o)
	return c.ID
}

// categoryBadge is CategoryBadgeSerializer's attributes (content
// localization is not modelled).
func (a *about) categoryBadge(c category.Category) rbjson.Object {
	name := any(c.Name)
	if c.Uncategorized(a.s.Int("uncategorized_category_id")) {
		name = i18n.T(a.locale, "uncategorized_category_name", nil)
	}
	o := rbjson.Object{{Key: "id", Val: c.ID}, {Key: "name", Val: name}, {Key: "slug", Val: c.Slug},
		{Key: "color", Val: c.Color}, {Key: "text_color", Val: c.TextColor}, {Key: "style_type", Val: category.StyleTypes[c.StyleType]},
		{Key: "icon", Val: strOrNil(c.Icon)}, {Key: "emoji", Val: strOrNil(c.Emoji)}, {Key: "read_restricted", Val: c.ReadRestricted}}
	if c.ParentCategoryID != 0 {
		o = append(o, rbjson.Member{Key: "parent_category_id", Val: c.ParentCategoryID})
	}
	return o
}

func strOrNil(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

// loadStats is About.fetch_cached_stats.
func (a *about) loadStats() (string, error) { return stats.Cached(a.ctx, a.s) }
