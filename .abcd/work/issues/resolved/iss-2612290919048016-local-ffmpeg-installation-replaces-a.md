---
schema_version: 1
id: "iss-2612290919048016"
slug: "local-ffmpeg-installation-replaces-a"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "Offline installer checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Resolve each media tool independently and keep an existing probe when adding the converter."
resolution: "Both macOS and Linux offline fixtures reproduce the unwanted replacement. The installer keeps the marker for an existing probe in both cases and supplies a probe alongside FFmpeg when it is absent."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

Local FFmpeg installation replaces a working ffprobe when only the converter is missing.
