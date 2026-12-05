# Pinned reference Discourse for Disgo parity diffs. Test-only, never deployed.
# Resolved digest of discourse/base:release is recorded in docs/adr/0003.
FROM discourse/base:release

ARG DISCOURSE_REF=b69b9c02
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
