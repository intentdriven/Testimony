# Changelog

All notable changes to Testimony are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and Testimony
uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html) with a
leading `v`.

Before v1.0.0, minor releases may make breaking changes; a change that can
break an existing invocation is called out in the entry that records it.

## [Unreleased]

## [0.5.0] - 2026-12-30

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour.

### Added

- **A local library in your browser.** `testimony open` opens your saved sessions in a browser on the same computer. Find a session, replay it, and check each finding against the participant's own words. It works in light or dark, at larger text sizes and from the keyboard. `testimony ui` does the same. (itd-2612281446367122, itd-2612290948225168)
- **Breaking: new sessions go to `~/Testimony/sessions`.** `record` and `demo` no longer create a `sessions` folder in the directory you run them from, so scripts that look there stop finding new sessions. Pass `-out sessions` to keep the old location. Existing sessions stay where they are. If your home folder cannot be found, both commands stop and ask for `-out`. (itd-10)
- **Breaking: `findings.jsonl` now starts with a record of where the analysis ran.** Add `-backend local|cloud` and `-model NAME` to `analyze -ingest`, and the report prints what you declared. The first line of the file is no longer a finding, so scripts must skip the line with `"kind":"provenance"`, and Testimony v0.4.0 misreads it as an empty finding, so upgrade every computer that shares sessions. The success message on standard output has also changed. Older findings files still load. (itd-8)
- **See what happened while someone spoke.** Select a sentence to see nearby clicks and terminal output, and jump to each one. With your permission the browser can also record a tab or window, so you can replay the moments around a sentence. (itd-2612291347570955)
- **Record or import in the browser.** Record narration, or import existing audio, transcripts and events. If a save fails, you can download the recording. (itd-2612281446377500)
- **Review and export in the browser.** Select a finding, check the cited words and nearby events, and record a verdict. Then export one report or the complete session as a ZIP. The report links to the transcript and recordings when they are present. (itd-2612281446379396, itd-2612291348207288)
- **A short guide sets up local speech recognition.** It checks the engine and the model, then returns you to the same session. (itd-2612291337481837)
- **`testimony sample` creates a complete session offline.** It has synthetic narration, a screen recording, a report and findings to review. You need no microphone, account or speech engine. (itd-2612281443293716, itd-2612291521091125)
- **Help and next steps in the terminal.** `testimony --help` is one short list grouped by task, and `testimony COMMAND --help` shows one command. `testimony status` shows pending reviews and one command to run next. `testimony review -guided` explains each choice and asks before it saves. `record clicks`, `draft tests` and `map code` are new names, and the older spellings still work. (itd-2612281445272390, itd-2612281446385526, iss-2612281458008454, iss-2612281458000881, iss-2612291702133151)
- **`testimony import` adds a terminal recording to a session.** Record your shell with `asciinema rec`, then hand over the `.cast` file. Its output joins the timeline beside what was said. (itd-11)
- **`testimony draft tests` prepares a regression test from each confirmed finding.** You send the request to a model of your choice and accept, edit or reject each draft. Nothing is written into a test suite for you. (itd-9)
- **`testimony map code` links confirmed findings to source files.** Testimony checks that each suggested file and line exists, and you accept or reject it. It can also write an issue draft for each finding. It files nothing and does not write into the application's repository. (itd-3)
- **Run commands from inside a session folder.** `cd` into a session and leave out `-session`. An explicit `-session` still wins, and a damaged manifest stops the command before it writes. (itd-12, iss-2612281456393291)
- The browser library opens through a private link that is new on each launch, so another program on the computer cannot read or change sessions without it. A tab without a valid link offers no recording or import, and a mistyped link does not replace one that works. (iss-2612292316458182, iss-2612300009167777, iss-2612300031020930)
- The library finds sessions by participant and stays quick with well over a thousand of them. Your place and keyboard focus survive a search or refresh. If the library or a session cannot be read, you can retry, and saved work still appears. (iss-2612281457541927, iss-2612281457554801, iss-2612290927164963, iss-2612290927179356, iss-2612290927188542, iss-2612290929141150, iss-2612290929153636, iss-2612290946393181, iss-2612291026062568, iss-2612291344355449, iss-2612291431037800, iss-2612291431045035, iss-2612291431049714, iss-2612291541192269, iss-2612292351544340, iss-2612300009161324, iss-2612300009164382, iss-2612300024083208, iss-2612300056252910, iss-2612300058471531, iss-2612300058472433, iss-2612300242596438)
- The browser player follows the audio clock and waits for a recording to load, so the first words are not skipped. Selecting a finding goes to the exact line it cites, even when a phrase repeats. If a recording is missing or damaged, the player says so and explains what Play will do. (iss-2612281457584887, iss-2612281457592585, iss-2612281457595901, iss-2612281457597830, iss-2612281622463237, iss-2612281622463631, iss-2612281629278870, iss-2612281727172064, iss-2612281728500954, iss-2612290853077064, iss-2612290853081968, iss-2612290856439169, iss-2612290857537402, iss-2612290901396245, iss-2612290901405533, iss-2612290902594139, iss-2612290905595361, iss-2612290943460022, iss-2612291428243189, iss-2612291428249861, iss-2612291534477605, iss-2612291541188682, iss-2612291547237997, iss-2612291732586344, iss-2612300315543140)
- Screen replay keeps the picture and the microphone together through seeking, pauses and speed changes. You can turn the narration off. (iss-2612291411517449, iss-2612291424013152, iss-2612291446485018, iss-2612291449274840, iss-2612291449275708, iss-2612291534478869, iss-2612300237395068, iss-2612300237397644, iss-2612300239440104, iss-2612300321059444)
- Browser recording starts when the audio does, so speech lines up with clicks. If a save fails or the recorder is interrupted, you can download the audio, any video and the start time, then import them later. Testimony asks before it discards an unsaved video. (iss-2612281457550719, iss-2612290941485010, iss-2612290941496504, iss-2612290949426742, iss-2612291018545980, iss-2612291418108230, iss-2612291424011524, iss-2612291424014276, iss-2612291452066546, iss-2612291452078486, iss-2612291506039452, iss-2612292327084129)
- Browser import checks file sizes, times and session details before it uploads anything, and a refused import leaves nothing in the library. Messages say whether a file is too large, a time is wrong or the session is busy. (iss-2612281457558350, iss-2612281457564454, iss-2612281629263332, iss-2612291018501270, iss-2612291018525565, iss-2612292351546784, iss-2612300031032344, iss-2612300038107653, iss-2612300112534320, iss-2612300147319187)
- Transcription in the browser runs one recording at a time and can be cancelled and retried. It checks that the files can be written before it starts. If it stops, the message says whether the cause is a busy session, a read-only file or a size limit. (iss-2612281457576136, iss-2612281457577104, iss-2612281622466558, iss-2612281622474110, iss-2612281622474234, iss-2612281629276921, iss-2612291018590313, iss-2612291431566972, iss-2612291541175428, iss-2612291541176853, iss-2612292321368949, iss-2612292357033080, iss-2612300031029013, iss-2612300031039108, iss-2612300058474451, iss-2612300126318456, iss-2612300126324145, iss-2612300132167171, iss-2612300150460868)
- The speech guide gives a download command that checks the model before installing it and cleans up after a failed download. The installer and the guide say which speech engine works in the browser. (iss-2612291441026954, iss-2612291455280829, iss-2612291534488342, iss-2612291732570315, iss-2612292357033276, iss-2612292357042930, iss-2612292357049877, iss-2612300024084845)
- A browser verdict is refused if someone else has changed the review since you opened it. Saving a verdict updates only that finding, so a long list keeps its place, its filter and any duplicate you were choosing. (iss-2612281457572752, iss-2612281457580092, iss-2612281622467739, iss-2612281703381508, iss-2612281714378203, iss-2612281714387856, iss-2612290939433759, iss-2612290939440660, iss-2612291428236703, iss-2612300038092617, iss-2612300216369966, iss-2612300219001929, iss-2612300219006105, iss-2612300306349030, iss-2612300306351376)
- You can export a recording before it has a transcript. A download stops if the session changes while it is being prepared, so a report or ZIP never mixes old and new evidence or adds speech you did not agree to share. Closing an export releases the session. (iss-2612281727161031, iss-2612291425395540, iss-2612291425397930, iss-2612291502376930, iss-2612291506032838, iss-2612291534460142, iss-2612291534465148, iss-2612291558120602, iss-2612292351537004, iss-2612292353535560, iss-2612300203111701, iss-2612300327027078)
- The browser interface fits a 320-pixel screen, follows your browser's text size and has touch targets of at least 44 pixels. It works with forced colours, keeps keyboard focus after each action, and gives screen readers the details of each session, event and finding. (iss-2612290943456840, iss-2612290949426243, iss-2612290949428201, iss-2612290949428336, iss-2612290949428489, iss-2612291018497846, iss-2612291018577237, iss-2612291018588210, iss-2612291018591272, iss-2612291019003928, iss-2612291019012113, iss-2612291026069318, iss-2612291026071893, iss-2612291026078818, iss-2612291340222683, iss-2612291534473882, iss-2612291534474762)
- Long sessions open in the browser with less data and memory, and leaving a page stops the work behind it. Hidden text controls and unsupported event fields are not shown. (iss-2612281457565064, iss-2612291018236798, iss-2612291425391033, iss-2612292351534968, iss-2612300159355373, iss-2612300159357988, iss-2612300204393855, iss-2612300210503125)
- Each sample prints its own folder name and the exact commands to open and review it, including when you run Testimony from source or have no home folder set. (iss-2612281456362451, iss-2612281456374343, iss-2612281641554271, iss-2612291534468087, iss-2612291534480904, iss-2612291534487310, iss-2612291741509013, iss-2612292357043959)
- `testimony status` suggests a command only when that command can succeed. It notices evidence newer than the timeline, checks for damaged or oversized input, and names a file or folder that is read-only. (iss-2612281513062221, iss-2612281513064830, iss-2612281527212864, iss-2612281527212888, iss-2612281527226662, iss-2612281622460156, iss-2612281629298728, iss-2612281635190174, iss-2612281641576880, iss-2612281703406230, iss-2612281703420419, iss-2612281714363438, iss-2612300112535465, iss-2612300121225854, iss-2612300121228188, iss-2612300132169839)
- Guided review saves only after you press Enter, and going back shows the original draft again. `review findings`, `review tests` and `review refs` each show only their own options and refuse an option with a missing value. (iss-2612281452239415, iss-2612281513020444, iss-2612281559045700, iss-2612281559049016, iss-2612291702144349)
- The installer and suggested commands name only commands your version has. Check `testimony --help` before you use `record clicks`: v0.4.0 ignores the extra word and can start the microphone, so use `testimony demo` there. (iss-2612281457526853, iss-2612281641569318, iss-2612291702132006, iss-2612291702136040)
- Terminal import checks the whole recording before it changes the session, and refuses one that is damaged, too large or has no visible output. Reports and requests leave out colour codes, window titles and link addresses. The original `.cast` file is kept as recorded, including any keystrokes it holds, and is part of a complete ZIP. (iss-2609120520334220, iss-2612281456466521, iss-2612281456468228, iss-2612281456475118, iss-2612281456475327, iss-2612281456476054, iss-2612281649368846, iss-2612281649383550, iss-2612281649395569, iss-2612292327095476, iss-2612292327106622, iss-2612292357031072, iss-2612300016517148, iss-2612300025510465, iss-2612300025514048, iss-2612300045155737, iss-2612300147327915, iss-2612300248197196)
- Test drafts and code references are refused if they belong to another session, or if a reviewer changes the finding while the answer is being read. Earlier files stay in place. Edits must be complete and unambiguous, output stops at 64 MiB, and a mapping request cannot be written inside the session. (iss-2612281452282739, iss-2612281456400069, iss-2612281456480122, iss-2612281456492396, iss-2612281456494857, iss-2612281622441916, iss-2612292334365899, iss-2612292334369771, iss-2612292357035829, iss-2612300024095449, iss-2612300024097755, iss-2612300035037789, iss-2612300101264682, iss-2612300101267160, iss-2612300111339723, iss-2612300143439978, iss-2612300147316469)
- Terminal import handles long recordings and repeat imports with little extra memory. (iss-2612281452130916, iss-2612281452136232, iss-2612281452141755, iss-2612281452142029, iss-2612281452152133, iss-2612281649413375, iss-2612281649422450, iss-2612281649437524, iss-2612300016517033, iss-2612300016517341)
- Test drafting and code mapping share the evidence lookup across findings, so many findings on a long session do not mean many readings of the whole timeline. (iss-2612281452201684, iss-2612281452202182, iss-2612281452204231, iss-2612281452215278, iss-2612281452217913, iss-2612281452218201, iss-2612281456516449, iss-2612281513022115, iss-2612281629296046, iss-2612281629299612, iss-2612281703350071, iss-2612300124302624)
- `demo`, `transcribe` and `import` check that new evidence fits the timeline's size limits before they save it. `transcribe` also finds the speech model before it converts the audio. (iss-2612281452130289, iss-2612281452153690, iss-2612281452156023, iss-2612281452166624, iss-2612281452168396, iss-2612281452177689, iss-2612281649445677)
- Checks for repeated fields, over-long lists, hidden text and event order add little time, even for a large answer or a long timeline. (iss-2612281452199767, iss-2612281452227523, iss-2612281452249653, iss-2612281452251026, iss-2612281452261052, iss-2612281513020385, iss-2612300004047208, iss-2612300025512882)

