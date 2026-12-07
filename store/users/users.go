// Package users reads users with what profile pages need: the guardian
// facts, the avatar and the profile.
//
// Derived from Discourse (GPLv2): app/controllers/application_controller.rb
// (fetch_user_from_params), app/models/user.rb, app/models/user_profile.rb.
package users

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/domain/guardian"
	"app/domain/user"
)

// Profile is a users row with its user_stats, user_options and
// user_profiles columns.
type Profile struct {
	ID               int64
	Username         string
	UploadedAvatarID *int64 `db:"uploaded_avatar_id"`
	Active           bool
	Admin            bool
	Moderator        bool
	Staged           bool
	TrustLevel       int     `db:"trust_level"`
	PostCount        int     `db:"post_count"`
	HideProfile      bool    `db:"hide_profile"`
	BioCooked        *string `db:"bio_cooked"`
}

// Facts are the profile visibility facts (guardian.UserFacts).
func (p *Profile) Facts() guardian.UserFacts {
	return guardian.UserFacts{ID: p.ID, Staff: p.Admin || p.Moderator, Staged: p.Staged,
		TrustLevel: p.TrustLevel, PostCount: p.PostCount, HideProfile: p.HideProfile}
}

// Avatar is what the avatar template reads.
func (p *Profile) Avatar() user.Avatar {
	return user.Avatar{ID: p.ID, Username: p.Username, UploadedAvatarID: p.UploadedAvatarID}
}

// ByUsername is fetch_user_from_params for an anonymous visitor:
// User.find_by(username_lower:, active: true unless includeInactive);
// nil when there is no such user.
func ByUsername(ctx context.Context, username string, includeInactive bool) (*Profile, error) {
	rows, err := db.Select[Profile](ctx, `select u.id, u.username, u.uploaded_avatar_id, u.active, u.admin, u.moderator,
			u.staged, u.trust_level, coalesce(s.post_count, 0) as post_count,
			coalesce(o.hide_profile, false) as hide_profile, p.bio_cooked
		from users u
		left join user_stats s on s.user_id = u.id
		left join user_options o on o.user_id = u.id
		left join user_profiles p on p.user_id = u.id
		where u.username_lower = ? and (? or u.active)`,
		strings.TrimSuffix(strings.ToLower(username), ".json"), includeInactive)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}
