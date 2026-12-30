---
schema_version: 1
id: "iss-2612290919476560"
slug: "an-independent-chromium-based-browser"
severity: "minor"
category: "observation"
source: "impl-review"
found_during: "Independent browser playback checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
remedy: "Measure process start and the first local request separately from media events. Preserve the recorded timeouts until a controlled comparison explains the browser startup delay."
---

An independent Chromium-based browser launch reaches the 50-second process limit before requesting the local page. A separate software-rendering diagnostic also records no page request. These sessions provide no playback result.
