---
schema_version: 1
id: "iss-2612300226502593"
slug: "the-abcd-release-preview-cannot-derive"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/shipped"
remedy: "Classify each original capability against the command contracts and release history. Identify the default directory change explicitly and verify the dry run without cutting a release."
resolution: "Use abcd to add the eight absent impact fields to the original shipped records. Seven describe added capabilities and one covers a changed default directory. The original content is unchanged and the record lint passes."
impact: internal
---

The abcd release preview cannot derive the change list. Eight shipped intent records have no product impact and the preview refuses them as unlabelled.
