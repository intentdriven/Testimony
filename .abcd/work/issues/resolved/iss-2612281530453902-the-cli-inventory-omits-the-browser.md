---
schema_version: 1
id: "iss-2612281530453902"
slug: "the-cli-inventory-omits-the-browser"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 7 of .abcd/work/reviews/2026-12-28-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/05-internals/01-packages.md:7"
remedy: "none (filed automatically)"
finding_ref: cfk-b33373bb5b0b43c8
related_intents: [itd-2612281446385526]
resolution: "The package inventory includes ui, sample, status and map. The verification guide and the current command dispatcher agree."
impact: internal
resolved_by:
  intent: "itd-2612281446385526"
  spec: "spc-2612281448085519"
---

The CLI inventory omits the browser command used by the verification guide.

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/05-internals/01-packages.md:7` — "`flag.FlagSet` per subcommand (`demo`, `record`, `transcribe`, `import`, `merge`, `report`, `analyze`, `draft-tests`, `review`, `version`, `help`)"
- End B: `.abcd/development/brief/06-delivery/02-verification.md:76` — "For a live check, run `go run ./cmd/testimony ui -out "$library" -model "$model"`"

The verification guide runs ui through the same entry point. Reconcile the package map and command index with the available commands. The package list also omits map, and the index leaves out the draft-tests page.

Evidence: `.abcd/work/reviews/2026-12-28-consistency/00-summary.md`, finding 7.
