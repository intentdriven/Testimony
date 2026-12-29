---
schema_version: 1
id: "iss-2612281456362451"
slug: "an-example-generated-from-source-can"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Local change comparison against d48237e, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/cli/getting_started_test.go"
remedy: "Recognise both temporary and cached source runs and print a reusable Go invocation."
resolution: "Recognise both temporary and cached source runs and print a reusable Go invocation. Covered by `TestSampleRunFromCommandPackage`."
impact: fix
related_intents: [itd-2612281443293716]
---

An example generated from source can suggest a temporary program that disappears after the command exits.
