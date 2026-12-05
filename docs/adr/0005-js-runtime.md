# 5. JS runtime for PrettyText: v8go with isolate recycling

Date: 2026-12-05

## Status

Accepted on one condition: with the isolate and context recycled every N cooks, steady-state RSS stays at or below 300 MiB over a soak of at least 100k cooks.

**Measured: the condition is met.** With N = 1000, steady-state RSS was 247 MiB over 100,000 cooks. See Memory below.

## Context

Disgo cooks posts with the reference PrettyText bundle rather than a Go rewrite of markdown-it and its Discourse extensions. Spec §4 allows a permanent Node sidecar only if both embedded candidates (goja and v8go) fail. The M0b spike (`spike/cook/`, see its README) ran the bundle in each candidate over the Task 6 cooking corpus.

The spike sets each engine up the way `PrettyText.create_es6_context` does at the pinned commit, in the same order:

1. `window = globalThis; window.devicePixelRatio = 2`, a `console` shim and `__PRETTY_TEXT = true`.
2. `__Ruby.<method>` for every `PrettyText::Helpers` method, attached before the bundle runs. The helpers replay the entry's recorded `helper_calls`. An unrecorded call is an error and counts as a fidelity miss.
3. The precompiled core bundle.
4. `__PrettyText.setUnicode(Emoji.unicode_replacements_json)`, right after the bundle (`pretty_text.rb:102-103`).
5. Each plugin's `discourse-markdown` script, transpiled by `AssetProcessor`, then the vendored core and plugin pretty-text files (moment, moment-timezone, markdown-it-footnote).
6. Each cook calls `__PrettyText.cook(raw, opt_input)`, with `opt_input` built the way `PrettyText.markdown` builds it from the cook opts.

`spike/cook/fetch-bundle.sh` copies these inputs out of the oracle, using new `disgo-oracle` endpoints: `emoji-unicode`, `pretty-text-extras` and `cook-options`.

The corpus holds `PrettyText.cook` output. That is the JS markdown pass followed by the Ruby `PrettyText.cleanup`. The spike sends each engine's markdown output through the reference's own cleanup (`POST /disgo-oracle/cleanup`, outside the timed section) before comparing with `htmlnorm.Diff`. Scoring therefore needs the oracle running, and the reference is reset to the `basic` fixture first. A reference error matches when the engine also errors.

Each engine runs in a fresh subprocess, so its peak RSS is its own. Test machine: macOS arm64 (Apple M3 Max), Go 1.27.4, Node 24.22.1.

## Results

`spike/cook/results.json` was produced by this command (its `command` field):

`cookspike -engines goja,v8go,node -corpus cook/corpus/spec.jsonl,cook/corpus/generated.jsonl,cook/corpus/probes.jsonl -sample 1000 -sample-engines goja -seed 1 -recycle 1000 -out spike/cook/results.json`

The cookspike binary is built with `-tags v8go`; see `make spike-cook`. `-recycle` affects v8go only.

| Engine | spec.jsonl (191) | generated.jsonl | probes (5) | p50 / p95 per cook (spec) | p50 / p95 per cook (generated) | Peak RSS | Init |
|---|---|---|---|---|---|---|---|
| goja (`github.com/dop251/goja`) | 185/191 = **96.86%** | 855/1000 = **85.5%**, **sampled 1000/10000 (seed 1)** | 5/5 | 225.9 / 451.5 ms | 454.8 / 479.7 ms | 87 MiB | 126 ms |
| v8go (`rogchap.com/v8go` v0.9.0, V8 11.1), recycle 1000 | 191/191 = **100%** | 10000/10000 = **100%** | 5/5 | 0.72 / 2.57 ms | 0.87 / 1.83 ms | 273 MiB | 42 ms |
| Node sidecar (`node-host.mjs`) | 191/191 = 100% | 10000/10000 = 100% | 5/5 | 0.80 / 1.98 ms | 0.92 / 1.41 ms | 384 MiB (Go + node) | 83 ms |

How to read the table:

