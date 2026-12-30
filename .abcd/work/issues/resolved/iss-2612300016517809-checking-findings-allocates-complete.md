---
schema_version: 1
id: "iss-2612300016517809"
slug: "checking-findings-allocates-complete"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/analyze/ingest.go"
remedy: "Use the shared timeline scan to build a compact index directly. Preserve file-order diagnostics and support negative timestamps."
resolution: "Ingest streams timeline entries, retains just the lookup fields and matches reader errors. Tests cover allocation and error parity. The 4096-entry benchmark uses 1.34 MB per pass versus 2.92 MB."
impact: fix
---

Checking findings allocates complete timeline entries and payload maps, even though validation uses only a few fields and the entry order.
