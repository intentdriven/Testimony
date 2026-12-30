---
schema_version: 1
id: "iss-2612300025512882"
slug: "every-element-of-a-validated-model"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "Local security and performance review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/session/answer.go"
remedy: "Keep independent capacity-limited views over the owned answer buffer using the decoder position and length for each record."
resolution: "The row-allocation regression and append-isolation checks pass. The 50000-row refusal benchmark uses 44 allocations versus 1045 after the count guard. The valid 500-finding benchmark uses 2.45 MB versus 2.63 MB."
impact: fix
---

Every element of a validated model answer gets a separate allocation even though the bounded input already owns those bytes.
