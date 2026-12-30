---
schema_version: 1
id: "iss-2612300051558201"
slug: "both-cli-launch-checks-append-an-api"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/testimony/ui_test.go"
remedy: "Exercise the real launch contract, including locked access and one successful automatic exchange. Keep credentials out of test diagnostics."
resolution: "The CLI test opens the public page, checks the unauthorised and authorised API, and exchanges the automatic browser link exactly once. Both launch modes and the independent exchange test pass."
impact: internal
---

Both CLI launch checks append an API path inside the private fragment and request the public shell. The opener check also expects the reusable terminal link instead of the single use handoff.
