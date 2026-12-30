---
schema_version: 1
id: "iss-2612300024084845"
slug: "the-optional-speech-installer-recommends"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Keep the verified download guide and show browser advice only after the capability check."
resolution: "Offline installer checks pass for binaries with and without browser support. The optional engine step refers to the verified model guide, and the browser tip follows a positive command check."
impact: fix
---

The optional speech installer recommends a browser command before it checks whether the installed CLI includes one.
