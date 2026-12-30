# Use the local interface

## Open your library

On the computer that holds your sessions, open a terminal and run

```sh
testimony open
```

Testimony starts a local server and opens your default browser
automatically. Keep the terminal open. If the browser stays closed, copy
the full private link from the terminal into a browser on this computer.
Use the same link to open another tab or restore access after a refresh.
Keep the link private. To choose your browser, run `testimony open -no-open`.

The default library is `~/Testimony/sessions`.
Choose a trusted computer and keep your library and downloads outside
folders you synchronise with other devices.

- For a different library, run `testimony open -out ./sessions`. Give the
  parent folder that contains the individual session folders. Use
  **Refresh library** to pick up changes from the command line.
- Select **Sessions** or the sidebar icon to open the library. Use
  **Search sessions** to find a participant, application or folder. Press
  Escape to close the drawer.
- Select **Appearance** (the half-filled circle) in the top right
  corner. Choose **Light**, **Dark** or **System**.
  The browser remembers your choice for that local address if storage is
  available. A new address starts with **System**.

## Try the sample

1. In an empty library, select **Explore a sample session**. If a saved
   session opens instead, run `testimony sample` in a second terminal.
   Use the same `-out DIR` as the server. Select **Refresh library** and
   search for the `sample-` folder name printed in the terminal.
2. Select the sentence at `00:22` and choose **Replay clip**. Listen to
   the comment about saving and watch the second click on **Save**.
3. Open **Findings** and select the first of the five findings to see
   the evidence for it. The first finding is already confirmed.

The sample includes synthetic narration, a transcript and a screen
recording. It works offline without microphone or screen permissions.
You can skip speech setup. Each copy saves its own review decisions.

## Record a participant

