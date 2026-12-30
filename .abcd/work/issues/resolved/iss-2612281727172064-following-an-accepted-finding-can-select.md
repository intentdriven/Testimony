---
schema_version: 1
id: "iss-2612281727172064"
slug: "following-an-accepted-finding-can-select"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Reliability and performance checks on the integrated CLI, 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/library.go"
remedy: "Present the same visible speech, quote and evidence IDs as analysis uses. Keep the saved evidence and verdict revision intact."
resolution: "TestBrowserFollowsTheAcceptedQuote checks opening, saving and preserving the original files. A desktop browser reproduces the wrong 100-row page and selects the marked quote on the correct 25-row page after the fix."
impact: fix
resolved_by:
  intent: "itd-2612281446379396"
  spec: "spc-2612281448080445"
---

Following an accepted finding can select the wrong page when a transcript contains a tab or its citation contains invisible characters. The browser compares a different spelling from the analysis request.
