---
schema_version: 1
id: "iss-2612292357043959"
slug: "the-readme-sample-instructions-rely-on-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "README.md"
remedy: "Reuse the terminal and search the library for the unique identifier printed by sample."
resolution: "The README reuses the current terminal and the printed open command and session identifier. Two consecutive sample invocations produced distinct IDs and working report and audio paths."
impact: fix
---

The README sample instructions rely on a new terminal knowing an earlier temporary PATH change. Identical sample titles are also ambiguous in a populated library.
