# Map findings to code

Find the files that might explain a usability problem and prepare an issue
draft. Testimony gives your assistant the evidence to look for, checks the
paths it suggests and lets you judge each match. You decide what to file.

Start with the application’s source code on your computer and a session
with a merged timeline. You need a **confirmed** finding about the
application under test with a selector (`ui.selector`) or route (`ui.route`).
These fields identify a control or page, for example `[data-testid=save-btn]` or
`#general`. A terminal command alone has neither. Findings about third-party
reference applications (`mode B`) are ineligible.

If necessary, [analyse the session](analyse-a-session.md) and confirm
a finding. For future recordings, [add stable identifiers to your app](instrument-your-own-app.md#2-add-stable-data-testid-attributes)
so you can search for a control by name.

## 1. Prepare the mapping request

Work in a private folder outside the session and the repository. Set
`session` to the session folder and `repo` to the root of the application
checkout. If possible, use the revision from the recorded session.

```sh
session="$HOME/Testimony/sessions/2026-07-17_174858"
repo="$HOME/code/your-app"
testimony map code -session "$session" -repo "$repo" -out mapping-request.md
```

Read `mapping-request.md` before sharing it. It includes the **absolute
path to your checkout**, the eligible findings and nearby speech and
actions. Testimony refuses to save the request inside the session folder.
Keep it separate from any files you share with participants.

To include more context, add `-window 20` to the command. The default
includes 10 seconds either side of the cited evidence.

## 2. Ask for source locations

Give the request to a colleague or assistant with permission to read the
checkout. Ask them to locate the controls or routes in the code, return
only JSON and leave out any locations they cannot verify. Save the answer
as `refs.json`. Testimony itself does not contact a model.

Here is an example for the settings demo. Use the session and finding IDs
in your request and the actual paths in your checkout.

```json
{"rubric":"testimony-coderefs/v1","refs":[
  {"id":"R-001","finding":"F-001","session":"sample-session",
   "path":"src/settings/ProfileForm.tsx","line":46,"role":"owner",
   "status":"proposed"},
  {"id":"R-002","finding":"F-001","session":"sample-session",
   "path":"src/settings/saveProfile.ts","line":12,"role":"handler",
   "status":"proposed"}
]}
```

A finding can have several references. The `owner` draws the control and
the `handler` responds to it. The other roles are `route` for the page’s
routing entry and `test` for a test that exercises it. A line number is
optional and starts at 1.

## 3. Check and save the references

```sh
testimony map code -session "$session" -repo "$repo" -ingest refs.json
```

Testimony checks the session ID, finding, role, file and any line number
before writing `refs.jsonl`. Use paths relative to the checkout with
forward slashes. Each must name a regular file inside the repository.
Absolute paths, `.` and `..` segments, symbolic links to files and paths
that escape through a linked directory fail validation.

Correct any errors and repeat the command. Use `-ingest -` to read JSON
from standard input. If nobody finds a supported location, stop here.
An empty answer cannot replace the references.

Every reference starts as `proposed`. A valid answer replaces the entire
set until the first decision, including a rejection. The built-in sample
already contains decisions. To try a new mapping on it, use the separate
copy described in step 4.

## 4. Review the references

```sh
testimony review refs -session "$session" -repo "$repo" -guided
```

Check that each file really explains the reported action. When a reference
includes a line number, `-repo` lets you see the surrounding source.
Without `-repo`, you can still check the proposed path and role against
the finding. Choose **Accept** or **Reject**, or skip the reference.
Guided review asks for confirmation before saving.

To decide a specific reference or correct a decision, use its ID.
These examples accept `R-001` and reject `R-002`.

```sh
testimony review refs -session "$session" -ref R-001 -decision accepted
testimony review refs -session "$session" -ref R-002 -decision rejected
```

Each decision adds a dated line to `refs.jsonl`. The latest decision
takes precedence. You cannot edit a path during review.

If a path is wrong, reject it. To review a corrected set without losing
any decisions, copy only `manifest.json`, `findings.jsonl` and `timeline.jsonl`
to a fresh directory outside the session. Set `session` to that directory.
Repeat steps 3–5 using the complete corrected answer, the same session ID
and repository, and a new output filename.

## 5. Render the issue drafts

```sh
testimony map code -session "$session" -render -out issues.md
```

Open `issues.md`. Each mapped finding has a draft with the participant’s
quote, severity, time, control or route, steps to reproduce and suspected
files. The list includes **proposed and rejected references** as well as
accepted ones, each labelled with its current status.

Rendering uses the saved session and the standard 10-second window, even
if you choose a different window for the request. Check the steps and
remove private details before copying a draft into your issue tracker.
Testimony does not file issues. Omit `-out issues.md` to preview the drafts
in the terminal.

See the [reference fields](../reference/session-directory.md#refsjsonl)
and [mapping flags](../reference/cli.md#testimony-map-code).
