---
schema_version: 1
id: "iss-2612281530448117"
slug: "the-command-tables-require-a-session"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 3 of .abcd/work/reviews/2026-12-28-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/04-report.md:13"
remedy: "none (filed automatically)"
related_intents: [itd-12, itd-2612281445272390]
finding_ref: cfk-f5e20a9e9a1f0354
resolution: "The six command tables agree with resolveSession. Each allows omission when the current directory holds a Testimony manifest. The CLI reference also covers status and review."
impact: internal
resolved_by:
  intent: "itd-2612281445272390"
  spec: "spc-2612281448034235"
---

The command tables require a session flag even inside a session.

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/04-surfaces/04-report.md:13` — "| `-session` | (required) | session directory |"
- End B: `.abcd/development/intents/shipped/itd-12-session-dir-inference.md:30` — "When `-session` is omitted, each command checks whether the current working directory itself looks like a session directory (holds a `manifest.json`) and uses it if so."

The shipped inference rule lets Alice run report from a directory containing manifest.json. Update the flag tables for report, merge, transcribe and analyze to show when the flag is optional and that an explicit directory wins.

Evidence: `.abcd/work/reviews/2026-12-28-consistency/00-summary.md`, finding 3.
