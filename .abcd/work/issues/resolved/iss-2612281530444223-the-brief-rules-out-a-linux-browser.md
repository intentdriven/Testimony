---
schema_version: 1
id: "iss-2612281530444223"
slug: "the-brief-rules-out-a-linux-browser"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 2 of .abcd/work/reviews/2026-12-28-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/02-scope.md:45"
remedy: "none (filed automatically)"
finding_ref: cfk-9e94cc36d08419dc
related_intents: [itd-2612281446367122]
resolution: "The scope, platform and phase pages describe the local browser on both systems. Managed microphone and screen capture require macOS. The command dispatcher and embedded browser are shared."
impact: internal
resolved_by:
  intent: "itd-2612281446367122"
  spec: "spc-2612281448061205"
---

The brief rules out a Linux browser interface that the platform page includes.

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/01-product/02-scope.md:45` — "Linux stays CLI-only either way."
- End B: `.abcd/development/brief/02-constraints/01-platform.md:6` — "**macOS and Linux** both build the same CLI with its embedded `ui` command. Browser recording depends on microphone access and AudioWorklet."

Someone choosing a capture method on Linux gets different answers. Distinguish the embedded browser interface on both platforms from managed microphone and screen capture through record on macOS. Carry that distinction into the brief index and phase table.

Evidence: `.abcd/work/reviews/2026-12-28-consistency/00-summary.md`, finding 2.
