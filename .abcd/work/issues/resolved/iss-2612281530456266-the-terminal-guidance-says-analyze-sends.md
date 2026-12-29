---
schema_version: 1
id: "iss-2612281530456266"
slug: "the-terminal-guidance-says-analyze-sends"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 6 of .abcd/work/reviews/2026-12-28-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/shipped/itd-11-terminal-cast-import.md:40"
remedy: "none (filed automatically)"
related_intents: [itd-11]
finding_ref: cfk-61e989e038aa1b0c
resolution: "The terminal guide and cast intent distinguish local request generation from the operator handing text to a separate analysis host. The analysis and drafting pages state the same boundary."
impact: internal
---

The terminal guidance says analyze sends the timeline to a model.

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/intents/shipped/itd-11-terminal-cast-import.md:40` — "`analyze` sends timeline text to a model"
- End B: `.abcd/development/brief/04-surfaces/06-analyze.md:4` — "the CLI never calls a model, holds no keys, and adds no network dependency."

The command emits a request. The operator decides whether and where to run it. Keep the advice to inspect or redact terminal output and identify handing the request to a host as the point when data may leave the machine.

Evidence: `.abcd/work/reviews/2026-12-28-consistency/00-summary.md`, finding 6.
