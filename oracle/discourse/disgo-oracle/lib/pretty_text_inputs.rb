# frozen_string_literal: true

# Derived from Discourse lib/pretty_text.rb lines 176-211 (create_es6_context and markdown) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Copied for the Disgo oracle; modified 2026-12-05.

module ::DisgoOracle
  # The inputs PrettyText feeds its JS context, exported so another JS engine
  # can be set up the same way (see lib/pretty_text.rb create_es6_context and
  # markdown at the pinned commit).
  module PrettyTextInputs
    class << self
      def extras
        plugin_scripts + vendored_scripts
      end

      # Mirrors the opt_input built by PrettyText.markdown with opts = {}.
      def base_options
        custom_emoji = {}
        Emoji.custom.map { |e| custom_emoji[e.name] = e.cdn_url }
        allowed_iframes =
          DiscoursePluginRegistry.apply_modifier(
            :pretty_text_allowed_iframes,
            SiteSetting.allowed_iframes.split("|"),
          )
        {
          siteSettings: SiteSetting.client_settings_hash,
          allowedIframes: allowed_iframes,
          paths: ::PrettyText.paths,
          customEmoji: custom_emoji,
          customEmojiTranslation: Plugin::CustomEmoji.translations,
          emojiDenyList: Emoji.denied,
          censoredRegexp: WordWatcher.serialized_regexps_for_action(:censor),
          watchedWordsReplace: WordWatcher.regexps_for_action(:replace),
          watchedWordsLink: WordWatcher.regexps_for_action(:link),
          additionalOptions: Site.markdown_additional_options,
          avatar_sizes: SiteSetting.avatar_sizes,
          hashtagTypesInPriorityOrder:
            HashtagAutocompleteService.ordered_types_for_context("topic-composer"),
          hashtagLookupLimit: HashtagAutocompleteService::HASHTAGS_PER_REQUEST,
          hashtagIcons: HashtagAutocompleteService.data_source_icon_map,
        }
      end

      private

      def plugin_scripts
        Discourse.plugins.flat_map do |plugin|
          Dir
            .glob("#{plugin.directory}/assets/javascripts/**/discourse-markdown/**/*.{js,js.es6}")
            .filter { |a| File.file?(a) }
            .map do |f|
              module_name =
                f.sub(%r{\A.+assets/javascripts/}, "discourse/plugins/#{plugin.name}/").sub(
                  /\.js(\.es6)?\z/,
                  "",
                )
              source = AssetProcessor.new.perform(File.read(f), nil, module_name)
              { name: module_name, source: source }
            end
        end
      end

      def vendored_scripts
        (
          DiscoursePluginRegistry.vendored_core_pretty_text.to_a +
            DiscoursePluginRegistry.vendored_pretty_text.to_a
        ).map { |path| { name: path.to_s.sub(%r{\A.+/plugins/}, "plugins/"), source: File.read(path) } }
      end
    end
  end
end
