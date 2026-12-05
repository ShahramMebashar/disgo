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

  module ::DisgoOracle
    COMMIT = "b69b9c02"

    class PingController < ::ActionController::Base
      def index
        render json: { oracle: true, commit: COMMIT }
      end
    end
  end

  Discourse::Application.routes.append do
    get "/disgo-oracle/ping" => "disgo_oracle/ping#index"
  end
end
