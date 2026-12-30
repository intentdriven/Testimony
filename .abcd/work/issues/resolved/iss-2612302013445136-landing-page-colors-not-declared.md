---
schema_version: 1
id: "iss-2612302013445136"
slug: "landing-page-colors-not-declared"
severity: "minor"
category: "inconsistency"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/landing-page.json"
remedy: "Add color #2445df and background #86f2f3, #ffcd8c, #0849ef, #3f68fc, #a892f7, #e86a99 to .github/landing-page.json, in that order, matching the live page so that nothing visible changes."
resolution: "Declared the accent color and the six background colors in .github/landing-page.json, with the values the live page uses."
impact: internal
resolved_by:
  commit: "9f7039a62dad5b7b54eff74fad7ff5c88fad79e1"
---

The landing page's colors are not declared in this repository. Testimony's live page uses the accent color #2445df and six background colors behind the recording, but `.github/landing-page.json` names neither, so the page depends on fallback values kept in the website's own code. A change to those fallbacks would recolor Testimony's page without a change here.
