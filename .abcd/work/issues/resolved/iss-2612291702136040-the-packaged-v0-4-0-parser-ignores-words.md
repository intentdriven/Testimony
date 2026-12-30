---
schema_version: 1
id: "iss-2612291702136040"
slug: "the-packaged-v0-4-0-parser-ignores-words"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "CLI help and installer review, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "README.md"
remedy: "Show a safe packaged command and runtime capability check beside the click examples. Keep help probes read-only."
resolution: "The guides check --help first and identify demo as the clicks-only choice on v0.4.0. The installer suggests commands listed by the installed binary. The existing v0.4.0 binary is unchanged."
impact: fix
resolved_by:
  intent: "itd-2612281445272390"
  spec: "spc-2612281448034235"
---

The packaged v0.4.0 parser ignores words after record. Using a source-only clicks command with that binary can start microphone capture.
