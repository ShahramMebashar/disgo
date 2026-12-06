# frozen_string_literal: true

# name: disgo-oracle
# about: Test-only helpers for running Discourse as the Disgo parity oracle
# version: 0.1
# authors: Disgo
# url: https://github.com/disgo/disgo

DISGO_ORACLE_ENABLED = ENV["DISGO_ORACLE"] == "1"

after_initialize do
  next if !DISGO_ORACLE_ENABLED

  # Run Sidekiq jobs inline so each request drains its own queue.
  Jobs.run_immediately!

  require_relative "lib/seeder"
  require_relative "lib/cook_recorder"
  require_relative "lib/pretty_text_inputs"

  module ::DisgoOracle
    COMMIT = "b69b9c02"

    class PingController < ::ActionController::Base
      def index
        render json: { oracle: true, commit: COMMIT }
      end
    end

    # JSON-only test endpoints; no CSRF, sessions or auth.
    class HelpersController < ::ActionController::Base
      skip_forgery_protection

      def reset
        # The harness swaps the database underneath us, so drop pooled
        # connections first; the next query reconnects.
        ActiveRecord::Base.connection_handler.clear_all_connections!(:all)
        Discourse.redis.flushdb
        Rails.cache.clear
        SiteSetting.refresh!
        render json: { reset: true }
      end

      # Per-case site setting overrides (oracle harness `settings:`), set
      # through the normal setters so overrides, caches and MessageBus
      # notifications behave as on a live site: {name: value}.
      def settings
        body = json_body
        if !body.is_a?(Hash)
          return render json: { error: "body must be an object" }, status: 422
        end
        body.each { |name, value| SiteSetting.public_send("#{name}=", value) }
        render json: { settings: body.keys }
      rescue StandardError => e
        render json: { error: "#{e.class}: #{e.message}" }, status: 422
      end

      def seed
        counts = Seeder.new(json_body).seed!
        render json: { seeded: counts }
      rescue StandardError => e
        render json: {
                 error: "#{e.class}: #{e.message}",
                 hint: "reset the database from its template before retrying",
               },
               status: 422
      end

      # Derived data the scheduled jobs would compute on a live site, so
      # templates are snapshotted with it (research §0.4): top_topics,
      # category featured topics and per-category stats. Cached summaries
      # (users#summary, Discourse.cache) are cleared too.
      def refresh_derived
        TopTopic.refresh!
        CategoryFeaturedTopic.feature_topics
        Category.update_stats
        Discourse.cache.clear
        render json: { refreshed: true }
      end

      def cook
        body = json_body
        raw = body.is_a?(Hash) ? body["raw"] : nil
        if !raw.is_a?(String)
          return render json: { error: "raw must be a string" }, status: 422
        end
        opts = body["opts"].is_a?(Hash) ? body["opts"].deep_symbolize_keys : {}
        cooked, error, calls = CookRecorder.cook(raw, opts)
        render json: { cooked: cooked, error: error, helper_calls: calls }
      rescue JSON::ParserError => e
        render json: { error: "#{e.class}: #{e.message}" }, status: 422
      end

      # Emoji.unicode_replacements_json, raw: the argument of
      # __PrettyText.setUnicode in PrettyText.create_es6_context.
      def emoji_unicode
        render plain: Emoji.unicode_replacements_json, content_type: "application/json"
      end

      # What create_es6_context evaluates after the core bundle, in order:
      # plugin discourse-markdown files (transpiled exactly as apply_es6_file
      # does), then vendored core and plugin pretty-text files.
      def pretty_text_extras
        render json: {
                 helpers: ::PrettyText::Helpers.instance_methods.map(&:to_s),
                 scripts: PrettyTextInputs.extras,
               }
      end

      # The second argument PrettyText.markdown passes to __PrettyText.cook
      # for empty opts (the per-cook opts are mapped by the caller).
      def cook_options
        render json: PrettyTextInputs.base_options
      end

      # PrettyText.cleanup (the Ruby half of PrettyText.cook) for markdown
      # HTML produced elsewhere: {items: [{html, opts}]} -> {cooked: [...]}.
      def cleanup
        items = json_body["items"]
        if !items.is_a?(Array)
          return render json: { error: "items must be an array" }, status: 422
        end
        cooked =
          items.map do |item|
            opts = item["opts"].is_a?(Hash) ? item["opts"].deep_symbolize_keys : {}
            ::PrettyText.cleanup(item["html"].to_s, opts)
          end
        render json: { cooked: cooked }
      rescue JSON::ParserError => e
        render json: { error: "#{e.class}: #{e.message}" }, status: 422
      end

      private

      def json_body
        JSON.parse(request.raw_post.presence || "{}")
      end
    end
  end

  DisgoOracle::CookRecorder.install!

  Discourse::Application.routes.append do
    get "/disgo-oracle/ping" => "disgo_oracle/ping#index"
    post "/disgo-oracle/reset" => "disgo_oracle/helpers#reset"
    post "/disgo-oracle/seed" => "disgo_oracle/helpers#seed"
    post "/disgo-oracle/settings" => "disgo_oracle/helpers#settings"
    post "/disgo-oracle/refresh-derived" => "disgo_oracle/helpers#refresh_derived"
    post "/disgo-oracle/cook" => "disgo_oracle/helpers#cook"
    get "/disgo-oracle/emoji-unicode" => "disgo_oracle/helpers#emoji_unicode"
    get "/disgo-oracle/pretty-text-extras" => "disgo_oracle/helpers#pretty_text_extras"
    get "/disgo-oracle/cook-options" => "disgo_oracle/helpers#cook_options"
    post "/disgo-oracle/cleanup" => "disgo_oracle/helpers#cleanup"
  end
end
