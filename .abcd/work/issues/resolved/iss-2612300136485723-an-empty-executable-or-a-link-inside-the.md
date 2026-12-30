---
schema_version: 1
id: "iss-2612300136485723"
slug: "an-empty-executable-or-a-link-inside-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Check the extracted member before staging and give an archive-specific error for a missing, linked, or empty file."
resolution: "Require successful extraction of a non-empty regular file before creating the installation folder. Fixtures include a link to a real file in the download directory, an empty executable, and an absent executable."
impact: fix
---

An empty executable or a link inside the release archive reaches the staging step and creates the destination. The resulting error blames permissions or the version.
