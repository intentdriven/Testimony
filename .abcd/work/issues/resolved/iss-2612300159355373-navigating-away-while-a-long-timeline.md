---
schema_version: 1
id: "iss-2612300159355373"
slug: "navigating-away-while-a-long-timeline"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Carry the browser request cancellation into line decoding. A closed request should stop before processing or sorting any more evidence."
resolution: "Carry cancellation into timeline decoding. Interrupted reads of 24,000 synthetic rows use 30 ms median process CPU against 150 ms, and the server still answers the next request."
impact: fix
---

Navigating away while a long timeline loads cancels the tab request, but the local server decodes the entire file before noticing. The interrupted read of a synthetic 24,000-row session still consumes 150 ms of CPU.
