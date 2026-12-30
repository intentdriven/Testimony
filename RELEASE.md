# Release 0.5.0 (2026-12-30)

`testimony open` opens a local library in a browser on the same computer. You can find an existing session or open a working sample immediately, see what to do next, and check a finding against the participant's own words. Read the evidence in light or dark, enlarge it, or use a keyboard. (itd-2612281446367122, itd-2612290948225168)

Select a sentence and see the clicks and terminal output around it, then jump to each event. With explicit permission you can also record a local video of a mock and replay the moments around a sentence without repeating the action. (itd-2612291347570955)

Record narration in the browser, or import existing media, speech and events. If a save fails, you can download the recording. (itd-2612281446377500)

Select a finding, check the cited words and nearby events, and record a verdict. Then export one report or the complete local record. The report references the transcript and recordings when present. (itd-2612281446379396, itd-2612291348207288)

Run `testimony sample` on a machine with no speech tools or network access. You hear the synthetic participant, watch what they clicked, and get a report and findings to review. (itd-2612281443293716, itd-2612291521091125)

Record your own terminal with `asciinema rec`, then hand the `.cast` file to `testimony import`. A spoken "I have no idea what that error is telling me" lands next to the text the terminal printed. (itd-11)

A confirmed finding can now become a proposed test case and a set of source locations. A model of your choice answers the request, Testimony checks the answer, and a person accepts or rejects it. Nothing is written into a test suite or the application's repository, and nothing is filed anywhere. (itd-9, itd-3)

Retry a transcription, or replace an unchecked set of findings, without giving up the earlier session. A failure leaves usable evidence in place, and you can correct a decision without erasing prior judgements. (itd-2612281445280803, itd-2612281445295177)

This changes existing behaviour. New sessions go to one fixed location, `~/Testimony/sessions`, instead of a `sessions` folder in whatever directory you ran `record` or `demo` from. Scripts that look in the old place stop finding new sessions. Pass `-out sessions` to keep it. Sessions you already have are not moved. (itd-10)

This changes a file format. `analyze -ingest` now writes where the analysis ran, as you declare it, into the first line of `findings.jsonl`, and the report prints it. Scripts that treat every line as a finding must skip that line, and v0.4.0 misreads it, so upgrade every computer that shares sessions. If you declare nothing, the file says the backend was not recorded. (itd-8)

Also in this release:

- `cd` Into a Session and Every Command Just Knows (itd-12)
- Install the intended executable and verify the first run (itd-2612281445248811)
- Find the right command and recover from a failed run (itd-2612281445272390)
- Finish a recording with the right clock and complete events (itd-2612281445280911)
- Keep speech and events aligned from capture to issue drafts (itd-2612281445293471)
- Work through long recordings without repeatedly scanning the session (itd-2612281445307644)
- See the next action and review evidence in the terminal (itd-2612281446385526)
- Guide local speech setup and keep the workspace in view (itd-2612291337481837)

The line-by-line record of this release is its section in CHANGELOG.md.
