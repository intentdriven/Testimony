---
schema_version: 1
id: "iss-2612300147316469"
slug: "the-request-reference-omits-paths-in"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/reference/cli.md"
remedy: "Separate read-only source inspection from user-chosen output destinations. Explain paths in session evidence before a request is shared."
resolution: "Explain read-only source checks, explicit writable destinations, and paths in recorded content. A real mapping request confirmed the selected output and retained a path in a task."
impact: fix
---

The request reference omits paths in task and evidence text and claims an explicit output can never write inside the repository.
