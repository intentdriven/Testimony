# Record a terminal session

Use [asciinema](https://asciinema.org) to record what appears in a terminal
and `testimony import` to put that output on the same timeline as a
participant’s narration. Testimony reads asciicast versions 2 and 3.

## Install asciinema

With Homebrew, run

```sh
brew install asciinema
```

On macOS, `testimony record` needs ffmpeg to record the microphone. On
Linux the same command creates the session folder and exits without
recording audio. You can still import the cast and use a separate voice
recorder if needed.

## Do not capture input

Use output-only recording. Leave input capture off in your asciinema
settings and omit any input recording flag. Input events can include
passwords even when the terminal shows no characters.

Testimony drops input events from the timeline and reports how many it
drops. The **archived cast keeps the original bytes**, including any
recorded input. Even an output-only recording can contain commands the
shell repeats on screen, private paths and sensitive values. Use test data
and close unrelated terminals before sharing your screen.

## Record the session

1. In the first terminal, start the session. Make a note of the session
   directory Testimony prints.

   ```sh
   testimony record -app "my CLI" -participant P1 -task "Build the project and read the output"
   ```

2. In a second terminal, choose a fresh filename and start recording.

   ```sh
   asciinema rec session.cast
   ```

3. If you record narration, type the following command in the recorded
   shell. Say “session start” as you press Enter. This gives you a line
   of output and a spoken phrase to compare later.

   ```sh
   printf 'session start\n'
   ```

4. Work in the second terminal. Say what you expect, what surprises you
   and what you cannot tell from the output.

5. Enter `exit` in the recorded shell to finish the cast. Stop any
   separate voice recorder. If Testimony is still recording, press
   Ctrl+C in the first terminal. Wait for recording to finish before
   importing the cast.

## Import the cast

In the second terminal, replace the example path with the session
directory from the first terminal.

```sh
session="$HOME/Testimony/sessions/2026-07-17_174858"
testimony import -session "$session" -cast session.cast
```

Testimony saves `terminal.cast`, adds records with the kind
`terminal_output` to `interactions.jsonl` and prints the time adjustment
it uses. Keep that number for [checking alignment](#fix-a-wrong-clock-offset).

If your session contains `audio.wav`, [choose a speech engine](transcribe-a-recording.md#choose-an-engine)
and run `testimony transcribe -session "$session"`. For a separate
recording, [pass the file with `-audio`](transcribe-a-recording.md#transcribe-an-external-recording).
Skip transcription for a silent session.

```sh
testimony merge -session "$session"
testimony report -session "$session"
```

Open `report.md` in the session folder. Terminal output appears near the
words spoken at the time. Output outside the speech windows appears on
its own. Testimony groups short bursts of output into lines. A pause of
250 milliseconds, a span of one second or a size limit can split a line
into several records.

## Fix a wrong clock offset

The offset is the number of seconds Testimony adds to times in the cast.
A positive value moves output later. By default, Testimony subtracts the
session start time from the cast’s timestamp. The cast header only gives
whole seconds, so the result can be nearly a second out. Without a timestamp
the default is zero.

Compare the **output** of `printf` with the spoken marker in
`timeline.jsonl`. Use the `t` values in seconds. The command you type can
appear earlier than its output, and the report shows only whole seconds.

For example, suppose `import` prints an offset of `+2.00s`. The spoken
marker appears at 8.2 seconds and its terminal output at 9.0 seconds.
The output is 0.8 seconds late, so subtract 0.8 from the existing offset.
Re-import the saved cast with the new total of 1.2 seconds.

```sh
testimony import -session "$session" -offset 1.2
testimony merge -session "$session"
testimony report -session "$session"
```

The explicit offset overrides the header for this import. Supply it
again if you repeat the import.

## Keep the recording smaller

For programs that support it, turn off colour when you start recording.

```sh
NO_COLOR=1 asciinema rec session.cast
```

Reports, model requests, and the browser omit complete
[terminal controls](../reference/session-directory.md#interactionsjsonl)
for colours, cursor movement, window titles, and hyperlinks. Link labels
stay visible. The cast, interaction records, and timeline retain the
original sequences.

## Check private details before analysis

Read any analysis request before sharing it. It includes the whole timeline,
even when you are interested in a single command. A complete session ZIP
also includes `terminal.cast`. See [Privacy](../explanation/privacy.md)
and [Analyse a session locally](analyse-locally.md).

## One terminal recording per session

Importing another cast replaces `terminal.cast` and all `terminal_output`
records. Other interactions stay in the file. Use separate sessions to
keep two casts. See the [import options](../reference/cli.md#testimony-import).
