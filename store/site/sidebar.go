package site

import (
	"context"

	"go.laravel.com/db"
)

// SidebarURL is a sidebar_urls row.
type SidebarURL struct {
	ID       int64
	Name     string
	Value    string
	Icon     string
	External bool
	Segment  int
	Locale   *string
}

// SidebarSection is a public sidebar_sections row with its URLs by link position.
type SidebarSection struct {
	ID          int64
	Title       string
	Public      bool
	SectionType *int
	Locale      *string
	URLs        []SidebarURL `db:"-"`
}

// PublicSidebarSections is Site#anonymous_sidebar_sections:
// SidebarSection.public_sections ordered with the community section first.
func PublicSidebarSections(ctx context.Context) ([]SidebarSection, error) {
	sections, err := db.Select[SidebarSection](ctx, `select id, title, public, section_type, locale from sidebar_sections
		where public order by (section_type is not null) desc, (public is true) desc`)
	if err != nil || len(sections) == 0 {
		return []SidebarSection{}, err
	}
	ids := make([]int64, len(sections))
	for i, s := range sections {
		ids[i] = s.ID
	}
	type link struct {
		SectionID int64 `db:"sidebar_section_id"`
		SidebarURL
	}
	links, err := db.Select[link](ctx, `select l.sidebar_section_id, u.id, u.name, u.value, u.icon, u.external, u.segment, u.locale
		from sidebar_section_links l join sidebar_urls u on u.id = l.linkable_id
		where l.linkable_type = 'SidebarUrl' and l.sidebar_section_id in (?) order by l.position`, db.In(ids))
	if err != nil {
		return nil, err
	}
	for i := range sections {
		sections[i].URLs = []SidebarURL{}
		for _, l := range links {
			if l.SectionID == sections[i].ID {
				sections[i].URLs = append(sections[i].URLs, l.SidebarURL)
			}
		}
	}
	return sections, nil
}

// UserField is a user_fields row with its option values.
type UserField struct {
	ID             int64
	Name           string
	Description    string
	FieldTypeEnum  int
	Editable       bool
	Requirement    int
	ShowOnProfile  bool
	ShowOnUserCard bool
	ShowOnSignup   bool
	Searchable     bool
	Position       *int
	Options        []string `db:"-"`
}

// UserFields is UserField.includes(:user_field_options).order(:position).
func UserFields(ctx context.Context) ([]UserField, error) {
	fields, err := db.Select[UserField](ctx, `select id, name, description, field_type_enum, editable, requirement,
		show_on_profile, show_on_user_card, show_on_signup, searchable, position from user_fields order by position`)
	if err != nil || len(fields) == 0 {
		return []UserField{}, err
	}
	type option struct {
		UserFieldID int64 `db:"user_field_id"`
		Value       string
	}
	opts, err := db.Select[option](ctx, `select user_field_id, value from user_field_options order by id`)
	if err != nil {
		return nil, err
	}
	for i := range fields {
		for _, o := range opts {
			if o.UserFieldID == fields[i].ID {
				fields[i].Options = append(fields[i].Options, o.Value)
			}
		}
	}
	return fields, nil
}
