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
    post "/disgo-oracle/cook" => "disgo_oracle/helpers#cook"
  end
end
