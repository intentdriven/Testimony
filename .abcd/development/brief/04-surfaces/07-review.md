# `testimony review`

The three record families share one review command and an append-only
history. The latest human decision determines each proposal's status.

| Kind | File | Pending | Decisions |
|---|---|---|---|
| `findings` | `findings.jsonl` | unverified | confirm, reject, mark as a duplicate |
| `tests` | `tests.jsonl` | proposed | accept, edit, reject |
| `refs` | `refs.jsonl` | proposed | accept, reject |

The [shared append primitive](../../decisions/adrs/0001-one-append-primitive-and-one-review-verb.md)
retains each original proposal and the history of later decisions.
The [CLI reference](../../../../docs/reference/cli.md#testimony-review)
lists the flag combinations.

## Guided review

`review -guided` requires a terminal on both streams and excludes direct
decision flags. `session.Prompt` displays the numbered choices, retains the
single-letter shortcuts and asks for confirmation after the final target
or edit. Back, skip, quit and end of input leave the current proposal
untouched. Back from an edit shows the original draft. A complete line
containing `y` or `yes` calls the same record writer as ordinary review.
The [terminal design](../../plans/2026-12-28-terminal-interface.md)
describes the related `status` summary.

## Behaviour — `-kind findings` (default)

- Loads the findings and any existing verdicts (hinting to run
  `analyze -ingest` first when there is no `findings.jsonl`) and computes each
  finding's effective status: every finding starts `unverified`, verdict records
  apply in file order, and the last one for a finding wins.
- **Interactive** (`review -session DIR`): walks the `unverified` findings in id
  order. For each it prints the id, type, severity, the clock, the quote, and
  the anchor (the `ui` selector/route, else the evidence ids), then prompts
  `[c]onfirm [r]eject [d]uplicate-of [s]kip [q]uit`. `d` asks for the canonical
  `F-NNN`. Each decision appends a verdict record stamped with today's date.
- **Interactive mode is gated on stdin being a character device** — true for
  an interactive terminal, but also for `/dev/null`, so this is not simply
  "not a terminal". When stdin is a pipe or a redirected regular file,
  `review` prints a one-line notice and exits 0 instead of walking, so CI
  never blocks; redirected from `/dev/null` (`< /dev/null`) it still enters
  the walk and immediately reaches end of input, since redirection makes
  stdin the character device itself rather than a pipe reading from it.
- **Non-interactive** (`review -session DIR -finding F-003 -verdict confirmed`,
  or `-verdict duplicate-of-F-002`): validates that the finding exists, the
  verdict parses to the `confirmed | rejected | duplicate` set, and any duplicate
  target exists and differs; appends one verdict record and prints a one-line
  confirmation. A verdict may be appended even when one already exists
  (append-only correction; the latest wins).
- The stored verdict enum is exactly `confirmed | rejected | duplicate`: the CLI
  value `duplicate-of-F-NNN` is parsed into `verdict: "duplicate"` with
  `of: "F-NNN"`. No existing line is ever touched.

The rendered verdicts appear in [`report`](04-report.md)'s Findings section,
grouped by effective status.

## Behaviour — `-kind tests`

- Loads the drafts and any existing decisions (hinting to run
  `draft-tests -ingest` first when there is no `tests.jsonl`) and computes each
  draft's effective status: every draft starts `proposed`, decision records apply
  in file order, and the last one for a draft wins. A decision naming an unknown
  draft is ignored for display, and one whose value is outside the closed enum is
  ignored rather than applied — a draft in an unrenderable status would otherwise
  vanish from both the walk and the render.
- **Interactive** (`review -session DIR -kind tests`): walks the `proposed` drafts
  in id order. For each it prints the id, the source finding with its type,
  severity and clock, the title, the numbered steps, the expected and observed
  behaviour, and the participant's quote, then prompts
  `[a]ccept [e]dit [r]eject [s]kip [q]uit`. `e` asks for each editable field in
  turn showing the current value, a blank answer keeping it, and reads `steps` one
  per line until a blank line. A pass that changes nothing prints
  `no changes; recorded as accepted.` and records `accepted` — an `edited`
  decision with an empty `edit` records a change that did not happen and is not
  representable. Each decision appends a record stamped with today's date. The
  source finding supplies only the type and the clock: if `findings.jsonl` is
  absent or unreadable those degrade to placeholders rather than blocking a
  decision, because the draft itself carries the substance.
- **Interactive mode is gated on stdin being a character device**, exactly as the
  findings walk is, so CI never blocks.
- **Non-interactive** (`review -session DIR -kind tests -test T-001 -decision
  accepted`): validates that the draft exists and the decision parses, appends one
  record, and prints a one-line confirmation. `-decision edited` requires
  `-edit FILE` (or `-` for stdin), a JSON object holding the replacement fields,
  read through `session.OpenFileNoFollowRead` and decoded by
  `drafttests.ParseEdit` with the same field rules as the interactive edit. Every
  interactive path in this repository has a non-interactive twin; making `edited`
  the one exception would put the only lossy decision out of reach of a script or
  an agent host.
- **The `edit` object is a closed four-field subset** (`title`, `steps`,
  `expected`, `observed`). An `edit` naming `id`, `finding`, `session`,
  `severity` or `rationale_quote` fails. Review cannot change the finding or
  session. Any decision, including a rejection, blocks `draft-tests -ingest`
  from replacing `tests.jsonl`. A [corrected link](../../../../docs/how-to/draft-regression-tests.md#4-review-the-drafts)
  needs a separate working copy with the same session ID. An `edited`
  draft's rendered fields are the last `edited` decision's `edit` applied over the
  draft, computed at render time — the draft line is never rewritten.
- **Under-lock target check.** `AppendDecision` re-reads the current drafts under
  its exclusive lock and refuses if the targeted id has vanished or now names a
  different draft — the mechanism `AppendVerdict` uses, via
  `drafttests.SameIdentity`. The walk snapshots the drafts once and then blocks on
  the operator, a concurrent `draft-tests -ingest` may truncate-and-rewrite in
  that gap (permitted until the first decision exists), and draft ids restart at
  `T-001`, so without the re-check a decision would silently attach to a different
  draft.
- A decision may be appended even when one already exists (append-only
  correction; the latest wins). No existing line is ever touched.

The accepted and edited drafts are what
[`draft-tests -render`](08-draft-tests.md) puts in the test plan.

## Behaviour — `-kind refs`

The walk presents proposed references in ID order with their finding and
anchor. With `-repo`, the walk can show nearby source lines. An unavailable
snippet leaves the reference reviewable. A single `-ref` accepts or rejects
a target directly. Any decision, including a rejection, blocks `map -ingest`
from replacing `refs.jsonl`. A [corrected path](../../../../docs/how-to/map-findings-to-code.md#4-review-the-references)
needs a separate working copy with the same session ID.
`map -render` includes the effective decisions in its issue drafts.
