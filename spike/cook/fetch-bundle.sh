#!/usr/bin/env bash
# Copy the reference PrettyText inputs into spike/cook/bundle/:
# the precompiled core bundle, the plugin/vendored scripts create_es6_context
# evaluates after it, the emoji unicode map, and the base cook options.
# Needs the oracle up (make oracle-up). Resets disgo_ref to the basic fixture
# first, since the cook options include site settings.
set -euo pipefail
cd "$(dirname "$0")/../.."

ref="${REF:-http://127.0.0.1:9292}"
out=spike/cook/bundle
container="$(cd oracle && docker compose ps -q discourse)"
[ -n "$container" ] || { echo "fetch-bundle: oracle discourse container not running" >&2; exit 1; }
mkdir -p "$out"

src="$(docker exec "$container" sh -c 'ls /var/www/discourse/tmp/pretty-text-processor/pretty-text-*.js')"
[ "$(printf '%s\n' "$src" | wc -l)" -eq 1 ] || { echo "fetch-bundle: expected one bundle, got: $src" >&2; exit 1; }
docker cp "$container:$src" "$out/pretty-text.js"
basename "$src" > "$out/SOURCE"

go run ./spike/cook/cmd/cookspike -reset-only -ref "$ref"
curl -fsS --max-time 60 "$ref/disgo-oracle/emoji-unicode" -o "$out/emoji-unicode.json"
curl -fsS --max-time 300 "$ref/disgo-oracle/pretty-text-extras" -o "$out/extras.json"
curl -fsS --max-time 60 "$ref/disgo-oracle/cook-options" -o "$out/cook-options.json"
echo "fetch-bundle: $(basename "$src") -> $out"
