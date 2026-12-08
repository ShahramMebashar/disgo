package feature_test

import (
	"context"
	"testing"

	"app/store/categories"
	"app/store/site"
	"app/tests"
)

// Every table categories.Load reads moves both category fingerprints: the
// site JSON's (categories.All) and the topic lists' (ForLists).
func TestCategoryFingerprintsCoverEveryLoadedTable(t *testing.T) {
	ctx := tests.New(t).Context()
	mustExec(t, ctx, `insert into uploads (id, user_id, original_filename, filesize, url, width, height, extension, created_at, updated_at)
		values (900, -1, 'bg.png', 1, '/uploads/bg.png', 10, 10, 'png', now(), now())`)
	mustExec(t, ctx, `insert into categories (id, name, name_lower, slug, user_id, color, uploaded_background_id, created_at, updated_at)
		values (900, 'C', 'c', 'c', -1, '0088CC', 900, now(), now())`)
	mustExec(t, ctx, `insert into topics (id, title, slug, user_id, last_post_user_id, category_id, bumped_at, created_at, updated_at, archetype)
		values (900, 'About the C category', 'about-the-c-category', -1, -1, 900, now(), now(), now(), 'regular')`)
	mustExec(t, ctx, `update categories set topic_id = 900 where id = 900`)
	mustExec(t, ctx, `insert into tag_groups (id, name, created_at, updated_at) values (900, 'TG', now(), now())`)
	mustExec(t, ctx, `insert into category_required_tag_groups (id, category_id, tag_group_id, created_at, updated_at)
		values (900, 900, 900, now(), now())`)
	for _, change := range []string{
		`update uploads set url = '/uploads/bg2.png' where id = 900`,
		`update topics set slug = 'about-c' where id = 900`,
		`update tag_groups set name = 'TG2' where id = 900`,
		`update category_required_tag_groups set min_count = 2 where id = 900`,
		`insert into category_form_templates (id, category_id, form_template_id, created_at, updated_at) values (900, 900, 1, now(), now())`,
	} {
		siteBefore, listsBefore := categoryVersions(t, ctx)
		mustExec(t, ctx, change)
		siteAfter, listsAfter := categoryVersions(t, ctx)
		if siteAfter == siteBefore {
			t.Errorf("site.DataVersion did not change after %s", change)
		}
		if listsAfter == listsBefore {
			t.Errorf("categories.Version did not change after %s", change)
		}
	}
}

func categoryVersions(t *testing.T, ctx context.Context) (string, string) {
	t.Helper()
	s, err := site.DataVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	l, err := categories.Version(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return s, l
}
