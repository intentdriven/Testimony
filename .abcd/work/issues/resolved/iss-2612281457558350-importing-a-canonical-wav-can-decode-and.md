---
schema_version: 1
id: "iss-2612281457558350"
slug: "importing-a-canonical-wav-can-decode-and"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Installation and local interface review, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets"
remedy: "Check the header and import the native representation directly."
resolution: "The documented 30-minute fixture reduces median save time from 1,888 to 160 ms and checks the reimported bytes."
impact: fix
related_intents: [itd-2612281446377500]
---

Importing a canonical WAV can decode and copy the entire recording a second time.
