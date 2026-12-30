# CONTEXT

Shared team/agent orientation — what you need to know *right now* to be
useful. Short and pointer-heavy; durable design truth lives in
[`../development/`](../development/), personal session state in
`../.work.local/NEXT.md` (local, never committed).

## What this repo is

Testimony is a standard-library Go CLI for local usability sessions.
`testimony open` opens the [browser library](../../docs/how-to/use-the-local-interface.md).
`testimony sample` creates an offline session with synthetic narration and
screen replay. `testimony status` suggests the next step for a session.

Use `record` or `record clicks` to capture evidence. `transcribe` and
`import` accept recordings from other tools. `merge` aligns speech and
events, and `report` renders the evidence. Browser exports offer a report
or a ZIP with the session files and recordings.

A separate host answers requests from `analyze`, `draft tests`, and
`map code`. The CLI validates each answer at ingestion. Findings start
as unverified, tests and references as proposed. `review findings`,
`review tests`, and `review refs` save human decisions. Add `-guided` to
check each decision before saving.

The [intent comparison](../development/research/2026-12-28-intent-comparison.md)
separates the verified local work from four feature plans and the open speech timing check.
The [session reliability review](../development/research/2026-12-28-session-reliability.md)
records the regression cases, measurements and remaining limits. The
[installation and playback review](../development/research/2026-12-29-installation-and-playback.md)
covers installer clean-up, the library, playback and unresolved timing observations.
The [interface checks](../development/research/2026-12-29-interface-checks.md)
cover the first browser design. The
[setup, replay and export checks](../development/research/2026-12-29-replay-exports-and-setup.md)
cover current onboarding, narrated example, consent, privacy, measurements
and the local register. The
[privacy and performance checks](../development/research/2026-12-30-local-security-and-performance.md)
measure local access, evidence processing, cancellation, and review saves.
The [logo comparison](../development/research/2026-12-29-waveform-screening.md)
records similar public designs and the limits of the search. See the
[terminal design](../development/plans/2026-12-28-terminal-interface.md) and the command and file contracts in
[`../../docs/reference/cli.md`](../../docs/reference/cli.md) and
[`../../docs/reference/session-directory.md`](../../docs/reference/session-directory.md).

## Development records

Use `abcd intent` for the current plans and `abcd capture list` for open
issues. `abcd decide` lists the [decision records](decisions/README.md)
and points to [the earlier log](DECISIONS.md). The [architecture decisions](../development/decisions/adrs/)
describe the review pipeline and the local browser.

## Live constraints / sharp edges

- Build, test, and check commands live in `AGENTS.md` — a fresh agent
  session must be able to build and test from `AGENTS.md` alone.
- Each contributor's commit identity is recorded on their own machine under
  `~/.abcd.noindex/` and set as repo-local git config; commits must use it
  (no machine hostnames in committed metadata).
- Never commit or push without the maintainer asking; substantive work goes
  on a branch and PR.
