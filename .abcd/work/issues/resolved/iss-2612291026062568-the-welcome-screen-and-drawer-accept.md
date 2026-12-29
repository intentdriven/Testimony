---
schema_version: 1
id: "iss-2612291026062568"
slug: "the-welcome-screen-and-drawer-accept"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Responsive browser and keyboard checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/app.js"
remedy: "Share the pending state and start tracking selection before the write. Add the new sample to the library without interrupting a later selection."
resolution: "A delayed sample request disables both actions. With either the write or the library refresh held, the existing-session test keeps the newer session and its search, then finds the completed copies in the library."
impact: fix
resolved_by:
  intent: "itd-2612290948225168"
  spec: "spc-2612290949110170"
---

The welcome screen and drawer accept independent sample requests before the first copy finishes. A slow sample write can also displace a newer session and discard the timeline search.
