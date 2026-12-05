# 5. JS runtime for PrettyText: v8go

Date: 2026-12-05

## Status

Accepted

## Context

Disgo cooks posts with the reference PrettyText bundle rather than a Go rewrite of markdown-it and its Discourse extensions. Spec §4 allows a permanent Node sidecar only if both embedded candidates (goja and v8go) fail. The M0b spike (`spike/cook/`) ran the bundle in each candidate over the Task 6 cooking corpus.

Setup mirrors `PrettyText.create_es6_context` at the pinned commit:

- `window = globalThis; window.devicePixelRatio = 2`, a `console` shim and `__PRETTY_TEXT = true`.
- `__Ruby.<method>` for every `PrettyText::Helpers` method, attached before the bundle runs. The helpers replay the entry's recorded `helper_calls`; an unrecorded call is an error and counts as a fidelity miss.
- The precompiled core bundle, then each plugin's transpiled `discourse-markdown` script and the vendored pretty-text files, in reference order. Then `__PrettyText.setUnicode(Emoji.unicode_replacements_json)`.
- Each cook calls `__PrettyText.cook(raw, opt_input)`, with `opt_input` built the way `PrettyText.markdown` builds it from the cook opts.

`spike/cook/fetch-bundle.sh` copies these inputs out of the oracle (new `disgo-oracle` endpoints: `emoji-unicode`, `pretty-text-extras`, `cook-options`). The corpus holds `PrettyText.cook` output, which is the JS markdown pass followed by the Ruby `PrettyText.cleanup` (rel attributes, mentions, script scrub). The spike therefore sends each engine's markdown output through the reference's own cleanup (`POST /disgo-oracle/cleanup`, outside the timed section) before comparing. That isolates engine fidelity; porting cleanup is later work. Equality uses `htmlnorm.Diff`. A reference error matches when the engine also errors.

Each engine runs in a fresh subprocess, so its peak RSS is its own. macOS arm64 (Apple M3 Max), Go 1.27.4, Node 24.22.1.

## Results

`spike/cook/results.json`, from `cookspike -engines goja,v8go,node -corpus cook/corpus/spec.jsonl,cook/corpus/generated.jsonl,cook/corpus/probes.jsonl -sample 1000 -sample-engines goja -seed 1`.

| Engine | spec.jsonl (191) | generated.jsonl | probes (5) | p50 / p95 per cook (spec) | p50 / p95 per cook (generated) | Peak RSS | Init |
|---|---|---|---|---|---|---|---|
| goja (`github.com/dop251/goja`) | 185/191 = **96.86%** | 1000/1000 = 100%, **sampled 1000/10000 (seed 1)** | 5/5 | 230.7 / 461.5 ms | 463.0 / 482.2 ms | 88 MiB | 134 ms |
| v8go (`rogchap.com/v8go` v0.9.0, V8 11.1) | 191/191 = **100%** | 10000/10000 = **100%** | 5/5 | 0.71 / 2.98 ms | 0.78 / 1.52 ms | 1185 MiB | 43 ms |
| Node sidecar (`node-host.mjs`) | 191/191 = 100% | 10000/10000 = 100% | 5/5 | 0.79 / 1.88 ms | 0.93 / 1.38 ms | 384 MiB (Go + node) | 62 ms |

All figures are normalized equality. Every normalized-equal output was also byte-exact. No engine made an unrecorded helper call. The one expected probe error (`markdown_it_rules: ["nonexistent"]`) raised in every engine.

The user stopped goja's full run over `generated.jsonl` partway because of its speed (p95 about 450 ms per cook, so 10000 entries take well over an hour). Its generated figures therefore come from a fixed 1000-entry sample (seed 1). Goja's spec result (185/191) already excludes it under the rules below, unless its misses are shim differences, and they are not. v8go and Node ran every corpus in full.

### Goja's misses

All six spec misses are ZWJ emoji sequences: `👱🏿‍♀️`, `👩‍🎤`, `👩🏾‍🎓`, `🤷‍♀️`, `❤️‍🔥` and `🐦‍🔥`. For example, `❤️‍🔥` cooks to `:heart:` instead of `:heart_on_fire:`, and `👩‍🎤` stays as text instead of becoming an `<img>`. The cause sits in goja's regular-expression engine, not in the shim. `new RegExp(emojiReplacementRegex, "g")` (the bundle's large emoji alternation with no `u` flag) gives `["🎤"]` in goja for `"hello 👩‍🎤"`, where V8 gives `["👩‍🎤"]`. The prelude, bundle, options and helpers are identical across engines. No fix plan exists short of patching goja's regexp translation.

Goja's slowness has a second engine-level cause. A CPU profile puts about 93% of each cook in `regexp2` compiling a case-insensitive Unicode regex. The bundle builds a fresh markdown-it instance on every cook, and goja does not cache compiled patterns. Removing that entire cost would still leave about 30 ms per cook, which is over 3× v8go.

## Decision

The rules, applied verbatim:

1. **Exclude** any engine whose normalized equality is below 100% on `spec.jsonl` or below 99.9% on `generated.jsonl`, unless each miss is explained as a known shim difference with a fix plan.
   - goja: 96.86% on spec. The misses are an engine regexp bug, not a shim difference, and have no fix plan. **Excluded.**
   - v8go: 100% / 100%. Kept.
   - Node: 100% / 100%. It is the fallback only, see rule 3.
2. **Among the rest:** choose goja if its p95 per cook is at most 3× v8go's; otherwise choose v8go. Goja is excluded, so v8go is the only remaining embedded candidate. Even without the exclusion, goja's p95 (461.5 ms on spec) is about 155× v8go's (2.98 ms). **v8go.**
3. **Node sidecar** only if goja and v8go are both excluded (spec §4). v8go is not excluded, so no sidecar.

**Disgo embeds V8 through `rogchap.com/v8go` (v0.9.0 builds unchanged on darwin/arm64 with Go 1.27; the `github.com/tommie/v8go` fork was not needed).**

## Consequences

- **Binary:** cgo is required. The Disgo binary links V8's static library (prebuilt per OS/arch by v8go) and is no longer a pure-Go static binary. Cross-compiling needs a C/C++ toolchain for each target. v8go ships prebuilt libraries for darwin/linux on amd64 and arm64 only. The cgo compile prints clang `-Wvla-cxx-extension` warnings, which are harmless.
- **CI:** runners need `CGO_ENABLED=1` and a C++ toolchain (clang or gcc with libstdc++). Build caching matters because the first v8go compile is slow. The spike keeps the v8go engine behind `//go:build cgo`, so `CGO_ENABLED=0` builds still compile without it.
- **Memory:** v8go's peak RSS grew to 1185 MiB over 10,191 cooks, against 111 MiB after 196 cooks. v8go keeps every `Value` created in a context until that context closes. The production cooker must recycle its context (or isolate) every N cooks, or adopt the maintained `tommie/v8go` fork (newer V8) if that keeps memory bounded. Settle this with a soak test in the milestone that ports cooking.
- **Fidelity:** with the reference inputs (the bundle, the plugin scripts, the emoji map and the base options) and the helper contract, v8go reproduces the reference's markdown pass byte for byte on the whole corpus. The Ruby `cleanup` half still has to be ported to Go.
- **Reused later:** the same engine runs theme JS and settings migrations in M8.
