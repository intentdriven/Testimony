# Review your first session

Find out why a participant clicks **Save** twice. You’ll replay the moment,
check a finding against the recording, and see how a test can catch the
same problem. Then you’ll record your own clicks in the settings demo.

[Install Testimony](../how-to/install.md) on macOS or Linux. You need a
browser. The sample runs offline without a microphone or a speech model.

## 1. Try the built-in sample

Open Terminal. Type this command and press **Enter** (or **Return** on a Mac).

```sh
testimony sample
```

Look for **10 utterances and 10 events**. Testimony creates a fresh folder
in `~/Testimony/sessions` and prints three commands for your copy. Keep
this window open so you can use them throughout the tutorial.

Copy the first command, the one containing `open -out`. Paste it into
Terminal and press **Enter**. The session library opens in your browser.
If the browser stays closed, paste the address starting with `http://`
from Terminal into your browser’s address bar.

In **Search sessions**, enter the folder name that Testimony prints
after “search for”, including the `sample-` prefix. Open **Testimony demo**.

Under **Findings**, select the first **Bug**. In the **Timeline**, look
for the highlighted sentence at **00:22**. Click **Replay clip**. Listen
to the participant and watch the pointer. What happens when they press
**Save** again?

![The selected sentence between two Save clicks, with Replay clip beside Nearby actions](../../.github/assets/moment.png)

Close the clip with **×**, select **Export**, and choose **Download report**.
Close the browser tab. Return to Terminal and press **Ctrl+C** to stop
Testimony. Your sample stays in the library.

## 2. Read the evidence

Open the downloaded Markdown file in a text editor. You can also paste
the second command, beginning with `cat`, into Terminal to read the same
report there.

Find the three moments in the timeline.

| Time | Evidence |
| --- | --- |
| 00:19 | The participant clicks **Save** after entering Alice as a display name. |
| 00:22 | They say “I clicked save and nothing happened.” |
| 00:24 | They click **Save** again. |

Scroll to **Findings**. The confirmed finding `F-001` links the
participant’s words to the **Save** button. What could the app show
to reassure the participant after the first click?

## 3. See what a test covers

Paste the third command, containing `draft tests -render`, into Terminal
and press **Enter**.
You see two test cases. Compare the expected and observed results in
`T-001` with the clicks in the report. The test describes how to check
that saving gives visible confirmation.

## 4. Review a finding

In Terminal, type `cd` followed by a space. Paste the path that comes
after `-session` in the third command, keeping any quotes around it. Press
**Enter** to move into the sample folder, then run the following command.

```sh
testimony status
```

Two findings and one code reference await review. The test drafts already
have decisions. Follow the suggested command.

```sh
testimony review -guided
```

For `F-002`, read the participant's comment about the dark mode toggle.
Press **Enter** after each answer.

1. Type `?` to see the choices.
2. Type `1` to preview **Confirm**, then `b` to go back. The finding stays pending.
3. Type `1` again, then `y` to save your decision.
4. At the next finding, type `q` to quit.

Run `testimony status` again. The summary shows one pending finding.
Type `cd -` and press **Enter** to return to your starting folder.

## 5. Capture your own clicks

Run `testimony --help` first. Use the command below only if the list
includes `record clicks`. **On v0.4.0 use `testimony demo` instead.**
That release can start the microphone even with `record clicks --help`.

```sh
testimony record clicks
```

Testimony prints a local address for the settings demo. Paste it into
your browser’s address bar. If Terminal reports that the port is busy,
run `testimony record clicks -addr :8738` and use the address it prints.

Leave Terminal open. The [demo records field values](../explanation/privacy.md),
so use a made-up name such as Alice. Click **Save**. How do you tell
whether the change takes effect?

Return to Terminal and press **Ctrl+C**. Run the printed
`testimony merge` and `testimony report` commands in order. You can skip
transcription for this session. Open the `report.md` file at the path
Testimony prints. Look for your own clicks in the timeline.

## 6. Add a voice track on macOS (optional)

For this exercise, install ffmpeg and
[choose a speech-recognition engine](../how-to/transcribe-a-recording.md#choose-an-engine).
Check that both tools are on your PATH. Start another session with

```sh
testimony record -demo
```

Allow microphone access if prompted. If recording stops, grant access in
System Settings and run the command again. Say “session start”, open the
printed URL and repeat the task. Say what you expect to happen before
you click **Save** and what you notice afterwards.

Press **Ctrl+C** in Terminal. Run the three printed commands in order.
`transcribe` turns the recording into text, `merge` aligns it with the
clicks and `report` writes your report. Find your spoken marker and
compare your reaction to the sample participant's.

## Where next

- [Transcribe a separate recording](../how-to/transcribe-a-recording.md#transcribe-an-external-recording) on macOS or Linux.
- [Instrument your own app](../how-to/instrument-your-own-app.md) to capture its interactions.
- [Analyse a session](../how-to/analyse-a-session.md) and review your findings.