1. Obtain [consent](../explanation/privacy.md#consent) and select **Record**.
   Enter the application, a participant ID such as `P1` and any tasks,
   one per line.
2. For audio alone, leave **Record a tab or window** off. To record video
   too, close private material and turn it on. Select **Start recording**.
   Choose one tab or window when prompted, then allow microphone access.
   A whole screen is refused. If the switch is missing or the browser
   cannot identify the selection, use audio alone or try another browser.
3. Wait for the timer, check the level meter and say “session start” aloud.
   Keep this tab open and the computer awake. Video records everything
   visible in the chosen surface. Only the microphone supplies sound.
   Recording stops after two hours of audio or when video approaches
   512 MiB, whichever comes first.
4. Select **Stop recording**. Ending screen sharing also stops the
   microphone. For a mock with a click log, open **Add recorded actions**
   and choose the log from this session. Select **Save session**.

**Stopping does not save the recording.** Wait for the saved session to
open before closing the tab. If you see **Save without video**, use
**Download video** first if available. The clip may be incomplete.

If an action log stops the save, use the × beside the file to remove it.
Select **Save session** again to keep the recording without that log.

If saving fails, use **Download WAV** and, for a screen recording,
**Download video** before leaving the tab. Keep the files together.
For an action log, copy the start time shown above the downloads.
Use **Import** to recover the files when the library is available.

### Capture clicks or terminal output

For a visual record of an HTML mock or a terminal, share its tab or window
as above. For a clickable list of actions under each sentence, also capture
a structured log on the same computer.

- For a web mock, [instrument the page](instrument-your-own-app.md).
  In a second terminal, check `testimony --help`. If it lists
  `record clicks`, run `testimony record clicks`. **On v0.4.0 use
  `testimony demo`.** Asking that release for help with `record clicks`
  can start the microphone. Keep the capture server running while you
  record. Stop the recording, then press Ctrl+C in the capture terminal.
  Under **Add recorded actions**, choose
  `interactions.jsonl` from the folder printed by that server. Select
  **Save session**. The browser recording sets the start time. The
  capture server’s folder stays separate.
- For a terminal, run `asciinema rec session.cast` in the terminal you
  share. [Keep input capture off](record-a-terminal-session.md#do-not-capture-input).
  Type `exit` in the recorded shell to end the cast, then save the
  recording in Testimony. Use **Session details** to find its folder
  under the library path printed at launch. From the directory that holds
  the cast, run the commands below with the full path to that session.
  Select **Refresh library** to see the terminal output.

```sh
testimony import -session "SESSION_FOLDER" -cast session.cast
testimony merge -session "SESSION_FOLDER"
```

## Import existing files

1. Select **Import**. Enter the application, participant ID and any tasks.
   If you have audio, choose a file your browser can decode, up to 256 MiB
   and two hours. For an unsupported format, try WAV.
2. Expand **Transcript, interactions and screen recording**. Add a
   [transcript](../reference/session-directory.md#transcriptjsonl) or an
   [interaction log](../reference/session-directory.md#interactionsjsonl).
   Either file also works without audio. Keep each file and the merged
   timeline within 16 MiB, with up to 4 MiB per encoded line including
   its line ending. Leave room for the IDs and fields that Testimony
   adds during the merge.
   Transcript times are seconds from the start of the session.
   For a log, enter the recording’s start time in epoch
   milliseconds. Use the value from the recovery screen or `t0_epoch_ms`
   from the recording’s `manifest.json`.
3. To restore a video, choose its WebM or MP4 file alongside the microphone
   audio. The video starts at session time zero and can be up to 512 MiB.
4. If audio begins five seconds after the session, enter `5` in
   **Audio offset in seconds**. Enter `-5` if it starts five seconds early.
   Leave the field empty when the clocks agree.
5. Select **Import session**. Testimony creates a separate session and
   leaves your original files intact.

## Transcribe on this computer

Open a saved recording that needs a transcript. If you see **Transcribe**,
go straight to step 5. The sample and sessions with an existing transcript
or findings have no **Transcribe** button. If the session already has a
timeline, transcription also checks that the interaction log can reproduce
it without losing evidence.

For English audio on a Mac with Homebrew, keep Testimony running while
you install the engine and model. The downloads need internet access.

1. On the welcome screen or in the library, select **Speech setup**.
   On a saved recording, select **Set up transcription**.
2. Check **Speech engine** and **Speech model**. For a missing engine,
   select the copy icon beside the command. A tick confirms the copy.
   Paste it into another terminal and run it.
   If the browser selects the text, press ⌘C or Ctrl+C to copy it.
3. Select **Check setup**. For a missing model, copy and run the download
   command. It verifies the Tiny English file before saving it in
   `~/models`. Keep the terminal open until it finishes. If the file
   already exists, check setup first. Move an incomplete file aside
   before downloading again.
4. Select **Check setup** again. Choose **Use Tiny English** for this tab,
   or **Back to recording** or **Done** if your chosen model is ready.
   If the engine is still missing after you change your command path,
   save your work and restart Testimony from the updated terminal.
5. In the saved recording, select **Transcribe**. **Cancel** keeps the
   recording for another attempt. Once the transcript appears, select
   a sentence and press the play button to hear it in context.
   Check the words and timings against playback before relying on a quote.

To use Tiny English at launch, expand **Start with a model from the
terminal** in the setup window and copy the command for your installation.
For speech in another language, use a
[multilingual model](transcribe-a-recording.md#whispercpp-segment-level-timestamps).
Tiny English can produce an English transcript even when **Speech setup**
shows your chosen language and says **Ready to transcribe**.

Stop the server with Ctrl+C and start it again with the model and language
code. For French, use `testimony open -model large-v3-turbo -language fr`.
Keep the same `-out DIR` when using a custom library.

## Check the evidence

1. For a command-line session with a transcript or interaction log but no
   timeline, select **Build timeline** once capture finishes. Select a line
   to jump to that time. Use **Speech** or **Events** to narrow the list
   or select the magnifying glass to search the timeline.
   Select a sentence to see **Nearby actions**, including events up to
   2.5 seconds before or after the sentence. Choose an action to jump
   to its original entry, even if a filter hides it. With video, select
   **Replay clip** for the sentence or the play icon beside an action.
   Use **Watch screen** to continue from the playhead. Choose a playback
   speed on the timeline before opening the video. Select **Narration**
   to mute or restore the voice. Close the player to return to the
   selected line.

   Check the icons below the playhead. A crossed speaker means **Silent
   replay**. A crossed camera means there is no video. Choose **Watch
   screen** to see an available recording.
2. For a transcript without findings, select **Analysis request** in
   **Findings**. Check the downloaded text for private details before
   giving it to a local model. Save its answer as a JSON file and choose
   it under **Import findings**. To declare the backend and model in the
   report, use [the command-line import](analyse-locally.md) instead.
3. Select a finding to see the cited words and surrounding events in
   **Timeline**. In the sample, the first finding takes you to `00:22`.
   On a narrow screen, return to **Findings** after checking the evidence.
   Use **To review** to show undecided findings. Choose **Confirm**,
   **Reject** or **Mark as duplicate**. For a duplicate,
   choose the original finding and select **Save**.
   The decision is saved in the session. If the findings change while you
   review them, select **Refresh library** and check the evidence again
   before saving a decision. To correct a saved decision, open the finding
   and select a different verdict. Choose **All** if a filter hides it.

## Export a session

After saving the recording, select **Export** (the download icon on a
narrow screen) and choose a format. You can do this before transcription.
Without a timeline, the report gives the session details, links to the
recordings and marks the timeline as unavailable.

- Select **Download report** for Markdown alone. To use its relative
  links, place the report beside the referenced transcript and recordings.
- For the complete session, review the file list and privacy warning.
  Select **Download ZIP** and extract the files together. The ZIP is
  unencrypted. Raw captures can include typed text, terminal input and
  anything visible during recording. Check consent before sharing.
  If the session changes or is busy, wait for any recording or review
  to finish, refresh the library and open **Export** again.

Downloads leave the session folder unchanged. Once a timeline exists, run
`testimony report` in the session folder to write `report.md` there.

After saving your work, press Ctrl+C in the terminal to stop the server.
Closing a tab alone leaves the server running.
