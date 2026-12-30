---
schema_version: 1
id: "iss-2612290916403572"
slug: "a-minimal-shell-missing-mktemp-tr-or"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "Offline installer checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "install.sh"
remedy: "Check required utilities before platform discovery and network steps. Defer path formatting when a formatting utility is unavailable."
resolution: "The offline tests remove each utility from the test search path in turn and use a two-line directory name. No premature fetch occurs. With neither downloader the source command is present and no download is announced."
impact: fix
resolved_by:
  intent: "itd-2612281445248811"
  spec: "spc-2612281448023186"
---

A minimal shell missing mktemp, tr or uname produces a tool error or an empty platform diagnosis. Without a downloader the installer announces a download and omits the source option.