### Fixed

- **A failed retry keeps your earlier evidence.** `transcribe` and `analyze -ingest` replace files only once the new ones are complete. A failed run, an empty recording or a cut-off WAV no longer destroys a usable recording, transcript or set of findings. (itd-2612281445280803, iss-2612281452273485, iss-2612281452279423, iss-2612281456434379, iss-2612281456435712, iss-2612281456504881, iss-2612281622457896, iss-2612281622458455)
- **Review decisions are safer.** An answer to an old prompt can no longer override another reviewer's decision, and an input error no longer saves a verdict. If the confirmation cannot be shown, Testimony says whether the decision was saved. (itd-2612281445295177, iss-2612281452274350, iss-2612281452287524, iss-2612281456406113, iss-2612281456484361, iss-2612281622471562)
- **Recording starts and stops cleanly.** The session clock starts after the device check, so first clicks line up with speech. Recorders all get the signal to stop before any waiting begins, and a device that fails to open is reported as that. `demo` now says it captures clicks only, and a missing FFmpeg gives setup advice with or without Homebrew. (itd-2612281445280911, iss-2612281451034532, iss-2612281456412883, iss-2612281456415485, iss-2612281456427518, iss-2612281458018739, iss-2612281513047075, iss-2612281740552722, iss-2612292321367010)
- **Unusable session data is refused.** `merge` refuses repeated utterance IDs. `report` and `analyze` refuse an unknown `src` or an out-of-range time, and `analyze` refuses repeated entry IDs. Earlier versions accepted these files and could misplace events or quotes. The message names the entry to correct. (iss-2612301254577451)
- Testimony refuses a finding, a verdict or a click that would make a session file too large to read back. Before, the write succeeded and the session could no longer be opened. (iss-2612301254588606)
- `transcribe` refuses an `audio.offset.json` with no `offset_seconds`. Before, it used zero, and speech and events could drift apart without a warning. (iss-2612301254587305)
- `record` now says when a recorder stopped before you pressed Ctrl+C, so a shortened recording is not mistaken for a complete one. (iss-2612301254583646)
- **Speech and events line up more precisely.** Small audio offsets are kept, and events on the edge of a time window are included. Words without a time no longer appear at zero or take another word's time. (itd-2612281445293471, iss-2612281452301734, iss-2612281452305703, iss-2612281452306531, iss-2612281456459042, iss-2612281456500532, iss-2612281635191241, iss-2612281641543061, iss-2612281721123133)
- Two commands can no longer change the same session at once, and a report no longer mixes an old timeline with new findings. The second command says the session is busy and exits with status 1. Run it again when the first has finished. (iss-2612281456423609, iss-2612300112529892)
- `analyze -ingest` refuses repeated fields and over-long lists, and stops if the timeline changes while it reads an answer. A finding that cites speech from another tool now gets a message that explains the ID format. The request describes only what ingest accepts. (iss-2609120446224860, iss-2612281452293379, iss-2612281452296347, iss-2612281456499481, iss-2612292327105163, iss-2612292351547761, iss-2612300101257843, iss-2612300121237558)
- `transcribe` checks for missing input, empty models, read-only files and unreadable events before the slow work begins. It handles file names that start with a dash or contain a colon, does not pick a GPU you have hidden, and no longer waits forever on a stalled metadata check. An oversized engine result is refused. (iss-2609120446227509, iss-2612281456446058, iss-2612281456447298, iss-2612281456451959, iss-2612281456456985, iss-2612281622452097, iss-2612281622454611, iss-2612281629255729, iss-2612281629258850, iss-2612292321379834)
- An English-only speech model is refused for any other `-language`, before the audio is processed. Previously it saved an English transcript. Choose a multilingual model such as `large-v3-turbo`. (iss-2612300016529006)
- Model download instructions check the file before installing it, so an interrupted download is not mistaken for a working model. Unusual model names no longer appear inside a command to copy. (iss-2612300002168494, iss-2612300002172205)
- New session folders and libraries can be opened only by your own account. Other accounts could read them before, depending on the parent folder. Folders you already have are not changed. (iss-2612292312541617)
- The demo page loads its replay script only if it matches the expected file. A capture sent to the wrong address now gets an error, where it used to look accepted and record nothing. If you copied the script tag from the guide, copy the new one. (iss-2609120446223000, iss-2609120446224871)
- A flag with a missing value is refused, where it used to take the next flag as its value. A failed write is reported, with the location of anything already saved. Suggested commands quote paths and use the program you ran, and Testimony suggests `merge` only when the timeline is missing. (iss-2612281452297355, iss-2612281452311335, iss-2612281452316553, iss-2612281456356303, iss-2612281456372475, iss-2612281456384578, iss-2612281456386385)
- Exports cannot overwrite a session's own files, even through a linked folder. `merge` and `report` refuse a folder whose `manifest.json` belongs to something else, and say at once if their output is read-only. (iss-2612281456480445, iss-2612292334362036, iss-2612292334364510, iss-2612300112531462, iss-2612300112532436)
- **The installer prints a first command that works.** Its PATH advice handles relative folders, spaces, an older copy of Testimony and tools installed elsewhere. It finds speech tools you already have, runs without a terminal, and still finishes if optional setup fails. (itd-2612281445248811, iss-2612281452326222, iss-2612281457539678, iss-2612281457539822, iss-2612281513039606, iss-2612281513054201, iss-2612290912374950, iss-2612290919050352, iss-2612291354300738, iss-2612300002162057)
- The installer checks its options, tools and folders before it downloads anything. It refuses a release that fails its checksum, provenance or contents check, and leaves your existing copy in place. When it stops, it explains how to build from source. (iss-2612281457510940, iss-2612281457514962, iss-2612281457516026, iss-2612281458007964, iss-2612281458019603, iss-2612290916392405, iss-2612290916402175, iss-2612290916403572, iss-2612290916410614, iss-2612292339061327, iss-2612292339065342, iss-2612300136472110, iss-2612300136484621, iss-2612300136485723)
- Optional FFmpeg setup keeps the media tools you already have, picks the right build for your computer, and no longer accepts a failed or partial signature match on a Mac. (iss-2612281457544590, iss-2612290913330911, iss-2612290919048016, iss-2612292339079550, iss-2612300002164179)
- The installer, links and Go module now use `github.com/intentdriven/Testimony`, so change any script or import that names the old address. The release process now checks the archives, checksums and installer version. The source guide covers a build failure with Go 1.22 on recent Macs. (iss-2612281457521866, iss-2612281457524476, iss-2612281457540090, iss-2612281513036317, iss-2612281513040353)
- **Long recordings need less time and memory.** `demo`, `transcribe`, `merge`, `report` and `analyze` repeat less work for each record. (itd-2612281445307644, iss-2612281452121874, iss-2612281452129832, iss-2612281452162116, iss-2612281452170213, iss-2612281452179794, iss-2612281452182420, iss-2612281452182660, iss-2612281452188102, iss-2612281452198600, iss-2612281452221637, iss-2612281452231527, iss-2612281452239732, iss-2612281452247795, iss-2612281452255504, iss-2612281452257478, iss-2612281452268825, iss-2612281512595509, iss-2612281513005852, iss-2612281513010137, iss-2612281513015494)
- `merge` and `report` use less memory on long timelines, and `report` no longer searches every event for each sentence. Record sizes are measured exactly as they are written. (iss-2612281456509772, iss-2612281456510176, iss-2612281629286098, iss-2612281635184055, iss-2612281649462099, iss-2612281714391544, iss-2612281714397796, iss-2612281746007540, iss-2612281746016596, iss-2612300016517809, iss-2612300113451597)
- The reference pages now state what `analyze -ingest` reads, how quotes are matched, the file size limits, and which transcript fields are optional. (iss-2612300147323443, iss-2612300147326758, iss-2612300147328614, iss-2612300147329716)

