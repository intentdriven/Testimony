# Analyse a session

Turn a participant’s words and actions into findings you can check. Testimony
prepares a request for an assistant or colleague, checks their answer against
the timeline and records your verdicts. You choose who sees the request.

Start with a session that includes speech. Each finding needs a quotation
from the transcript. If you have only a recording,
[transcribe it first](transcribe-a-recording.md).

Work in a private folder outside the session directory. Replace the example
path with the directory Testimony prints. Run the commands in the same terminal.

```sh
session="$HOME/Testimony/sessions/2026-07-17_174858"
```

If you have a transcript but no `timeline.jsonl`, or you change the transcript
or interactions, run `testimony merge -session "$session"`. This rebuilds the
timeline from those files. Keep a copy of any independent edits first.

## 1. Prepare the analysis request

```sh
testimony analyze -session "$session" -out request.txt
```

Read `request.txt` before sharing it. It includes the session details and
the full timeline, which can contain typed values or terminal output.
For sensitive sessions, follow [Analyse a session locally](analyse-locally.md).

## 2. Ask for findings

Give the request to your assistant or colleague. It asks them to identify
specific moments, then group repeated observations and assess severity.
Ask for the JSON answer alone and save it as `answer.json`.

Here is one finding from the settings example. The evidence IDs identify
the sentence and two clicks on **Save**. Use the IDs in your own request.

```json
{"rubric":"testimony-analysis/v1","findings":[
  {"id":"F-001","t":22.0,"type":"bug","severity":3,"mode":"A",
   "quote":"I clicked save and nothing happened",
   "evidence":["utt-004","ev-003","ev-004"],
   "ui":{"selector":"[data-testid=save-btn]","route":"#general"},
   "status":"unverified"}
]}
```

## 3. Check and save the answer

`-ingest` checks the answer and saves it in `findings.jsonl`. Use
`-backend cloud` for a cloud model or `-backend local` for a model running
on your computer. Omit the flag if neither applies.

```sh
testimony analyze -session "$session" -ingest answer.json -backend cloud
```

Use `-model NAME` to record the model too. Testimony records your declaration
in the first line of the file and shows it in the report. Without `-backend`,
it prints a notice and records that the backend is unknown.

If Testimony rejects the answer, check the IDs, quotations and spelling of
field names. A quote must match part of a single cited speech entry
(`utt-…`) exactly. A selector or route must occur in a timeline event.
Correct the JSON and repeat the command. Use `-ingest -` to read JSON from
standard input.

An empty list cannot replace existing findings. A valid, non-empty answer
replaces **all** unreviewed findings until you record the first verdict.
After that, Testimony refuses to replace the file. Keep the session intact
and use a separate copy of `manifest.json` and `timeline.jsonl` for an
independent analysis.

## 4. Review the findings

Every finding starts as `unverified`. Compare each claim with the quoted
speech and nearby actions. In a terminal, run

```sh
testimony review findings -session "$session" -guided
```

Choose **Confirm**, **Reject** or **Duplicate**. For a duplicate, enter the
ID of the finding it repeats. You can also skip a finding or quit. Guided
review asks you to confirm before saving each decision.

To change a verdict or record one directly, use the finding’s ID. For
example, these commands confirm `F-001` and mark `F-005` as a duplicate.

```sh
testimony review findings -session "$session" -finding F-001 -verdict confirmed
testimony review findings -session "$session" -finding F-005 -verdict duplicate-of-F-001
```

The interactive list shows only unverified findings. Each verdict adds a
dated entry to `findings.jsonl`. The latest verdict for a finding takes
precedence and the file retains earlier decisions.

## 5. Rebuild the report

```sh
testimony report -session "$session"
cat "$session/report.md"
```

In **Findings**, check the declared source of the analysis and the findings
grouped by verdict. Run `report` again after changing any verdicts.

See the [finding fields](../reference/session-directory.md#findingsjsonl)
and [analysis flags](../reference/cli.md#testimony-analyze).
