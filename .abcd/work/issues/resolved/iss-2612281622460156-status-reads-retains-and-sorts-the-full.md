---
schema_version: 1
id: "iss-2612281622460156"
slug: "status-reads-retains-and-sorts-the-full"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/status.go"
remedy: "Validate entries as a stream, keeping only the ID positions and reusing storage for common payloads."
resolution: "TestStatusAllocatesLessThanLoadingAllEvents compares against the normal reader. TestTimelineReadyMatchesFullReader checks error precedence. The production command stays below the 64 MiB comparison target on the same 155,000-event fixture."
impact: fix
resolved_by:
  intent: "itd-2612281446385526"
  spec: "spc-2612281448085519"
---

Status reads, retains and sorts the full timeline when the review queues are empty. The session summary uses over 100 MB on a 155,000-event fixture.
