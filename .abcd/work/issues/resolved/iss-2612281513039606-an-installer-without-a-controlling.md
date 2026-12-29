---
schema_version: 1
id: "iss-2612281513039606"
slug: "an-installer-without-a-controlling"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Independent comparison of local changes, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/tests/installer.sh"
remedy: "Use the controlling terminal for questions and explain the default action when it is unavailable."
resolution: "The offline detached-shell fixture checks completion without a controlling terminal."
impact: fix
related_intents: [itd-2612281445248811]
---

An installer without a controlling terminal can try to prompt while reading its own script.
