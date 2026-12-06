// Derived from Discourse app/serializers/site_serializer.rb, app/models/notification.rb, lib/discourse.rb, lib/homepage_site_setting.rb, app/models/top_topic.rb, app/models/acl_target.rb and the bundled plugins' registrations (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

package site

import "app/domain/rbjson"

// Values the reference computes from code and plugin registrations only.
// Bundled plugins register them at boot whether or not they are enabled, so
// they are constant for the reference build (b69b9c02). Captured from the
// oracle's /site.json.
var (
	// notificationTypes is Notification.types.
	notificationTypes = rbjson.Raw(`{"mentioned":1,"replied":2,"quoted":3,"edited":4,"liked":5,"private_message":6,"invited_to_private_message":7,"invitee_accepted":8,"posted":9,"moved_post":10,"linked":11,"granted_badge":12,"invited_to_topic":13,"custom":14,"group_mentioned":15,"group_message_summary":16,"watching_first_post":17,"topic_reminder":18,"liked_consolidated":19,"post_approved":20,"code_review_commit_approved":21,"membership_request_accepted":22,"membership_request_consolidated":23,"bookmark_reminder":24,"reaction":25,"votes_released":26,"event_reminder":27,"event_invitation":28,"chat_mention":29,"chat_message":30,"chat_invitation":31,"chat_group_mention":32,"chat_quoted":33,"assigned":34,"question_answer_user_commented":35,"watching_category_or_tag":36,"new_features":37,"admin_problems":38,"linked_consolidated":39,"chat_watched_thread":40,"upcoming_change_available":41,"upcoming_change_automatically_promoted":42,"boost":43,"suggested_edit_created":44,"suggested_edit_accepted":45,"following":800,"following_created_topic":801,"following_replied":802,"circles_activity":900,"live_invitation":1000}`)
	// filters is Discourse.filters.
	filters = []string{"latest", "unread", "new", "unseen", "top", "read", "posted", "bookmarks", "hot", "votes"}
	// anonymousListFilters is Discourse.anonymous_list_filters.
	anonymousListFilters = []string{"latest", "top", "hot", "votes"}
	// homepageChoices is HomepageSiteSetting.choices.
	homepageChoices = []string{"latest", "new", "unseen", "top", "categories", "read", "posted", "bookmarks", "hot", "votes"}
	// periods is TopTopic.periods.
	periods = []string{"all", "yearly", "quarterly", "monthly", "weekly", "daily"}
	// topMenuItems is Discourse.top_menu_items.
	topMenuItems = []string{"latest", "unread", "new", "unseen", "top", "read", "posted", "bookmarks", "hot", "categories", "votes"}
	// anonymousTopMenuItems is Discourse.anonymous_top_menu_items.
	anonymousTopMenuItems = []string{"latest", "top", "categories", "hot", "categories", "top", "votes"}
	// markdownAdditionalOptions is Site.markdown_additional_options (chat registers it).
	markdownAdditionalOptions = rbjson.Raw(`{"chat":{"limited_pretty_text_features":["anchor","bbcode-block","bbcode-inline","code","category-hashtag","censored","chat-transcript","discourse-local-dates","emoji","inlineEmoji","html-img","hashtag-autocomplete","mentions","unicodeUsernames","onebox","quotes","spoiler-alert","table","text-post-process","upload-protocol","watched-words","chat-html-inline"],"limited_pretty_text_markdown_rules":["autolink","list","backticks","newline","code","fence","image","table","linkify","link","strikethrough","blockquote","emphasis","replacements","escape","entity"],"onebox_limit":"none","hashtag_configurations":{"topic-composer":["category","tag"]}}}`)
	// hashtagConfigurations is HashtagAutocompleteService.contexts_with_ordered_types.
	hashtagConfigurations = rbjson.Raw(`{"topic-composer":["category","tag"]}`)
	// hashtagIcons is HashtagAutocompleteService.data_source_icon_map.
	hashtagIcons = rbjson.Raw(`{"category":"folder","tag":"tag"}`)
	// accessControl is Site.access_control (the boards plugin's ACL target).
	accessControl = rbjson.Raw(`{"mandatory_acl":{"Boards::Board":[{"type":"group","id":1,"permission":"manage"}]},"banned_acl":{"Boards::Board":[{"type":"group","id":4,"permission":"manage"},{"type":"group","id":4,"permission":"edit"},{"type":"group","id":0,"permission":"manage"},{"type":"group","id":0,"permission":"edit"},{"type":"group","id":0,"permission":"view"}]}}`)
)

// tagsFilterRegexp is DiscourseTagging::TAGS_FILTER_REGEXP.source.
const tagsFilterRegexp = "[/\\?#\\[\\]@!\\$&'\\(\\)\\*\\+,;=%\\\\`^\\s|\\{\\}\"<>]+"

// userFieldMaxLength is UserField.max_length.
const userFieldMaxLength = 2048