## [0.4.0] - 2026-07-24

A second robustness pass over the same capture → analysis pipeline, closing the
defects a multi-round review surfaced after v0.3.0. Every fix carries a
regression test; the review finished with two consecutive passes finding only
nitpicks.

### Fixed

Evidence-record and validation integrity:

- A failed write of `findings.jsonl` (a full disk part-way through) no longer
  leaves a truncated fragment that bricks the file against its own recovery —
  the re-ingest path could not even parse it to overwrite it. The write now rolls
  back to an empty, re-ingestable file.
- `report.md`, the shareable evidence artefact, no longer passes attacker-authored
  text through as live Markdown: an image or link in a transcript quote (e.g. a
  remote-image tracking beacon) is neutralised so it renders as literal text.
- A finding whose verbatim quote consists only of stripped control/bidi
  characters is rejected, rather than passing the quote check against an empty
  string.
- A hand-edited `findings.jsonl` carrying two findings with the same `id` is
  refused on load, naming the line, instead of silently collapsing them under one
  status in the report.
- An interaction whose epoch-millisecond time is astronomically large is refused
  at merge (matching the existing utterance-side bound), rather than producing a
  session span the report can only render as `--:--`.

Robustness against malformed or exchanged sessions:

- `analyze -ingest FILE` and `analyze -out FILE` now go through the same
  symlink/FIFO-refusing guard every other session-artefact read and write uses, so
  a pointer into an untrusted session directory cannot redirect the write out of
  the session or hang the read on a planted FIFO.
