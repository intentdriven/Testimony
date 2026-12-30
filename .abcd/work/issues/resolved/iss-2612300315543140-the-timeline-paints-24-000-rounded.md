---
schema_version: 1
id: "iss-2612300315543140"
slug: "the-timeline-paints-24-000-rounded"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/webui/assets/timeline.js"
remedy: "Skip speech marks already covered in the same device pixel while retaining longer and separate spans. Verify that search and selection still include every entry."
resolution: "The browser skips marks already covered in the same device pixel. The import regression catches 4,000 duplicate spans before the fix and retains longer spans, separate spans, and search results after it. On 24,000 sequential synthetic utterances over 566 device pixels, marks fall from 24,000 to 555 and median repaint time over nine samples falls from 20.4 to 2.5 ms. At double pixel density three groups with extensions retain identical horizontal coverage with six marks. All 60 sparse utterances paint at 1.25 times density."
impact: fix
---

The timeline paints 24,000 rounded speech spans on a 566-pixel track during each appearance change. A synthetic sequence of 24,000 short utterances takes a median 20.4 ms per repaint over nine local samples.
