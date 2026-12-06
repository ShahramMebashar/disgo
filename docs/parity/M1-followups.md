# M1 follow-ups

These are known gaps in the anonymous read-only port. The M1 fixtures cannot reach any of them, so the oracle corpus cannot catch them yet. Each item names where it lives and what closes it.

| Gap | Where | Reference | Closes when |
|---|---|---|---|
| **Tags.** `top_tags` and `navigation_menu_site_top_tags` are always `[]`, and `anonymous_default_navigation_menu_tags` is never emitted. Tag visibility (hidden tag groups) is not modelled. | `compat/site/serializer.go` | `site_serializer.rb:296-401`, `Tag.top_tags` | The tags milestone ports `Tag`, `DiscourseTagging.visible_tags` and `category_tag_stats`. |
| **Watched words.** `censored_regexp` is `[]` and `watched_words_replace`/`watched_words_link` are `null`, as on a site with no watched words. | `compat/site/serializer.go` | `WordWatcher.serialized_regexps_for_action` | Watched words are ported. |
| **Content localization.** Category names/descriptions and sidebar section titles/link names are never translated. Only the anon cache key honours `content_localization_enabled`. | `compat/category/basic.go`, `compat/site/serializer.go` | `ContentLocalization.show_translated_*` | Content localization is ported. |
| **`lazy_load_categories_groups`.** The Guardian check exists (`CanLazyLoadCategories`). Anonymous visitors are only in it when the setting names everyone/anonymous_users, and in that case `Site#categories` must preload sidebar categories only. Disgo still returns every visible category. | `compat/site/site.go` (`visibleCategories`) | `site.rb:147-163` | Lazy loading is ported. |
| **Locale from Accept-Language or cookie.** The locale is always `default_locale`. `set_locale_from_accept_language_header` and the locale cookie are ignored. | `compat/site` (`d.locale`) | `ApplicationController#set_locale` | The request locale middleware lands. |
| **`denied_emojis` aliases.** The value is a plain split of `emoji_deny_list`. `Emoji.load_denied` also expands aliases. | `compat/site/serializer.go` | `app/models/emoji.rb:50-53` | Emoji data is vendored. |
| **`description_excerpt` is text only.** The output is plain text cut at 300 characters with `&hellip;`. `ExcerptParser` keeps links, emoji images and code spans. | `domain/category/text.go` | `lib/excerpt_parser.rb` | The cook/excerpt pipeline is ported. |
| **Plugin auth providers.** Only `Discourse::BUILTIN_AUTH` is modelled. Providers from apple, amazon, microsoft, oauth2-basic, openid-connect, patreon and lti are never listed. | `compat/site/auth.go` | `DiscoursePluginRegistry.auth_providers` | Those plugins' milestones. |
| **Plugin homepages.** For blog, the custom-domain check (`Blog::Instance.default_blog.url`) is not modelled. For chat, the homepage path is `null` unless chat is the anonymous homepage, which is not modelled either. | `compat/site/dynamic.go` | `plugins/blog/plugin.rb:26-33`, `plugins/chat/plugin.rb:474-490` | The blog and chat milestones. |
| **Plugin category types.** `category_types` only ever holds Discussion; events, ideas and support never match. | `compat/category/basic.go` | `Categories::TypeRegistry` | Those plugins' milestones. |
| **Letter avatar fallback version.** With `external_system_avatars_url` blank, `/letter_avatar/...` uses version `5`. The reference appends the runtime ImageMagick version. | `domain/user/avatar.go` | `LetterAvatar.version` | Letter avatars are served. |
| **`redirect_to_login` `auth_immediately` branches.** The DiscourseConnect and single-provider redirects are not modelled. | `compat/site/site.go` | `application_controller.rb:882-905` | Login, M2. |