- The session's own `audio.wav` is refused when it is a symlink, so a shared
  session cannot redirect transcription at an out-of-session file whose words would
  then land in the (re-shareable) `transcript.jsonl`.
- A missing-vs-unreadable `audio.wav` is distinguished, so a permissions or
  symlink-loop error is no longer misreported as "no audio, run record first".
- A finding id embedded in a `review` error message is sanitised before it reaches
  the terminal, closing an ANSI-escape path through a hand-authored id.
- A derived or persisted audio offset beyond a plausible magnitude is refused at
  `transcribe`, where the bad recording metadata enters, rather than one command
  later at `merge`.

Capture reliability (`record`/`transcribe`, macOS):

- Device enumeration now runs under a timeout, so a wedged capture device or
  driver no longer hangs `record` before it can be interrupted.
- A recorder's captured stderr is bounded, so a device-stall log flood over a long
  session cannot exhaust memory and orphan the recorders.
- Voice-recording conversion writes to a temp file and renames on success, so an
  interrupted or crashed `ffmpeg` never leaves a partial `audio.wav` a later run
  would transcribe as if complete.
- A recorder that had to be force-stopped (it missed the finalisation grace) is
  flagged, so a truncated, unplayable `screen.mp4` is no longer reported as good.

Further adversarial review passes over that same commit closed what it had
itself missed:

- Text sanitisation now strips every invisible Unicode format character (zero
  width space, word joiner, BOM, soft hyphen, the tag block), not only the bidi
  controls — closing the remaining gap between what a terminal or `report.md`
  displays and the bytes actually recorded (invisible-text smuggling).
- A finding quote that sanitises to whitespace alone is rejected like one that
  sanitises to nothing, closing the remaining trivially-satisfied verbatim
  check.
- A recorder that finalised cleanly right at the shutdown grace boundary is no
  longer misclassified as force-stopped — the flag now reflects whether the
  escalation SIGKILL actually terminated it — so a complete, playable recording
  is not reported as truncated with a spurious failure exit.
- Device enumeration no longer relies on the enumeration child being killable:
  a child that survives SIGKILL (a wedged kernel driver) is abandoned with an
  actionable error instead of hanging `record` forever, and a listing that
  completed just as the deadline fired is used rather than discarded. Both
  enumeration paths are now covered by hermetic tests against a fake `ffmpeg`,
  as are the force-stop classification, the derived-offset bound, the
  missing-vs-unreadable audio split, the report code-span escape, the review
  error-path sanitisation, and the atomic-conversion call-site wiring — fixes
  whose tests previously stayed green when the fix was reverted.
- A converted `audio.wav` is written with the operator's umask-masked mode, like
  every other session artefact and the record-side `audio.wav`, rather than the
  temp file's private `0600` or a flat `0644` wider than the umask allows.