- Equality is normalized, and every normalized-equal output was also **byte-exact after the reference cleanup**.
- No engine made an unrecorded helper call.
- The one expected probe error (`markdown_it_rules: ["nonexistent"]`) was raised by every engine.
- v8go's p95 includes its 10 recycles (re-init p50 39.2 ms).
- Re-run on 2026-12-05 in the M0b final fix, after `generated.jsonl` was re-recorded with a non-ASCII generator branch (ZWJ emoji, CJK, RTL; 3676 of 10000 entries). v8go and Node stay at 100%. Goja's generated sample fell from 100% to 85.5%: every recorded miss contains a ZWJ sequence, the same regexp cause as its spec misses below. The memory soak below predates the re-record.

The user stopped goja's full run over `generated.jsonl` partway, because of its speed: at a p95 of about 450 ms per cook, 10,000 entries take over an hour. Its generated figures therefore come from a fixed 1000-entry sample (seed 1). results.json marks the sample on that result and in goja's note. Goja's spec result (185/191) already excludes it under the rules below, unless its misses are shim differences, and they are not. v8go and Node ran every corpus in full.

**Coverage limit.** The corpus contains no poll, spoiler, math, footnote, local-dates, checklist, details or chat input. The plugin markdown scripts are loaded but not exercised. Their parity is deferred to M3/M9.

### Goja's misses

All six spec misses are ZWJ emoji sequences: `👱🏿‍♀️`, `👩‍🎤`, `👩🏾‍🎓`, `🤷‍♀️`, `❤️‍🔥` and `🐦‍🔥`.

- Example: `❤️‍🔥` cooks to `:heart:` instead of `:heart_on_fire:`, and `👩‍🎤` stays as text instead of becoming an `<img>`.
- Cause: goja's regular-expression engine, not the shim. For `"hello 👩‍🎤"`, `new RegExp(emojiReplacementRegex, "g")` (the bundle's large emoji alternation, with no `u` flag) matches `["🎤"]` in goja and `["👩‍🎤"]` in V8. The scripts, options and helpers are identical across engines.
- No fix plan exists short of patching goja's regexp translation.

A CPU profile also explains goja's speed. About 93% of each cook is spent in `regexp2` compiling a case-insensitive Unicode regex: the bundle builds a fresh markdown-it on every cook, and goja does not cache compiled patterns. Even with that cost removed entirely, about 30 ms per cook would remain, more than 3× v8go.

## Decision

The rules, applied verbatim:

1. **Exclude** any engine whose normalized equality is below 100% on `spec.jsonl` or below 99.9% on `generated.jsonl`, unless each miss is explained as a known shim difference with a fix plan.
   - **goja:** 96.86% on spec. The misses are an engine regexp bug, not a shim difference, and have no fix plan. **Excluded.**
   - **v8go:** 100% / 100%. Kept.
   - **Node:** 100% / 100%, but it is the fallback only (rule 3).
2. **Among the rest:** choose goja if its p95 per cook is at most 3× v8go's; otherwise choose v8go.
   - Goja is excluded, so v8go is the only embedded candidate left.
   - Even without the exclusion, goja's p95 (450.5 ms) is about 170× v8go's (2.67 ms).
   - **Result: v8go.**
3. **Node sidecar** only if goja and v8go are both excluded (spec §4). v8go is not excluded, so no sidecar.

**Disgo embeds V8 through `rogchap.com/v8go`.** Version 0.9.0 builds unchanged on darwin/arm64 with Go 1.27, so the `github.com/tommie/v8go` fork was not needed. The decision stands on the memory condition in Status. The production cooker recycles its isolate and context every N ≤ 1000 cooks.

## Memory

v8go keeps every `Value` created in a context alive until that context closes. Without recycling, peak RSS grew to 1185 MiB over 10,191 cooks and was still rising; the earlier run measured 111 MiB after 196 cooks. The reference does its own memory hygiene with mini_racer's `ensure_gc_after_idle` and `low_memory_notification` (`pretty_text.rb:61,123`). v8go 0.9.0 exposes neither, so disposing and re-creating the isolate and context is the only lever available. `-recycle N` does this inside the cook that hits the limit, so the measured latency includes it.

The soak cooks `generated.jsonl` in a loop for 100,000 cooks and samples the process RSS every 5000 cooks. Results are in `spike/cook/soak-v8go-recycle*.json`:

| Recycle every | Steady-state RSS (max of second half) | Peak RSS | RSS series (MiB, every 5k) | Recycles | Re-init p50 / max | p50 / p95 / p99 / max per cook |
|---|---|---|---|---|---|---|
| 1000 | **247 MiB** | 262 MiB | 239 238 240 242 240 243 243 242 242 242 244 244 243 244 241 246 243 243 244 242 | 99 | 39.2 / 49.9 ms | 0.84 / 1.65 / 2.93 / 70.0 ms |
| 250 | **181 MiB** | 188 MiB | 180 175 177 176 178 176 177 178 177 176 177 177 178 177 178 180 174 175 175 175 | 399 | 38.7 / 54.1 ms | 1.00 / 2.25 / 7.90 / 81.8 ms |

- **Condition (≤ 300 MiB steady state over ≥ 100k cooks):** met at N = 1000 (247 MiB) and at N = 250 (181 MiB). RSS is flat, with no upward trend across the run.
- **Recycle cost:** about 39 ms per re-init (bundle, plugin scripts and setUnicode re-evaluated), once every N cooks. Amortized, that is 0.04 ms per cook at N = 1000 and 0.16 ms at N = 250. The re-init shows up only in the tail: max about 70–80 ms, and p99 rises as N shrinks.
- **Pool floor for concurrent cooking:**
  - The soak process measured 54 MiB before init, which includes the loaded 10k-entry corpus.
  - A fresh isolate with the bundle loaded adds about 25 MiB (82 MiB after init).
  - With recycling, one working isolate grows to at most about 190 MiB at N = 1000, or about 125 MiB at N = 250.
  - A pool of k isolates therefore needs roughly base + k × (125–190) MiB. For example, k = 2 at N = 250 is about 300 MiB.
  - On a small VPS, pick a small pool and N ≈ 250. Cooking is about 1 ms per post, so one or two isolates serve a lot of traffic.

## Consequences

- **Binary:** cgo is required. The binary links V8's prebuilt static library and is no longer a pure-Go static binary.
  - Measured on the spike binary (unstripped, darwin/arm64): 27.3 MB without `-tags v8go`, 64.4 MB with it, about **+37 MB**.
  - v8go ships prebuilt V8 for darwin and linux on amd64 and arm64 only. Cross-compiling needs a C/C++ toolchain for each target.
  - The cgo compile prints harmless clang `-Wvla-cxx-extension` warnings.
- **Build tag:** the v8go engine is behind `//go:build v8go`, so plain `go build/vet/test ./...` does not compile V8. Use `go test -tags v8go ./spike/...` and `make spike-cook`. The production cooker will decide whether to keep the tag (a pure-Go dev build) or make V8 the default.
- **CI:** jobs that build the cooker need `CGO_ENABLED=1`, a C++ toolchain (clang, or gcc with libstdc++), `-tags v8go`, and a build cache, because the first v8go compile is slow.
- **Memory:** the cooker must recycle its isolate every N ≤ 1000 cooks. Size the pool by the floor above.
- **Fidelity:** given the reference inputs and the helper contract, v8go reproduces the reference markdown pass byte for byte on the whole corpus after the reference cleanup. The plugin markdown features were not exercised (see Coverage limit).
- **Cleanup still has to be ported to Go.** `PrettyText.cleanup` (`pretty_text.rb:724-739`) parses the markdown HTML with `Nokogiri::HTML5.fragment`, then runs, in order:
  1. `add_rel_attributes_to_user_content`: `rel=noopener` for `target=_blank`, and `noopener nofollow ugc` for external hosts. It honours `add_rel_nofollow_to_user_content`, `exclude_rel_nofollow_domains` and `omit_nofollow`.
  2. `strip_hidden_unicode_bidirectional_characters`: bidi characters inside `code`/`pre` become a `span.bidi-warning` with an I18n title.
  3. `sanitize_hotlinked_media`: applies when `block_hotlinked_media` is on.
  4. `add_video_placeholder_image`.
  5. `add_mentions` / `lookup_mentions`, when `enable_mentions` is on. It runs a DB lookup of users and groups, and `PrettyText::Helpers.format_username`.
  6. A Loofah scrub that removes `script` elements, run over the Nokogiri HTML5 re-serialization (`Loofah.html5_fragment(doc.to_html)...to_html`).

  To stay byte-exact, the Go port must reproduce Nokogiri/Loofah HTML5 serialization (attribute quoting, entity escaping, void elements), not just the DOM edits. Until it lands, any parity run of engine output depends on the oracle's cleanup endpoint.
- **Reused later:** the same engine runs theme JS and settings migrations in M8.
