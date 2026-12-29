---
id: dcn-2612281714482695
slug: a-browser-verdict-belongs-to-the-entire
date: 2026-12-28
door: two-way
risk: low
reverse: "Keep the revision check under the file lock and re-read the saved record before sending the response."
files: ["internal/webui/library.go", "internal/review/review.go", "internal/session/records.go"]
---
2026-12-28 — A browser verdict belongs to the entire displayed review. Verify its revision inside the same file lock as terminal decisions. Return the state of that write so a refresh can correct it deliberately and independent sessions never share a review lock.