- The recorder shutdown no longer hangs on a wedged capture device: the wait
  after the escalation `SIGKILL` is now bounded, so a child pinned in an
  uninterruptible kernel wait is abandoned (and its artefact distrusted) instead
  of stalling the whole sequential shutdown before `record` can finalise its
  outputs and print the follow-up commands.
- Device enumeration survives an unresponsive child rather than hanging on it:
  the wait is structured so an expired deadline always takes effect even when the
  child cannot be reaped, closing a residual hang the first timeout could not.
- The bounded enumeration-output sink honours the `io.Writer` contract on
  overflow, so a flood past its cap can no longer abort the capture of the
  listing partway through.

### Changed

- **Behaviour:** `analyze -ingest` and `analyze -out` now require a regular file
  and reject named pipes, shell process substitution (`-ingest <(…)`), and
  `/dev/stdout`. Use `-ingest -` to read the answer from stdin, and omit `-out` to
  write the request to stdout — the supported equivalents.

## [0.3.0] - 2026-07-22

A robustness release. No new commands: the pipeline gains no surface, but the
existing one no longer accepts malformed or hostile session input in silence.
Every fix below carries a regression test, and the changes were confirmed by a
multi-round review that finished with two consecutive passes finding nothing.

### Fixed

Evidence-record integrity — the report is the artefact of record, so a wrong
number in it is the worst kind of bug:

