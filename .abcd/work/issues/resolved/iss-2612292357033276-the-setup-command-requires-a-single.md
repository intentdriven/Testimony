---
schema_version: 1
id: "iss-2612292357033276"
slug: "the-setup-command-requires-a-single"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/setup.js"
remedy: "Choose a supported verifier before the download and treat its failure as final. Publish only after successful verification."
resolution: "The guided download picks shasum or sha256sum before transfer and checks the selected command result. Tests confirm no transfer with neither utility and no fallback on a failed check."
impact: fix
---

The setup command requires a single checksum utility and can download the entire speech model before discovering there is no verifier.
