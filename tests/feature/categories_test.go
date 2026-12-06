package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/db"

	"app/domain/guardian"
	"app/domain/settings"
	"app/store/categories"
	"app/tests"
)

func TestSecuredHidesReadRestrictedCategoriesFromAnon(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	seedSiteCategories(t, ctx)
	s := settings.New(settings.Defs, nil, nil)
	cond, args := categories.Secured(guardian.New(guardian.Anonymous(s), s))
	ids, err := db.Select[int64](ctx, `select id from categories where `+cond+` order by id`, args...)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ids, []int64{1, 4}) {
		t.Fatalf("secured ids %v, want [1 4]", ids)
	}
}
