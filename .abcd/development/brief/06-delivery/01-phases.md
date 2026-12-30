# Phases

| Phase | Deliverable | Status |
|---|---|---|
| 0 — manual pilot | One self-recorded session; sync quality and join window validated by hand before tooling | Done |
| 1 — the CLI | Capture, transcription, alignment and reporting in one binary | Available through `record`, `demo`, `import`, `transcribe`, `merge` and `report` |
| 2 — analysis layer | [Findings and human review](../01-product/04-analysis.md) | `analyze` emits the whole timeline as one request. `review` records verdicts and `draft-tests` uses confirmed Mode A findings. |
| 3 — codebase mapping | [Source references and issue drafts](../01-product/04-analysis.md#codebase-mapping) | `map` accepts confirmed Mode A findings with a selector or route. `review -kind refs` records decisions and `map -render` produces issue drafts. Mapping by terminal output remains outside this scope. |
| 4 — Mode B | Keyframe extraction + multimodal identification; pattern-library format; optional rrweb browser extension | Not started |
| 5 — participant-ready | Consent templates, pseudonymisation, retention automation; moderated-session support (diarisation on) | Not started |

The [platforms](../02-constraints/01-platform.md) share the CLI and its
local browser interface. Managed recording through `record` requires macOS.
Standalone native macOS and iOS clients sit outside these phases.