- A transcript with missing or duplicate utterance `id`s no longer renders every
  event under every utterance. Events attach by position, not by an unvalidated
  id.
- A finding, utterance, interaction, or ASR segment that omits its required time
  is now rejected rather than silently anchored at the session start (`[00:00]`).
  Absent and a genuine zero are distinguished throughout.
- A manifest whose `t0_epoch_ms` is absent or negative is refused wherever a time
  is placed on the session clock — `merge` and `transcribe` alike — instead of
  shifting every event by roughly the whole Unix epoch and reporting success.
- Pre-`t0` times (a recording that predates the manifest anchor) render with a
  signed clock rather than being clamped to `[00:00]`.

Robustness against malformed or exchanged sessions — a session directory is an
exchange unit and may be attacker-authored:

- A symlink or FIFO planted at any session artefact is refused on both the read
  and the write path, rather than redirecting a write or hanging the CLI in
  `open(2)` for ever.
- No writer emits a JSONL line larger than the readers can take back; an
  over-long record is refused at the point of capture and of write, not
  discovered as a permanently unreadable session later.
- `analyze` no longer truncates a findings file on an empty answer, and no longer
  loses a human verdict whose value falls outside the known set.
- Untrusted manifest, transcript, and finding text can no longer inject terminal
  escape sequences or forge document structure; the sanitiser now covers the
  complete Unicode Bidi_Control set.

Resource and process lifecycle:

- `record` and the capture server shut down under a deadline, so a stalled
  connection can no longer hang session finalisation after Ctrl+C.
