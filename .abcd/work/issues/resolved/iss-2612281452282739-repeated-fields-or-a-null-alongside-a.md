---
schema_version: 1
id: "iss-2612281452282739"
slug: "repeated-fields-or-a-null-alongside-a"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 5"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/drafttests/review_test.go"
remedy: "Refuse repeated or null replacement fields as a single invalid edit."
resolution: "The entire edit fails and the existing decision history remains intact. Checked by `TestEditRejectsNullAlongsideValidChanges`, `TestEditRejectsRepeatedFields`."
impact: fix
related_intents: [itd-2612281445295177]
---

Repeated fields or a null alongside a valid change silently discard part of a submitted edit.
