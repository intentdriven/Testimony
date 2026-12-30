---
schema_version: 1
id: "iss-2612290912374950"
slug: "a-custom-installation-directory-hides-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Offline installer checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Check the default user-local directory for executable helpers before offering any download. Include it once in the shell advice after the selected Testimony directory."
resolution: "An offline run with an apostrophe and space in the temporary home initially misses both tools. After the change there is no bootstrap attempt. The printed export resolves Testimony, whisper-cli, ffmpeg and ffprobe from another working directory."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

A custom installation directory hides an existing user-local whisper.cpp and FFmpeg if the usual tool directory is off PATH. A noninteractive installation tries to install other helpers and leaves the original tools unreachable.
