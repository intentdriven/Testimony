# Draft regression tests

Turn a confirmed finding into a Markdown test plan. Each test describes
what to do, what should happen and what the participant sees. You or a
colleague can use the plan to check whether a fix works.

Start with a merged timeline and at least one **confirmed** finding about
the application under test. [Analyse the session](analyse-a-session.md)
and confirm a finding first if necessary. Testimony excludes findings
about third-party reference applications (`mode B`).

## 1. Prepare the drafting request

Work in a private folder outside the session directory. Replace the example
path and run the commands in the same terminal.

```sh
session="$HOME/Testimony/sessions/2026-07-17_174858"
testimony draft tests -session "$session" -out test-request.md
```

Read `test-request.md` before sharing it. It includes each eligible finding
and a section of the timeline called the **event window**. This is the
evidence your assistant uses to reconstruct the steps.

By default, the window extends 10 seconds before the earliest cited action
or sentence and 10 seconds after the latest one ends. In the sample,
the first finding includes Alice entering her display name, saying she
expects confirmation, then clicking **Save** twice. If important actions
are missing, try a wider window.

```sh
testimony draft tests -session "$session" -window 20 -out wider-request.md
```

## 2. Ask for test cases

Give your chosen request to an assistant or colleague. Testimony does
not contact a model. Ask for JSON alone and save the answer as `tests.json`.
One finding can support several different tests.

This example uses the settings demo. Use the session ID and finding IDs
in your request. A session created by `testimony sample` has its own ID.

```json
{"rubric":"testimony-testdraft/v1","tests":[
  {"id":"T-001","finding":"F-001","session":"sample-session",
   "title":"Saving gives no confirmation",
   "steps":["Open #general in the settings prototype.",
            "Change the display name to Alice.",
            "Click the Save button ([data-testid=save-btn])."],
   "expected":"The app confirms the save.",
   "observed":"Nothing visibly changes.",
   "rationale_quote":"I clicked save and nothing happened",
   "severity":3,"status":"proposed"}
]}
```

## 3. Check and save the drafts

```sh
testimony draft tests -session "$session" -ingest tests.json
```

Testimony checks the entire answer before saving it to `tests.jsonl`.
Each draft needs a title, at least one step and both expected and observed
behaviour. The quote and severity must match the confirmed finding exactly.
Check the error messages, correct the JSON and repeat the command if
necessary. Use `-ingest -` to read JSON from standard input.

Every draft starts as `proposed`. A valid, non-empty answer replaces the
whole set until you record the first decision. Even one rejection blocks
further replacements. The built-in sample already contains decisions,
so you can go straight to [rendering the plan](#5-render-the-test-plan)
or use the separate copy described below.

## 4. Review the drafts

```sh
testimony review tests -session "$session" -guided
```

Compare each proposed test with the participant’s words and actions.
Check that the steps reproduce the problem and that the expected behaviour
makes sense. Choose **Accept**, **Edit** or **Reject**, or skip the draft.
Guided review asks for confirmation before saving.

When editing, leave a field blank to keep its current value. Enter
replacement steps one per line and finish with a blank line. Confirming
an edit without changes records an acceptance.

To decide a specific draft or change a decision, use its ID. For example,
to accept `T-001`, run

```sh
testimony review tests -session "$session" -test T-001 -decision accepted
```

To edit it directly, save the replacement fields in `edit.json`. You can
change `title`, `steps`, `expected` or `observed`.

```json
{"title":"Saving a display name gives no confirmation"}
```

```sh
testimony review tests -session "$session" -test T-001 -decision edited -edit edit.json
```

Testimony appends each decision to `tests.jsonl`. The latest decision for
each test takes precedence. To reject a draft directly, use
`-decision rejected` without `-edit`.

If a draft names the wrong finding, reject it. To start a fresh review
without losing any decisions, copy only `manifest.json`, `findings.jsonl`
and `timeline.jsonl` into a new folder outside the session. Set `session`
to that folder, keep the same session ID in your corrected answer and
repeat steps 3–5 with the full set of drafts and a new output filename.

## 5. Render the test plan

```sh
testimony draft tests -session "$session" -render -out tests.md
```

Open `tests.md`. Each accepted or edited test includes the steps, expected
and observed behaviour, participant’s quote, source finding and decision.
Proposed and rejected drafts stay in `tests.jsonl`. If no test qualifies,
Testimony leaves any existing plan untouched. Omit `-out tests.md` to
preview the plan in the terminal.

See the [test fields](../reference/session-directory.md#testsjsonl)
and [drafting flags](../reference/cli.md#testimony-draft-tests).
