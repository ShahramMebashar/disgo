package topics

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

// IncomingLink is what IncomingLink.create records for an anonymous visit.
type IncomingLink struct {
	TopicID    int64
	PostNumber int
	// UserID is the ?u= user's id, nil for none.
	UserID *int64
	IP     string
	// Referer is the parsed referer: scheme, host, port and path; Host ""
	// stores no incoming_referer.
	Scheme, Host, Path string
	Port               int
}

// UserIDByUsername is User.find_by(username_lower:)'s id; nil for none.
func UserIDByUsername(ctx context.Context, username string) (*int64, error) {
	ids, err := db.Select[int64](ctx, `select id from users where username_lower = ? limit 1`, strings.ToLower(username))
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return &ids[0], nil
}

// AddIncomingLink is IncomingLink.add's create for an anonymous visitor: the
// incoming domain and referer rows (IncomingDomain.add!, IncomingReferer.add!,
// written while the referer is assigned, so even when the link fails
// validation), then the link with the counter updates when the referer is
// valid (3 to 100 characters, a domain of 1 to 100). No post, no link.
func AddIncomingLink(ctx context.Context, l IncomingLink, refererURL func(name string, https bool, port int, path string) string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		postIDs, err := db.Select[int64](ctx, `SELECT "posts"."id" FROM "posts" WHERE "posts"."deleted_at" IS NULL
			AND "posts"."topic_id" = ? AND "posts"."post_number" = ? LIMIT 1`, l.TopicID, l.PostNumber)
		if err != nil || len(postIDs) == 0 {
			return err
		}
		var refererID *int64
		if l.Host != "" {
			https := l.Scheme == "https"
			domainID, err := incomingDomain(ctx, l.Host, https, l.Port)
			if err != nil {
				return err
			}
			id, err := incomingReferer(ctx, domainID, l.Path)
			if err != nil {
				return err
			}
			refererID = &id
			full := refererURL(l.Host, https, l.Port, l.Path)
			if len(full) < 3 || len(full) > 100 || len(l.Host) > 100 {
				return nil // referer_valid
			}
		}
		if _, err := db.Exec(ctx, `insert into incoming_links (created_at, user_id, ip_address, current_user_id, post_id, incoming_referer_id)
			values (now(), ?, ?::inet, null, ?, ?)`, l.UserID, l.IP, postIDs[0], refererID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `UPDATE topics SET incoming_link_count = incoming_link_count + 1
			WHERE id = (SELECT topic_id FROM posts where id = ?)`, postIDs[0]); err != nil {
			return err
		}
		_, err = db.Exec(ctx, `UPDATE posts SET incoming_link_count = incoming_link_count + 1 WHERE id = ?`, postIDs[0])
		return err
	})
}

func incomingDomain(ctx context.Context, name string, https bool, port int) (int64, error) {
	if _, err := db.Exec(ctx, `insert into incoming_domains (name, https, port) select ?, ?, ?
		where not exists (select 1 from incoming_domains where name = ? and https = ? and port = ?)
		on conflict do nothing`, name, https, port, name, https, port); err != nil {
		return 0, err
	}
	return db.SelectOne[int64](ctx, `select id from incoming_domains where name = ? and https = ? and port = ? limit 1`, name, https, port)
}

func incomingReferer(ctx context.Context, domainID int64, path string) (int64, error) {
	if _, err := db.Exec(ctx, `insert into incoming_referers (path, incoming_domain_id) select ?, ?
		where not exists (select 1 from incoming_referers where path = ? and incoming_domain_id = ?)
		on conflict do nothing`, path, domainID, path, domainID); err != nil {
		return 0, err
	}
	return db.SelectOne[int64](ctx, `select id from incoming_referers where path = ? and incoming_domain_id = ? limit 1`, path, domainID)
}
