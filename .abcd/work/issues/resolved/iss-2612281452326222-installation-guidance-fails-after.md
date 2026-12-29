---
schema_version: 1
id: "iss-2612281452326222"
slug: "installation-guidance-fails-after"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Reliability review, 27 December 2026, item 14"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/tests/installer.sh"
remedy: "Test shell instructions in a fresh process after changing directory."
resolution: "Offline fixtures execute the printed PATH command in a new shell. They cover relative directories, spaces, apostrophes, an earlier installation and an explicit destination without a home directory. Checked by `.github/tests/installer.sh`."
impact: fix
related_intents: [itd-2612281445248811]
---

Installation guidance fails after changing directory or when another executable appears earlier on PATH. Missing home or package manager settings give unusable instructions.
