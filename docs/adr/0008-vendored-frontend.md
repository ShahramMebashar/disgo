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
- `mtimes.json` records each copied file's mtime in the reference image. tar keeps it, and it is recorded before the rebrand pass and the brand images. The static handler sends it as `Last-Modified`, as Rack's file server does.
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
  - One entry is marked: the unsupported-browser link `https://discourse.org/about#browser`, which now points at `${project_url}#supported-browsers`, the placeholder project URL (`docs/branding-exceptions.md`). It is unscoped, so it also rewrites `js.browser_update` in every locale bundle (revendored) and reference bodies before diffing.
    - The rewritten file is `browser-update-91688f13.js`. It keeps its name: the layout resolves it by its logical name `browser-update`, and nothing verifies the filename digest. Its `.br` is dropped, so it is served raw (about 2 KB).
  - Every other `Discourse` left in the JS and CSS is either a wire identifier (headers such as `Discourse-Present`, the `Discourse` global, `discourse-*` classes, `--discourse_id-*` variables) or developer console text. User-facing strings come from the locale bundles, which are rebranded (ADR 0007).
- **Brand images.** `cmd/vendorassets` overwrites `images/discourse-logo-sketch.png`, `discourse-logo-sketch-small.png`, `d-logo-sketch.png` and `d-logo-sketch-small.png` with placeholder Disgo images of the same size. The paths stay, per `docs/branding-exceptions.md`.
- **Serving** (`compat/assets`):
  - Static files are plain `http.Handler`s (`route.Handle`) over `http.ServeContent`, read straight from the embedded file. That gives `Content-Length`, `Last-Modified` (the reference mtime), `If-Modified-Since` → 304 and byte ranges (206), as Rack's file server does.
  - `/assets/*` serves the `.br` sibling with `Content-Encoding: br` when brotli is accepted, and sends `Vary: accept-encoding`.
  - **Divergence:** `/assets/*` also sends `Cache-Control: max-age=31556952, public, immutable`, which the reference's static server does not. Production Discourse sets it in nginx in front of the app; Disgo has no such front by default, and the brief mandates it. The filenames are content-hashed, so the year is safe. Corpus cases do not compare this header.
  - `/images`, `/fonts` and `/javascripts` use Rack's content types.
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

Also unsupported:
- an `emoji_set` other than `twitter`: its images are not vendored;
- source maps: `.map` requests for JS, CSS and theme JS are 404, and the `sourceMappingURL` comments in the vendored files point at them.

## Consequences

- About 47 MB of generated files, marked `linguist-generated=true -diff` in `.gitattributes`, embedded in the binary.
- The CSS digests also hash the oracle image's plugin files. Even a change to `oracle/discourse/disgo-oracle/plugin.rb` renames the stylesheets, and the `stylesheet-*` corpus cases then 404 on the reference. Revendor after any oracle image change. The stylesheet cases warm the reference with `warm_ref: [/]`, because a fresh container compiles CSS only while rendering a page.
- To revendor: reset the oracle to `basic`, then run `go run ./cmd/vendorassets`. Then update the digests in `oracle/corpus/assets` and the chunk list in `compat/assets/ember_assets_test.go`.
- `make ci-oracle` compares headers and bytes against the live reference (`oracle/corpus/assets`), so drift fails CI.
- M8 replaces the vendored CSS, theme JS and sprite with native compilation and the theme system. The Ember build stays vendored and pinned to the reference image.
