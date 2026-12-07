# 8. Vendored frontend build and compiled CSS

Date: 2026-12-07

## Status

Accepted for M1. CSS compilation is deferred to M8.

## Context

The anonymous Ember app boots from files Discourse builds or compiles:

- the Ember build (`frontend/discourse/dist`, served from `public/assets/js` with `.br` siblings);
- static `public/images`, `public/fonts` and `public/javascripts`;
- compiled SCSS from `stylesheets#show`, the theme JS from `theme_javascripts#show`, the SVG sprite from `svg_sprite#show` and the highlight.js bundle from `highlight_js#show`.

Disgo has no Node build, no SCSS compiler and no theme system before M8. The reference compiles CSS at runtime on the first request (`tmp/stylesheet-cache`), because the image is precompiled without a database (ADR 0003).

## Decision

- `cmd/vendorassets` copies the build out of the pinned oracle image into `resources/frontend` (embedded by package `resources/frontend`; not `vendor/`, which Go treats as a module vendor tree):
  - `ember/`: `manifest/manifest.json`, `BUILD_INFO.json`, and `public/assets/js/*` with their `.br` siblings. Plugin JS (`assets/js/plugins`) and source maps are left out.
  - `public/`: `images` (emoji: only the default `twitter` set), `fonts` and `javascripts`. `go:embed` refuses `*` in names, so `keycap_*.png` is stored as `keycap_%2A.png`, and the handler maps the name.
- It fetches the rest over HTTP from a baseline home page, after `cmd/fixture reset -fixture basic` and the oracle reset:
  - the compiled CSS for theme −1: `common`, `color_definitions_light-default_-1_-1` and `color_definitions_dark_13_-1`;
  - the theme −1 JS;
  - the SVG sprite and the highlight.js bundle.
- `meta.json` records:
  - `core_tree_hash`;
  - the theme JS `Last-Modified`;
  - the sprite and highlight.js versions;
  - the stylesheet names;
  - the rebranded files;
  - the placeholder brand images.
- `go run ./cmd/vendorassets -check` verifies that the vendored `BUILD_INFO.json` `core_tree_hash` and `manifest.json` match the pinned image.
- **Rebrand pass.** Only `oracle/rebrand.yaml` entries marked `assets: true` apply to vendored `.js` and `.css`. Filenames and digests are kept, because the manifest references them.
  - A rewritten file loses its stale `.br`, since Go has no brotli encoder in the standard library.
  - The pass refuses to run if the manifest carries `integrity` hashes. Neither the manifest nor the layout has any.
  - Today no entry is marked. Every `Discourse` left in the JS and CSS is either a wire identifier (headers such as `Discourse-Present`, the `Discourse` global, `discourse-*` classes, `--discourse_id-*` variables) or developer console text. User-facing strings come from the locale bundles, which are rebranded (ADR 0007).
- **Brand images.** `cmd/vendorassets` overwrites `images/discourse-logo-sketch.png`, `discourse-logo-sketch-small.png`, `d-logo-sketch.png` and `d-logo-sketch-small.png` with placeholder Disgo images of the same size. The paths stay, per `docs/branding-exceptions.md`.
- **Serving** (`compat/assets`):
  - `/assets/*` negotiates `Accept-Encoding: br`, sends `Vary: accept-encoding` and `Cache-Control: max-age=31556952, public, immutable`. The reference's own static server sends no `Cache-Control`; its production nginx adds the year.
  - `/images`, `/fonts` and `/javascripts` are plain static files with Rack's content types.
  - The four controller actions match the reference's headers: `immutable`, `Last-Modified`, content types, CORS, and stale-version redirects.

### Baseline the CSS is valid for

The vendored CSS, theme JS, sprite and highlight.js bundle are valid only for these baseline settings and plugin state:

- the `basic` fixture;
- `default_theme_id` −1 (Foundation), no theme components;
- the light-default color scheme and the seeded dark scheme 13;
- the default `highlighted_languages`;
- no custom SVG icons.

Every default-on plugin is disabled through site settings:

- `chat_enabled`, `checklist_enabled`, `details_enabled`, `lazy_videos_enabled`;
- `discourse_local_dates_enabled`, `discourse_narrative_bot_enabled`, `presence_enabled`;
- `discourse_reactions_enabled`, `solved_enabled`, `discourse_templates_enabled`;
- `topic_voting_enabled`, `enable_markdown_footnotes`, `poll_enabled`, `spoiler_enabled`;
- `boards_enabled`, `enable_discourse_workflows`.

Any setting change that alters a CSS digest, the theme JS, the sprite version or the highlight.js version is unsupported until M8:

- color schemes;
- theme or theme settings;
- `highlighted_languages`;
- an enabled plugin's CSS or icons;
- `svg_icon_subset`.

On such a change the layout would name a digest Disgo does not hold (404), or a version it redirects back from.

## Consequences

- About 47 MB of generated files, marked `linguist-generated=true -diff` in `.gitattributes`, embedded in the binary.
- To revendor: reset the oracle to `basic`, then run `go run ./cmd/vendorassets`. Then update the digests in `oracle/corpus/assets` and the chunk list in `compat/assets/ember_assets_test.go`.
- `make ci-oracle` compares headers and bytes against the live reference (`oracle/corpus/assets`), so drift fails CI.
- M8 replaces the vendored CSS, theme JS and sprite with native compilation and the theme system. The Ember build stays vendored and pinned to the reference image.
