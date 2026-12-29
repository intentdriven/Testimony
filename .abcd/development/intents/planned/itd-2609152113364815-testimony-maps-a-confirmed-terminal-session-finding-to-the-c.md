---
id: itd-2609152113364815
slug: testimony-maps-a-confirmed-terminal-session-finding-to-the-c
spec_id: spc-2612281448099510
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-3, itd-11]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281530455484]
---

# Testimony maps a confirmed terminal-session finding to the command that produced it

## Press Release

> Alice can trace a confirmed terminal finding to visible command output, inspect a proposed source reference and reject guesses. “I can check which command produced the message without opening the original recording,” says Alice.

## Why This Matters

Split from itd-3 (codebase mapping) during its planning interview on 2026-09-15. Web findings carry a selector or route anchor; a terminal finding carries neither, so the mapping step for terminal sessions is a different problem and is recorded on its own rather than deferred silently inside itd-3.

## Mechanism

An explicit citation of a terminal output event plus the spoken quote gives the reviewer a checkable link. If the command is absent, the mapping must remain uncertain.

## Scope Conditions

- An imported terminal session has time-aligned output, a confirmed finding and inspectable source. Only visible output can establish a command. Typed input and shell history are out of scope. <!-- cond: cond-2612281448099340 -->

## Acceptance Criteria

- **Given** a confirmed finding citing visible terminal output, **when** Alice requests a mapping, **then** the request includes the cited event IDs, visible text and speech without requiring a web selector or reading the cast again.
- **Given** an output event with no identifiable command, **when** a mapping is proposed, **then** the evidence remains labelled as output and no inferred command is presented as a fact.
- **Given** a proposal tied to missing evidence or a changed finding, **when** Alice checks the answer, **then** ingest refuses it and preserves the prior references.

## Questions considered in planning

- A terminal finding has no `ui` anchor field: `terminal_output` timeline records carry only `t`, `kind`, and `text`. The only anchor is the finding's quote and its cited evidence ids, so what the request hands the host, and what ingest can verify, both need deciding.
- Timeline text keeps its escape sequences verbatim and is stripped only at `report`'s render boundary. Anything that searches the text for a command string must strip control bytes first, and nothing does so today.
- `terminal.cast` is archival: nothing downstream reads it. Anchoring must work from the timeline, not the cast.

Use explicit timeline evidence, a separate readable projection and the existing reference review. Keep the cast archival and label any ambiguous command as unknown.

## Planning basis

The scope comes from the existing draft. This autonomous plan separates proposed work from evidence of delivery. Its checks use synthetic study data.

## Decisions

Keep this intent separate from itd-3. Web anchors can be validated using selectors or routes. A terminal command needs different evidence.

## Audit Notes

The comparison records outstanding work. A delivery review requires implemented evidence.

## Grounds

- deferred: Visible output plus the cited quote may establish the command. If the evidence is ambiguous the right outcome is unknown. A guessed command presented as fact would refute this.
