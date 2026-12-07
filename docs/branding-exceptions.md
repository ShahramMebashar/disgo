# Branding exceptions

No user-facing Discourse name, logos or default copy ship in Disgo. These identifiers must stay because the wire protocol needs them.

| Identifier | Why it must stay | Spec ref |
|---|---|---|
| `X-Discourse-*` headers | Existing clients, bots and integrations depend on them | §4 |
| `Discourse` JS globals | The Ember frontend and plugins read them | §4 |
| `/session/sso*` routes | DiscourseConnect SSO is a guaranteed contract | §4 |

## Kept asset paths

| Path | Why it stays | What changes |
|---|---|---|
| `/images/discourse-logo-sketch.png`, `/images/discourse-logo-sketch-small.png` | Default logo uploads −5/−6 (`db/fixtures/010_uploads.rb:8-9`) point here, and the URLs appear in serialized site settings and avatar templates, so they must stay byte-identical with the reference. `oracle/rebrand.yaml` therefore does not map them. | Disgo serves its own image content at these paths (M1 Task 7, vendored asset overrides). |

## Project URL

Disgo has no public home yet. Every link to the project (the generator meta, `powered_by_html`, the unsupported-browser notice) uses the placeholder `https://example.invalid/disgo`.

**Set the real project URL here:**
1. Change `project_url` in `oracle/rebrand.yaml`. Rebrand entries reference it as `${project_url}`.
2. Change `buildinfo.ProjectURL` to match. A test keeps the two equal.
3. Revendor with `go run ./cmd/vendorlocales` and `go run ./cmd/vendorassets`, then update the corpus digests the feature tests name.

The oracle plugin's `url:` metadata (`oracle/discourse/disgo-oracle/plugin.rb`) carries the same placeholder.
