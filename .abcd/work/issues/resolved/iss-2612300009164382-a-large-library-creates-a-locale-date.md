---
schema_version: 1
id: "iss-2612300009164382"
slug: "a-large-library-creates-a-locale-date"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/ui.js"
remedy: "Reuse one short and one long date formatter per page, preserving the locale and unknown-date behavior."
resolution: "Cache two date formatters per page. A five-run local measurement of 1,000 dates fell from a median 20.18 ms to 0.71 ms. Short and long forms match the original output across four tested locales."
impact: fix
---

A large library creates a locale date formatter and a second Date for each row. The cost repeats on first render for identical date formats.
