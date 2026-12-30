---
schema_version: 1
id: "iss-2612291428243189"
slug: "timeline-search-rebuilds-and-lowercases"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Review of local onboarding, playback and evidence, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Keep only a bounded, session-local cache for repeated searches and retain the existing narrowing and paging rules."
resolution: "Repeated queries reuse a bounded index on the open timeline. Tests cover refinement, replacement, source changes and clearing a search."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Timeline search rebuilds and lowercases the same display text on each refinement and deletion. Twelve edits take 43 ms in a synthetic session with about 20,000 events.