- A partial write (a full disk) leaves no truncated, unreadable line behind in
  any append path.
- `record` classifies a start-up permission denial correctly instead of
  misreporting it as an unexpected mid-session stop.
- An empty capture address no longer binds the unauthenticated endpoints on
  every network interface.

### Changed

- Validation is stricter at the pipeline's boundaries. Inputs that violate the
  documented session schema — a missing required time, an absent or negative
  anchor, an over-long record — are now refused with a clear error where earlier
  versions accepted them and produced a silently wrong artefact. Well-formed
  sessions, including the bundled sample, are unaffected.

## [0.2.0] - 2026-07-18

### Added

- **`testimony record`** — one-command capture. It starts the recorders and
  writes the session `manifest.json` with the shared `t0` wall-clock anchor, so
  a session is ready for `transcribe` → `merge` → `report` with no hand-noted
  clocks. `-video` opts into screen capture; `-demo` composes the instrumented
  demo app into the same run; non-macOS hosts degrade honestly, recording what
  they can and reporting what they skipped.
- **`testimony analyze`** — host-delegated first-pass analysis. `analyze` emits
  a versioned rubric plus the session timeline as a self-contained prompt any
  assistant can answer; `-ingest` validates that answer against the timeline
  (evidence must exist, quotes must be verbatim, status is forced to
  `unverified`) into `findings.jsonl`. `analyze` holds no API keys and makes no
  network calls.
- **`testimony review`** — records `confirmed` / `rejected` / `duplicate`
  verdicts append-only, never rewriting the original finding; interactive walk
  or non-interactive flags. The report renders findings grouped by status.
- **`transcribe -audio` is now optional** — a session whose `audio.wav` was
  captured in place (by `record`) is reused directly, with no re-conversion.

### Security

- A full hardening pass fixed twelve defects across the codebase, each with a
  regression test: the demo capture server now binds loopback and guards its
  write endpoints against CSRF and DNS-rebinding; JSON bodies are canonicalised
  to one line each; session writers refuse to follow symlinks; untrusted
  transcript, event, and finding text is stripped of terminal-control and
  Unicode bidirectional (Trojan-Source) sequences before it reaches a report or
  a terminal; the analysis ingest read is bounded and a finding's evidence list
  is capped; and the installer pins the ffmpeg publisher's signing key.

### Changed

- **Releases are automated.** Pushing a `vX.Y.Z` tag runs a workflow that
  verifies the pushed commit, cross-compiles the four platform binaries,
  generates `SHA256SUMS`, attaches SLSA build-provenance attestations, and
  publishes the release. The installer verifies the download against the
  release's published checksums and — when the GitHub CLI is present — against
  the build-provenance attestation, so it no longer carries per-release hashes.
- CI adds full-history secret scanning and a workflow-security audit as gates.

## [0.1.0] - 2026-07-17

### Added

- **`testimony demo`** — serves a small instrumented settings app and streams a
  participant's clicks and inputs (normalised interactions with `data-testid`
  selectors, plus the raw rrweb archive) into a fresh session directory.
- **`testimony transcribe`** — turns a voice recording (`.m4a`, `.mov`, `.wav`)
  into a word-aligned `transcript.jsonl` with local speech recognition. It
  extracts 16 kHz mono `audio.wav` via ffmpeg, runs WhisperX (word-level
  timestamps, preferred) or whisper.cpp, and anchors the result to the session
  clock. Audio never leaves the machine.
- **`testimony merge`** — merges `transcript.jsonl` and `interactions.jsonl`
  into one session-relative `timeline.jsonl`.
- **`testimony report`** — renders the timeline as a Markdown record that
  interleaves what was said with what was done, joining each utterance to the
  interface events around it.
- A one-line installer and a checksummed release of static binaries for macOS
  and Linux.

[Unreleased]: https://github.com/intentdriven/Testimony/compare/v0.4.0...HEAD
[0.4.0]: https://github.com/intentdriven/Testimony/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/intentdriven/Testimony/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/intentdriven/Testimony/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/intentdriven/Testimony/releases/tag/v0.1.0
