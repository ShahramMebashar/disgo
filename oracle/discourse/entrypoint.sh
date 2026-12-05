#!/bin/bash
# Oracle entrypoint: migrate, then run the production web server (Pitchfork).
set -euo pipefail
cd /var/www/discourse

bin/rails db:create 2>/dev/null || true
bin/rails db:migrate

export UNICORN_BIND_ALL=1 UNICORN_PORT=3000 UNICORN_SIDEKIQS=0
exec bin/pitchfork -E production -c config/pitchfork.conf.rb
