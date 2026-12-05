# Pinned reference Discourse for Disgo parity diffs. Test-only, never deployed.
# Base image pinned by digest (discourse/base:release at pin time); see docs/adr/0003.
ARG BASE_IMAGE=discourse/base@sha256:6c843e95f2ac6c97a48dc9683b36663b1d0c1a7eed382c0302cc40999fe2c39a
FROM ${BASE_IMAGE}

ARG DISCOURSE_REF=b69b9c02e63f78d44c1598919081d0e6406abf4f
ARG BUILD_JOBS=4
ENV RAILS_ENV=production

# Fresh clone of upstream at the pinned commit. The base image's own checkout
# is replaced; only its prebuilt gem directory is reused as a cache (bundler
# still verifies it against the pinned Gemfile.lock).
RUN git config --global --add safe.directory '*' \
 && git clone --filter=tree:0 https://github.com/discourse/discourse.git /tmp/discourse \
 && git -C /tmp/discourse checkout --detach "$DISCOURSE_REF" \
 && mv /var/www/discourse/vendor/bundle /tmp/discourse/vendor/bundle \
 && cp -a /var/www/discourse/.bundle /tmp/discourse/.bundle \
 && rm -rf /var/www/discourse \
 && mv /tmp/discourse /var/www/discourse \
 && chown -R discourse:discourse /var/www/discourse

WORKDIR /var/www/discourse
USER discourse

RUN bundle install --jobs "$BUILD_JOBS" \
 && pnpm install --frozen-lockfile

# Production PrettyText refuses to build its core bundle at runtime, so cooking
# (seeding posts, /disgo-oracle/cook) needs it precompiled; the Ember build also
# makes the HTML UI usable for browser tests. No DB/Redis at build time, so CSS
# compiles on first request instead. Runs before the plugin COPY so plugin edits
# don't invalidate this layer (the plugin ships no frontend assets).
RUN SKIP_DB_AND_REDIS=1 bin/rake assets:precompile

# Bulk-import tooling (script/bulk_import/base.rb needs redcarpet) for the
# volume generator, oracle/bin/volume. Gems come from the pinned Gemfile.lock.
RUN bundle config set --local with generic_import \
 && bundle install --jobs "$BUILD_JOBS"

COPY --chown=discourse:discourse disgo-oracle/ /var/www/discourse/plugins/disgo-oracle/
COPY --chown=discourse:discourse dump_routes.rb /disgo/dump_routes.rb
COPY --chown=discourse:discourse extract_cook_inputs.rb /disgo/extract_cook_inputs.rb
COPY --chown=discourse:discourse bulk/ /disgo/bulk/
COPY --chown=discourse:discourse entrypoint.sh /disgo/entrypoint.sh

EXPOSE 3000
ENTRYPOINT ["/disgo/entrypoint.sh"]
