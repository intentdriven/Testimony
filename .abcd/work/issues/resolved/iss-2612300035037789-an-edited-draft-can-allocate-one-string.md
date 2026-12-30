---
schema_version: 1
id: "iss-2612300035037789"
slug: "an-edited-draft-can-allocate-one-string"
severity: "major"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/review.go"
remedy: "Use the bounded list reader shared by model answers. Preserve duplicate, null and type checks and leave prior decisions untouched."
resolution: "The edit allocation regression and full draft review suite pass. For 150000 repeated steps the CLI refuses the edit, preserves the saved draft and uses a median 23.1 MB peak versus 32.9 MB over three trials."
impact: fix
---

An edited draft can allocate one string per supplied step before enforcing the 32-step limit. A 150000-step fixture uses over 30 MB even when rejected.
