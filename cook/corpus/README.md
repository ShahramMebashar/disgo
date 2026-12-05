# Cooking corpus

Recorded from the pinned reference Discourse (`POST /disgo-oracle/cook`) against the `basic` fixture
(`disgo_ref` reset from `disgo_fx_basic`, then `/disgo-oracle/reset`). Regenerate with:

```
go run ./cmd/cookcorpus extract
go run ./cmd/cookcorpus generate -n 10000 -seed 1
go run ./cmd/cookcorpus record -in cook/corpus/inputs-spec.json -out cook/corpus/spec.jsonl
go run ./cmd/cookcorpus record -in cook/corpus/inputs-generated.json -out cook/corpus/generated.jsonl
```

## Files

- `inputs-spec.json`, `inputs-generated.json`: raw inputs (`{source, raw}`).
- `spec.jsonl`, `generated.jsonl`: one entry per line:
  `{id, source, raw, opts, cooked, error, helper_calls}`. `id` is `sha256(raw)[:16]`; `opts` is always `{}`.
  A reference error is an expected outcome (`cooked` null, `error` set). `helper_calls` is the ordered
  log of host callbacks (`hashtag_lookup`, `lookup_upload_urls`, `avatar_template`, ...) with results.

## Counts

- `spec.jsonl`: 209 entries (literals from `spec/lib/pretty_text_spec.rb` and `spec/lib/pretty_text/**/*_spec.rb`); 59 interpolated or non-literal inputs skipped; 0 error entries; 21 with helper calls.
- `generated.jsonl`: 10000 entries (seed 1); 0 error entries; 6502 with helper calls. 358 entries repeat an earlier `raw` (same `id`); they are kept so the count is exactly `-n`.

## Extractor

`oracle/discourse/extract_cook_inputs.rb` uses Prism (Ruby's bundled parser, successor of Ripper) instead of
Ripper because Prism returns unescaped literal values, including heredocs. Only calls named `cook` with no
receiver or `PrettyText` as receiver are considered.

## Determinism

No normalization is applied. Two consecutive recordings of both corpora were byte-identical: no timestamps,
random ids or upload shas appear in the cooked output or helper-call logs for these inputs.
The generator is seeded (`math/rand/v2` PCG), so inputs are reproducible for a given Go version.
