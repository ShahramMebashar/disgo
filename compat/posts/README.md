# PostSerializer for anonymous visitors

`compat/posts` ports `PostSerializer < BasicPostSerializer`
(`app/serializers/post_serializer.rb`, `basic_post_serializer.rb`) for the
anonymous guardian, as the topic view uses it (`topic_view` set, no
`add_raw` unless `include_raw`, no `add_title`, no `add_excerpt`).

Attributes without an `include_?` method are always emitted. For an
anonymous visitor `scope.user` is nil, `is_staff?`/`is_admin?` are false
and every `can_*` guardian check is false except where noted.

## The 46 `include_?` conditions of `post_serializer.rb`

| # | Method | Reference condition | Anonymous value | Disgo |
|---|---|---|---|---|
| 1 | `include_topic_title?` | `@add_title` | false (topic view never sets it) | omitted |
| 2 | `include_topic_html_title?` | `@add_title` | false | omitted |
| 3 | `include_category_id?` | `@add_title` | false | omitted |
| 4 | `include_excerpt?` | `@add_excerpt` | false | omitted |
| 5 | `include_truncated?` | `@add_excerpt` | false | omitted |
| 6 | `include_group_moderator?` | user in `category_group_moderator_user_ids` (needs `enable_category_group_moderation`) | false unless category group moderation is on | omitted (follow-up: category group moderation) |
| 7 | `include_can_permanently_delete?` | `can_permanently_delete && is_admin? && deleted_at` | false | omitted |
| 8 | `include_localized_oneboxes?` | `content_localization_enabled && …` | false while content localization is off | omitted (follow-up: content localization) |
| 9 | `include_title_is_group?` | `user.title.present?` | data dependent | emitted when the user has a title |
| 10 | `include_deleted_by?` | `is_staff? && deleted_by.present?` | false | omitted |
| 11 | `include_draft_sequence?` | `@draft_sequence.present?` | false (never passed) | omitted |
| 12 | `include_slug_title?` | `@topic_slug.present?` | false (no such attribute is declared; never emitted) | omitted |
| 13 | `include_raw?` | `@add_raw.present? && (!hidden \|\| staff \|\| yours)` | `include_raw` param and not hidden | emitted then |
| 14 | `include_link_counts?` | hidden and `!can_see_hidden_post?` → false; else link counts for the post present | data dependent | emitted when `TopicLink.counts_for` has links |
| 15 | `include_read?` | `@topic_view.present?` | true in the topic view (`read` is true without a user) | emitted |
| 16 | `include_reply_to_user?` | `!(suppress_reply_when_quoting && reply_quoted?) && reply_to_user` | data dependent | emitted then |
| 17 | `include_bookmark_reminder_at?` | `bookmarked` | false (no bookmarks) | omitted |
| 18 | `include_bookmark_name?` | `bookmarked` | false | omitted |
| 19 | `include_bookmark_auto_delete_preference?` | `bookmarked` | false | omitted |
| 20 | `include_bookmark_id?` | `bookmarked` | false | omitted |
| 21 | `include_display_username?` | `enable_names?` | setting | emitted when `enable_names` |
| 22 | `include_user_custom_fields?` | topic view's user custom fields for the user (`public_user_custom_fields`) | setting and data dependent | emitted when `public_user_custom_fields` names a field the user has |
| 23 | `include_static_doc?` | first post of a `static_doc_topic_ids` topic | data dependent | emitted then (`tos_topic_id`, `guidelines_topic_id`, `privacy_topic_id`) |
| 24 | `include_via_email?` | `via_email?` | data dependent | emitted then |
| 25 | `include_is_auto_generated?` | `via_email? && incoming_email.is_auto_generated` | data dependent | emitted then |
| 26 | `include_action_code?` | `action_code.present?` | data dependent | emitted (`public_topic` reads `open_topic` while login is required) |
| 27 | `include_action_code_who?` | action code and the `action_code_who` custom field | data dependent | emitted then |
| 28 | `include_action_code_path?` | action code and the `action_code_path` custom field | data dependent | emitted then |
| 29 | `include_notice_created_by_user?` | `is_staff? && notice.present? && …` | false | omitted |
| 30 | `include_notice?` | custom notice → true; new/returning user notices need `scope.user` | true for `custom` notices only | emitted for `custom` notices |
| 31 | `include_locked?` | `locked? && (yours \|\| is_staff?)` | false | omitted |
| 32 | `include_last_wiki_edit?` | `wiki && post_number == 1 && revisions.size > 0` | data dependent | omitted (follow-up: post revisions) |
| 33 | `include_hidden_reason_id?` | `hidden` | data dependent | emitted for hidden posts |
| 34 | `include_reviewable_id?` | `can_review_topic?` | false | omitted |
| 35 | `include_reviewable_score_count?` | `can_review_topic?` | false | omitted |
| 36 | `include_reviewable_score_pending_count?` | `can_review_topic?` | false | omitted |
| 37 | `include_user_suspended?` | `user.suspended?` | data dependent | emitted then |
| 38 | `include_user_locale?` | `allowed_user_locales.present? && is_admin? && …` | false | omitted |
| 39 | `include_user_status?` | `enable_user_status && user.has_status? && can_see_user_status?` | false while `enable_user_status` is off (default) | omitted (follow-up: user status) |
| 40 | `include_mentioned_users?` | `enable_user_status` | false by default | omitted (follow-up: user status) |
| 41 | `include_post_localizations_count?` | `content_localization_enabled && can_localize_post?` | false | omitted |
| 42 | `include_can_localize_post?` | `content_localization_enabled && can_localize_post?` | false | omitted |
| 43 | `include_locale?` | `content_localization_enabled` | false by default | omitted (follow-up: content localization) |
| 44 | `include_is_localized?` | `content_localization_enabled` | false by default | omitted |
| 45 | `include_language?` | `content_localization_enabled && locale.present?` | false by default | omitted |
| 46 | `include_localization_outdated?` | `include_is_localized? && is_localized` | false by default | omitted |

## `basic_post_serializer.rb`

| Method | Reference condition | Anonymous value | Disgo |
|---|---|---|---|
| `include_cooked_hidden?` | `hidden && !is_staff?` | true for hidden posts | emitted; `cooked` is then `flagging.user_must_edit` |
| `include_name?` | `enable_names?` | setting | emitted when `enable_names` |

## Always-emitted attributes with an anonymous value

- `yours`, `can_edit`, `can_delete`, `can_recover`, `can_wiki`, `bookmarked`: false.
- `can_see_hidden_post`: `can_see_hidden_post?`, true only with
  `granular_anonymous_and_logged_in_groups_permissions` and an anonymous group
  in `hidden_post_visible_groups`.
- `can_view_edit_history`: `!hidden && (wiki || edit_history_visible_to_public)`.
- `version`: 1 for a hidden post, else `public_version`.
- `actions_summary`: only likes are public and nothing can be acted on, so
  `[{id: 2, count: like_count}]` for a liked post, else `[]`.
- `badges_granted`: `[]` (follow-up: post header badges; no M1 fixture has one).
- `cooked`: read from the database as stored and emitted as a JSON string;
  the noscript writes it as the reference's `post.cooked.html_safe` does.
