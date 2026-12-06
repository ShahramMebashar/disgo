# Bulk volume data (Spec §8)

Large, deterministic test data for benchmarks and M1+ read endpoints, built with
Discourse's own bulk-import tooling. Test-only.

## Use

```bash
oracle/bin/volume small --seed 1 --users 200 --topics 1000 --posts 10000
oracle/bin/volume --verify small --seed 1 --users 200 --topics 1000 --posts 10000   # build twice, compare
```

The result is template database `disgo_vol_<name>`. Oracle corpus cases, Playwright specs and
`bench/endpoints.yaml` select it as fixture `vol_<name>` (`oracle/harness.TemplateFor`). M1 read
endpoints (topic lists, topic pages) bench against `vol_small`. A volume is not checked in: rebuild
it with the same flags (the stale-template error names the command).

## What `oracle/bin/volume` does

1. Stops the reference and recreates `disgo_ref` from `disgo_snapshot`.
2. Runs `oracle/discourse/bulk/disgo_volume.rb` in a one-off container of the reference image. It
   subclasses `BulkImport::Base` (`script/bulk_import/base.rb` at the pinned commit) and writes, with
   `COPY`: users and emails, categories (`topics/200`, 5 to 50), topics, posts, likes (about one per
   four posts, never by the author) and PMs (`topics/100`, 1 to 3 posts between two users). Events are
   one simulated minute apart starting 2024-01-01 UTC; replies go to an earlier topic, and some reply
   to an earlier post. The importer raises if any table's row delta differs from the plan, because
   base.rb logs and swallows `COPY` errors.
3. Runs `rake import:ensure_consistency` (post timings and replies, topic users and views, user
   actions/options/profiles/stats, counters, category definition topics).
4. Starts the reference, resets it, seeds `fixtures/_baseline.yaml` (bundled plugins off,
   `has_login_hint` off, empty `global_notice`; without it `/` routes to `finish_installation#index`)
   and calls `POST /disgo-oracle/refresh-derived` (`TopTopic.refresh!`,
   `CategoryFeaturedTopic.feature_topics`, `Category.update_stats`), the derived data the scheduled
   jobs would have computed.
5. Copies `disgo_ref` into `disgo_vol_<name>`, restarts the reference and runs Disgo's migrations
   on the template (framework tables).
6. Prints a fingerprint: row counts and md5 of topic titles, post raws and cooked HTML in id order.

The image enables the `generic_import` gem group (base.rb needs `redcarpet`).

## Cooking

base.rb's `pre_cook` renders markdown with Redcarpet, which is not Discourse's pipeline, and leaves
`baked_version` NULL so the reference would re-bake the posts in the background later. The generator
overrides `pre_cook` with `PrettyText.cook`, the engine `Post#cook` uses, and writes
`baked_version = Post::BAKED_VERSION`. It also skips base.rb's `process_raw`, which rewrites foreign
BBCode (`[quote="x"]` becomes `[QUOTE=x]`, which Discourse does not parse) and escapes HTML; the
generated raws are already Discourse markdown.

`PrettyText.cook` costs about 15 ms per post here, so cooking 1M distinct posts would take about 4 hours,
and `rake posts:rebake` is slower still. Post bodies are therefore drawn from a pool of `--raw-pool`
(default 5000) distinct seeded raws, and each is cooked once. Not run: `CookedPostProcessor` (oneboxes,
image sizing), which needs the network and uploads. The generated markdown covers headings, lists,
quotes (markdown and BBCode), fenced code, tables, links, autolinks, mentions, category hashtags,
emoji, inline HTML and non-ASCII text (ZWJ emoji, CJK, RTL).

## Determinism

Everything comes from one `Random.new(seed)`, timestamps are fixed, and ids come from the snapshot's
sequences, so the same seed and sizes on the same snapshot give the same rows. `--verify` builds the
volume twice and fails unless the fingerprints match. Run on 2026-12-05:

| Volume | Flags | Import | ensure_consistency | Total | Rows imported | Template size |
|---|---|---|---|---|---|---|
| `small` | `--seed 1 --users 200 --topics 1000 --posts 10000` | 79 s / 80 s | 4 s / 4 s | 100 s / 99 s | 200 users, 5 categories, 1010 topics (10 PMs), 10,024 posts, 2494 likes | 71 MB |
| `medium` (timing only) | `--seed 1 --users 2000 --topics 10000 --posts 100000` | 106 s | 12 s | 136 s | 100,205 posts, 25,036 likes | 363 MB |
| `1m` (timing only, dropped) | `--seed 1 --users 20000 --topics 100000 --posts 1000000` | 152 s | 107 s | 285 s | 1,001,982 posts, 101,000 topics, 250,473 likes | 3364 MB |

`small` was built twice with `--verify` (the two numbers per cell); both builds printed the same
fingerprint:

```
users=200 categories=9 topics=1021 posts=10036 likes=2494 titles=b1d8577a2778aea8fbb083318a09e4fd raw=f71e7b5a06ec690967cedba804d58daf cooked=7d858968ba81d7aa0cb0a540e11ef96f
```

(Totals include the snapshot's own rows and the category definition topics `ensure_consistency` creates.)
Most of the import time for `small` is cooking the 5000-raw pool. Rows without new cooking go in at
about 5000 posts/s, so a 1M-post volume takes under 5 minutes on an Apple-silicon laptop (Docker
Desktop, 14 CPUs).
