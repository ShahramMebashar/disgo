# 7. Vendored client locale bundles

Date: 2026-12-06

## Status

Accepted for M1. Native generation is deferred to M7.

## Context

The client loads `main` and `mf` bundles from `/extra-locales/<digest>/<locale>/<bundle>.js` (`app/controllers/extra_locales_controller.rb`). `main` is the merged core and plugin `client.<locale>.yml` plus moment configuration; `mf` is every `*_MF` key compiled by the Ruby `messageformat` gem, which runs JavaScript. Generating them natively needs a MessageFormat compiler or a JS runtime on the request path, and is only needed once admins can override translations.

## Decision

- M1 vendors the reference's compiled `main`, `mf`, `admin` and `wizard` bundles for every locale with a `config/locales/client.<locale>.yml` (49), fetched by `cmd/vendorlocales` from the oracle reset to the `basic` fixture.
- The rebrand map (`oracle/rebrand.yaml`, entries with `scope: locales`) is applied at vendoring time. The digest is `sha1("3|" + served content)`, computed from the rebranded content. Wire names (`Discourse.Formatter`, the `Discourse-Present` header) are protected.
- Server strings (`domain/i18n`) come from a vendored subset of `server.<locale>.yml` and the `js.*` keys the server reads, rebranded at load time through the same map (`resources/locales/rebrand.yaml`, generated).
- Files live in `resources/locales` (embedded by the `resources` package), not `vendor/`: a top-level `vendor` directory is a Go module vendor tree.
- `overrides` is the empty string, as in the reference without translation overrides (`output_client_overrides` returns ""), served with the `sha1("3|")` digest. Real overrides arrive in M7.

## Consequences

- About 50 MB of generated, committed JavaScript. Revendoring is `go run ./cmd/vendorlocales` against the `basic` fixture, after which the corpus digests in `oracle/corpus/locales` must be updated (a feature test fails until they are).
- The `body: js` corpus cases compare Disgo's bundle with the live reference bundle after the rebrand map, so drift fails `make ci-oracle`.
- M7 replaces vendoring with native generation and per-site overrides.
