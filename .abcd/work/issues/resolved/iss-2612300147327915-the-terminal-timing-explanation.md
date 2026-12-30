---
schema_version: 1
id: "iss-2612300147327915"
slug: "the-terminal-timing-explanation"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/explanation/how-alignment-works.md"
remedy: "State how groups of output receive timestamps, including a line split across several records."
resolution: "Explain that timestamps belong to groups of terminal fragments split by newlines, time limits, or size."
impact: fix
---

The terminal timing explanation describes one timestamp per line despite the pause, span and record-size boundaries.
