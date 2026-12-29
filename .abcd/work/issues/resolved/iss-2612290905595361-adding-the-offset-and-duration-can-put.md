---
schema_version: 1
id: "iss-2612290905595361"
slug: "adding-the-offset-and-duration-can-put"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local browser playback and capture checks, 29 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Account for rounding in the comparison on the session clock. Keep the original evidence and timestamps unchanged."
resolution: "The 0.07 and −0.35 second browser cases reproduce seeks to 0.49999999999999994 and 0.5 seconds. Both stop seeking at the boundary. A separate arithmetic check covers 432,018 boundaries and their preceding samples with zero misclassifications."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Adding the offset and duration can put the recording end just past the selected time. An offset of −0.35 seconds and a half-second clip cause a seek to the exact end of the file at 0.15 seconds.
