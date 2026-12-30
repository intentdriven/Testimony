---
schema_version: 1
id: "iss-2612291502376930"
slug: "a-longer-in-place-rewrite-of-a-test"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/export.go"
remedy: "Verify the original prefix when a review file grows during transfer. Permit genuine appended decisions and abort a replacement rather than issuing a corrupt archive."
resolution: "A transfer checks the actual prefix bytes against the digest from the review lock. Ordinary later appends keep the original section, and changed prefixes abort the transfer."
impact: fix
resolved_by:
  intent: "itd-2612291348207288"
  spec: "spc-2612291348204785"
---

A longer in-place rewrite of a test review file can look like an appended verdict. The ZIP then contains the wrong first bytes and silently drops the rest.
