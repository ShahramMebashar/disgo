# Cooking corpus

Recorded from the pinned reference Discourse (`POST /disgo-oracle/cook`) against the `basic` fixture
(`disgo_ref` reset from `disgo_fx_basic`, then `/disgo-oracle/reset`). Regenerate with:

```
go run ./cmd/cookcorpus extract
go run ./cmd/cookcorpus generate -n 10000 -seed 1
go run ./cmd/cookcorpus record -in cook/corpus/inputs-spec.json -out cook/corpus/spec.jsonl
go run ./cmd/cookcorpus record -in cook/corpus/inputs-generated.json -out cook/corpus/generated.jsonl
go run ./cmd/cookcorpus probes
go run ./cmd/cookcorpus record -in cook/corpus/inputs-probes.json -out cook/corpus/probes.jsonl
```

## Files

- `inputs-spec.json`, `inputs-probes.json`: raw inputs (`{source, raw, opts}`). `inputs-generated.json` is derivable (`generate`) and gitignored.
- `spec.jsonl`, `probes.jsonl`, `generated.jsonl`: one entry per line:
  `{id, source, raw, opts, cooked, error, helper_calls}`.
  `id = sha256(raw + "\x00" + canonical JSON of opts with sorted keys, {} when empty)[:16]`; ids are unique within each file.
  A reference exception (HTTP 200 with non-null `error`) is an expected outcome (`cooked` null). Any non-2xx from the
  helper aborts the run. `helper_calls` is the ordered log of host callbacks with results.

## Counts

- `spec.jsonl`: 191 entries (9 with opts). Extractor found 202 literal calls; 11 exact (raw, opts) repeats dropped (first source kept). 15 entries have helper calls, 0 errors.
- Extractor skip histogram (66 skipped): `first_arg_non_literal` 44, `first_arg_interpolated` 14, `opts_requires_fixture_ids` 7 (opts with `user_id`/`topic_id`; permission scenarios deferred to M3), `first_arg_splat` 1, `opts_non_literal` 0.
  `first_arg_non_literal` is mostly `cook(md)` with a variable. The 8 textual "cook" hits in `helpers_spec.rb` are mostly prose/`cooking user`; only one is a real `PrettyText.cook(literal)` call.
- `generated.jsonl`: 10000 unique raws (seed 1), 0 errors, 6539 with helper calls, 3676 with non-ASCII text (ZWJ emoji, CJK, RTL; added in the M0b final fix). All opts `{}`.
- `probes.jsonl`: 5 entries, 1 error entry (`markdown_it_rules: ["nonexistent"]` raises `MiniRacer::RuntimeError`).

## Opts

The extractor captures a literal second argument (hash/keywords with symbol keys; string, symbol, number, bool, nil
or array values). Symbols become strings. The recorder sends `opts` to the cook helper.

## Error-path attempts

Tried against the real reference: a NUL byte, 1000 nested `> `, 500 nested `[quote]`, unknown `features_override`
(none raise: cooked normally). Unknown `markdown_it_rules` raises and is recorded. Bodies of roughly 50KB or
more with deep nesting (10k `> `, 2MB line, 3000 `[quote]`) get an empty HTTP 400 from the stack before reaching
the cooker, so they are infrastructure limits, not cook errors, and are not recorded. Invalid UTF-8 cannot travel in JSON.

## Determinism

No normalization is applied. Two consecutive recordings of both corpora were byte-identical: no timestamps,
random ids or upload shas appear in the cooked output or helper-call logs for these inputs.
The generator is seeded (`math/rand/v2` PCG), so inputs are reproducible for a given Go version.
