---
schema_version: 1
id: "iss-2612300147329716"
slug: "the-session-file-reference-requires"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/reference/session-directory.md"
remedy: "Distinguish the output of transcription from accepted imports, including which utterances can anchor findings."
resolution: "Describe missing IDs and text, including untrimmed and empty imported content. Verified with a CLI merge of minimal records."
impact: fix
---

The session file reference requires generated IDs and trimmed text for imported speech. The merge reader accepts omitted fields and preserves text.
