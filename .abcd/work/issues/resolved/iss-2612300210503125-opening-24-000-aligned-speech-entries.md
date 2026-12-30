---
schema_version: 1
id: "iss-2612300210503125"
slug: "opening-24-000-aligned-speech-entries"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Release undisplayed payload fields as each time-checked entry is read. Preserve source and time validation, detailed model requests, and the original evidence."
resolution: "Filter payloads after time validation as each row arrives. Twelve matched 24,000-row runs show 141.3 to 47.0 MiB peak memory and 143.5 to 149.5 ms elapsed. The full request, reports, and ZIPs match the originals."
impact: fix
---

Opening 24,000 aligned speech entries retains every word timestamp and metadata object until the timeline is sorted. A synthetic 8.3 MB timeline uses 141 MiB of peak process memory although the player consumes none of these word arrays.
