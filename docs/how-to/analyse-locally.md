# Analyse a session locally

Use this workflow to keep the transcript and timeline on the computer
where you review them. You need a session with speech in `timeline.jsonl`
and a model you can run locally. Testimony prepares the request and checks
the answer. You run the model separately.

## 1. Prepare the request

Choose a private working folder outside the session and any synchronised
folders. Replace the example path with the session directory and keep
using the same terminal.

```sh
session="$HOME/Testimony/sessions/2026-07-17_174858"
```

If `timeline.jsonl` is missing, first merge the transcript and interactions
with `testimony merge -session "$session"`. Then prepare the request.

```sh
testimony analyze -session "$session" -out request.txt
```

Read `request.txt` before you continue. It contains the instructions,
session details and the complete timeline, including any captured
terminal output.

## 2. Run the model on this computer

Check that the program uses a model on this computer and keeps requests,
answers and logs here. A command you run in your terminal can still send
data to a remote service. If you need to work offline, make sure the model
and its supporting files are available before disconnecting.

Open `request.txt` in the local program. Ask for JSON alone and save the
answer as `answer.json` in the same working folder. If the program accepts
standard input and writes only JSON to standard output, you can instead
replace `your-local-runner` with its command.

```sh
your-local-runner < request.txt > answer.json
```

## 3. Record which model answers the request

Replace `llama3.1:70b` with the name of the model you use. The name must
contain visible text and fit within 200 characters.

```sh
testimony analyze -session "$session" -ingest answer.json \
  -backend local -model llama3.1:70b
```

Testimony checks the answer against the timeline. A successful run saves
the findings as `unverified` and adds a first line like this to
`findings.jsonl`.

```json
{"kind":"provenance","rubric":"testimony-analysis/v1","backend":"local","model":"llama3.1:70b","at":"2026-09-15"}
```

`-backend local` records your declaration. It cannot control where the
model runs or verify what the program sends. If you omit the flag, the
report says `backend not recorded`.

If the answer fails validation or the session already contains verdicts,
see [Check and save the answer](analyse-a-session.md#3-check-and-save-the-answer).

## 4. Review the findings and check the report

```sh
testimony review findings -session "$session" -guided
testimony report -session "$session"
cat "$session/report.md"
```

Under **Findings**, look for `local backend`, the model name, the version
of the analysis instructions and the date. The report includes this
information alongside your verdicts. Check the report for private content
before sharing it.

See [Privacy](../explanation/privacy.md) for what stays on your computer
and [the analysis reference](../reference/cli.md#testimony-analyze) for
the command options.
