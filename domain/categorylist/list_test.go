package categorylist

import (
	"slices"
	"testing"

	"app/domain/category"
	"app/domain/guardian"
	"app/domain/settings"
)

func ptr[T any](v T) *T { return &v }

func anon() *guardian.Guardian {
	s := settings.New(settings.Defs, nil, nil)
	return guardian.New(guardian.Anonymous(s), s)
}

func cat(id, parent int64, restricted bool) category.Category {
	return category.Category{ID: id, ParentCategoryID: parent, ReadRestricted: restricted, NumFeaturedTopics: ptr(2),
		TopicCount: int(id), TopicsWeek: ptr(1)}
}

func ids(items []*Item) []int64 {
	var out []int64
	for _, it := range items {
		out = append(out, it.Category.ID)
	}
	return out
}

func TestBuildFoldsSubcategoriesPrunesUncategorizedAndDemotesMuted(t *testing.T) {
	all := []category.Category{cat(1, 0, false), cat(2, 0, false), cat(3, 2, false), cat(4, 2, true), cat(5, 0, false), cat(6, 3, false)}
	ordered := []category.Category{all[0], all[1], all[2], all[4], all[5]} // secured: 4 is hidden
	o := Options{IncludeTopics: true, IncludeSubcategories: true, UncategorizedID: 1, Page: 1,
		Levels: map[int64]int{2: LevelMuted}, DefaultLevel: LevelRegular}
	var asked []int64
	l, err := Build(anon(), o, ordered, all, func(ids []int64) (map[int64][]int64, error) {
		asked = ids
		return map[int64][]int64{2: {10, 11, 12}, 3: {13}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(l.Categories); !slices.Equal(got, []int64{5, 2}) {
		t.Fatalf("categories %v: uncategorized pruned, muted 2 last", got)
	}
	if !slices.Equal(asked, []int64{1, 2, 3, 6, 5}) {
		t.Fatalf("featured asked for %v", asked)
	}
	g := l.Categories[1]
	if !slices.Equal(g.TopicIDs, []int64{10, 11}) || !slices.Equal(g.SubcategoryIDs, []int64{3}) || !g.HasChildren ||
		g.SubcategoryCount != 1 || g.Stats != [5]int{0, 2, 0, 0, 5} {
		t.Fatalf("category 2 %+v", g)
	}
	if sub := g.SubcategoryList; len(sub) != 1 || sub[0].Category.ID != 3 || len(sub[0].SubcategoryList) != 1 || sub[0].SubcategoryList[0].Category.ID != 6 {
		t.Fatalf("nested subcategories %+v", sub)
	}
}

func TestBuildWithParentLeavesSubcategoryIDsUnset(t *testing.T) {
	all := []category.Category{cat(2, 0, false), cat(3, 2, false)}
	l, err := Build(anon(), Options{ParentCategoryID: 2, Page: 1}, all[1:], all, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(l.Categories); !slices.Equal(got, []int64{3}) || l.Categories[0].SubcategoryIDs != nil || l.Categories[0].TopicIDs != nil {
		t.Fatalf("children %v %+v", got, l.Categories[0])
	}
	if l, _ := Build(anon(), Options{Page: 2}, all, all, nil); len(l.Categories) != 0 {
		t.Fatal("page 2 lists nothing without pagination")
	}
}
