---
schema_version: 1
id: "iss-2612290913330911"
slug: "an-existing-ffmpeg-executable-ends-the"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Offline installer checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Check for ffprobe separately when using an existing FFmpeg. Include its local directory in the same PATH line or explain when timestamps require the helper."
resolution: "An offline fixture resolves the media probe and a separate speech engine after a directory change. A second fixture with FFmpeg alone checks that the installer explains the timestamp requirement."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

An existing FFmpeg executable ends the installer check too early. An available ffprobe in a different directory stays off PATH, and the missing-helper case gives no advice about reading the recording timestamp.
