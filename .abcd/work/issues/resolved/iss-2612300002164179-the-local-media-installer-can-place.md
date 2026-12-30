---
schema_version: 1
id: "iss-2612300002164179"
slug: "the-local-media-installer-can-place"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Check each optional destination before installing it. Explain the conflict and preserve other usable tools."
resolution: "Both platform branches check the target before installing optional media tools. Offline fixtures cover ffmpeg and ffprobe directories, keep working executables, and verify the guidance."
impact: fix
---

The local media installer can place ffmpeg or ffprobe inside an existing directory of the same name and announce a working tool.
