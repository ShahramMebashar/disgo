# Governance

- **Contributions:** DCO sign-off on every commit; no CLA, to keep contributing easy under GPLv2.
- **Model:** maintainer-led at first.
- **Decisions:** significant decisions are recorded as ADRs in `docs/adr/`. Maintainers accept or reject ADRs after public discussion.
- **Maintainers:** new maintainers are added by consensus of the existing maintainers, based on sustained, quality contributions.
- **Parallel contribution:**
  - Each milestone is split into area tickets, for example "port `TopicsController#show` + serializer + specs".
  - Each ticket names its reference files and its proof (specs plus the corpus slice).
  - Contributors pick tickets independently, and the harness tells them when they are done.
- **Releases:** a `v0.N` tag per milestone; after 1.0, semver with a monthly patch cadence.
