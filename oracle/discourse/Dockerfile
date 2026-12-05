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

COPY --chown=discourse:discourse disgo-oracle/ /var/www/discourse/plugins/disgo-oracle/
COPY --chown=discourse:discourse dump_routes.rb /disgo/dump_routes.rb
COPY --chown=discourse:discourse entrypoint.sh /disgo/entrypoint.sh

EXPOSE 3000
ENTRYPOINT ["/disgo/entrypoint.sh"]
