# Purpose

Testimony pairs a participant's words with clicks or terminal output on a
shared clock. A recording can be audio only. A transcript can stand alone
when there is no event stream. The operator can review findings, draft
regression tests and [map confirmed web findings to code](04-analysis.md).
Screen capture is optional. The name refers to the first-person account
that supports a finding.

## Operating modes

- **Mode A** covers tests of our own applications. The participant works
  through a task while thinking aloud. The reviewer can trace each finding
  to a quotation and the evidence around it. A selector or route connects
  a web finding to an area of the application.
- **Mode B** is the separate [reference capture intent](../../intents/planned/itd-4-reference-capture.md).
  The tagged library, keyframe links and preference rubric lie outside
  the current analysis workflow.

## Method grounding

The capture method is the concurrent think-aloud protocol, the standard
verbalisation technique in usability research (Ericsson & Simon's *Protocol
Analysis*; Nielsen's usability engineering tradition). What is new is not the
method but the analysis economics: transcription and first-pass coding —
historically the expensive part — are automated, while the human retains the
final judgement.

This is an active research frontier. Relevant evidence as of mid-2026:

- A CHI 2026 randomised controlled trial compares an agentic audio moderator
  against a human moderator in think-aloud usability testing
  ([ACM DL](https://dl.acm.org/doi/10.1145/3772318.3791653)).
- An IUI 2025 preliminary study examines LLMs for usability-testing analysis
  ([ACM DL](https://dl.acm.org/doi/10.1145/3708557.3716341)); related work
  compares human and AI usability evaluators
  ([Springer](https://link.springer.com/chapter/10.1007/978-3-032-30044-7_9))
  and explores LLM-simulated usability testing (UXAgent,
  [CHI 2025](https://dlnext.acm.org/doi/10.1145/3706599.3719729)).
- In industry, LLM analysis of interaction event streams is in production use
  — e.g. Decipher AI summarises rrweb session recordings with LLMs
  ([write-up](https://getdecipher.com/blog/generating-rrwb-session-summaries)).

The consistent finding: LLMs are effective *first-pass* coders of think-aloud
data but both miss and occasionally invent problems. **Design stance:
AI-as-second-coder.** Every AI-generated finding carries `status: unverified`
until a human confirms or rejects it, and the verification decision is
retained — which also yields precision/recall proxies over time. Validity
limits and the ethics posture are constraints, not commentary: see
[`../02-constraints/04-ethics.md`](../02-constraints/04-ethics.md).
