---
schema_version: 1
id: "iss-2612281530455484"
slug: "terminal-import-points-to-a-mapping-step"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 5 of .abcd/work/reviews/2026-12-28-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/shipped/itd-11-terminal-cast-import.md:49"
remedy: "none (filed automatically)"
related_intents: [itd-11, itd-3, itd-2609152113364815]
finding_ref: cfk-3c7e443043c858e0
resolution: "The scope notes for terminal import identify the separate terminal mapping intent. Existing web mapping continues to require an on-screen selector or route. The acceptance criteria for imported casts stay unchanged."
impact: internal
---

Terminal import points to a mapping step that excludes terminal anchors.

A sequencing impossibility (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/intents/shipped/itd-11-terminal-cast-import.md:49` — "Resolving cast-stream anchors to source locations; that is the codebase-mapping step (itd-3)"
- End B: `.abcd/development/intents/shipped/itd-3-codebase-mapping.md:37` — "Anchoring a finding from a terminal session on the command or output text in the timeline; a terminal finding carries no selector or route, and the timeline text keeps its escape sequences, so that is its own draft (itd-2609152113364815)."

The shipped mapper requires a selector or route. Point the import hand-off to the separate terminal mapping intent, itd-2609152113364815, so readers know which step can resolve command output.

Evidence: `.abcd/work/reviews/2026-12-28-consistency/00-summary.md`, finding 5.
