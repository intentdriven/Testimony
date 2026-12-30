---
id: itd-2612291521091125
slug: alice-tries-testimony-offline-hears-the
spec_id: spc-2612291521498808
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612281443293716]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# Hear and watch an offline sample

## Press Release

> Alice tries Testimony offline, hears the synthetic participant in the sample and watches what they clicked at the moment a sentence begins, without a microphone, account or speech engine. A session with missing recordings explains what Play can do.

## Why This Matters

People need to hear and see the connection between a quote and the action it describes before they decide to capture real evidence. A timeline with no sound can look like broken playback.

## Mechanism

The binary carries two original recordings alongside its synthetic text inputs. The sample command and first visit create an ordinary private session with a transcript, findings, matching narration and a seekable view of the mock. Each player describes its actual media.

## Scope Conditions

- The demonstration uses a synthetic voice and an original settings screen. No microphone, screen sharing or speech installation is necessary to open it. <!-- cond: cond-2612291521494321 -->
- The sample comes from the installed binary and plays on a browser with WAV and VP8 WebM support. Existing sessions keep their files. <!-- cond: cond-2612291521499181 -->

## Acceptance Criteria

- **Given** a fresh local library without speech tools, **when** Alice creates a sample from the command line or the welcome screen, **then** the session contains the example evidence, a playable 82-second narration and a matching seekable local video, and its report links to both recordings.
- **Given** the new sample, **when** Alice selects the sentence at 00:22, **then** they see the nearby Save action and can replay that part of the screen with the matching voice and seek back to earlier actions.
- **Given** a session with neither recording, **when** Alice opens it, **then** the player identifies a silent replay with crossed audio and camera icons, explains that Play advances the timeline without sound and supports a silent Play action.
- **Given** only one recording, **when** Alice opens the session, **then** the player distinguishes available media from missing media and the available controls still work.

## Decisions

The maintainer selects a narrated local replay. A text-only example obscures the link between speech and a click. A network download would lose the offline entry point.

## Audit Notes

Exercise the command, the empty welcome screen, both media endpoints and the player. Check the timing of the synthetic quote and the two Save clicks and keep existing sessions untouched.

<!-- abcd-review: INGESTED receipt=rcp-ab712f969cce -->
Fidelity review — receipt rcp-ab712f969cce (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:35b9b45ac1b0e5cf7274adcfd3826e874c23f39f0dd259904e2c691f6d6a3eaa
Input attestations: diff:d48237e to local worktree including untracked files, binary git diffs for cited paths and the two bundled recordings in sorted order@sha256:e566236273b88286bae13b72ba81d590f740cfc5410b99192f9366fc79215ad5; snapshot:Contents of cited paths and the two bundled recordings in sorted path order@sha256:2c02325f85ec3a856614cc1c33bd79cc3d64a3f20718a6c49f523c412ad04938;

Acceptance rollup: MET 4 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: The command line and the welcome button both call the same offline sample creator. With no speech tools it builds a 20-entry timeline, includes five findings and links both recordings from the report. The browser plays both 82-second tracks and seeks through the video.
  evidence: cmd/testimony/main.go:18 — "os.Exit(cli.Run(os.Args[1:]))"
  evidence: internal/cli/cli.go:166 — "summary, err := createSample(*out)"
  evidence: internal/cli/sample.go:12 — "result, err := sample.Create(root)"
  evidence: internal/cli/cli.go:152 — "webui.Run(opts, outputView(terminal(os.Stdout), false).uiBanner)"
  evidence: internal/webui/assets/app.js:119 — "const result = await api('sample', {method: 'POST'})"
  evidence: internal/webui/server.go:138 — "mux.HandleFunc("POST /api/sample", lib.sample)"
  evidence: internal/webui/library.go:61 — "result, err := sample.Create(l.opts.Root)"
  evidence: internal/sample/sample.go:68 — "for _, file := range []string{session.AudioFile, session.ScreenWebMFile}"
  evidence: internal/sample/sample.go:77 — "md, err := report.Render(stage, report.DefaultWindow)"
  evidence: internal/cli/getting_started_test.go:240 — "t.Setenv("PATH", "")"
  evidence: internal/cli/getting_started_test.go:278 — "!strings.Contains(string(report), "[Audio] (audio.wav)") || !strings.Contains(string(report), "[Screen recording] (screen.webm)")"
  evidence: internal/webui/library_test.go:151 — "!view.Merged || len(view.Timeline) != 20 || !view.Audio || !view.Video || view.CanTranscribe"
  evidence: internal/webui/library_test.go:167 — "len(view.Findings) != 5"
  evidence: internal/webui/testdata/browser/checks.js:798 — "Math.abs(movie.duration - 82) < 0.01"
  evidence: internal/webui/testdata/browser/checks.js:799 — "voice.duration === 82 && movie.videoWidth > 0"
  evidence: internal/webui/testdata/browser/checks.js:818 — "(await background(51)) - dark > 100 && (await background(19.2)) - dark > 100"
- ac-2 — MET: Selecting the sentence at 00:22 reveals the second Save click at 24.1 seconds. Replay clip starts at 19.5 seconds and aligns narration with the video. Watch screen opens the full recording so Alice can seek back to the first Save at 19.2 seconds.
  evidence: examples/sample-session/transcript.jsonl:4 — ""id":"utt-004","t0":22,"t1":28"
  evidence: examples/sample-session/manifest.json:6 — ""t0_epoch_ms": 1784300400000"
  evidence: examples/sample-session/interactions.jsonl:4 — ""t":1784300424100,"kind":"click","selector":"[data-testid=save-btn]","text":"Save""
  evidence: internal/webui/library_test.go:164 — "save.ID != "ev-003" || save.T != 19.2 || save.Payload["text"] != "Save""
  evidence: internal/webui/assets/timeline.js:237 — "closeReplay = replay({audio: hasAudio(), offset}, path, now, entry, Number(speed.value))"
  evidence: internal/webui/assets/replay.js:54 — "const target = video.currentTime - session.offset"
  evidence: internal/webui/testdata/browser/checks.js:785 — "click('entry-utt-004')"
  evidence: internal/webui/testdata/browser/checks.js:786 — "get('jump-ev-004')?.innerText.includes('Save')"
  evidence: internal/webui/testdata/browser/checks.js:794 — "!voice.paused && !voice.muted && Math.abs(voice.currentTime - movie.currentTime) < 0.3"
  evidence: internal/webui/testdata/browser/checks.js:798 — "+slider.min === 19.5 && +slider.max < 31"
  evidence: internal/webui/testdata/browser/checks.js:802 — "click('watch-screen')"
  evidence: internal/webui/testdata/browser/checks.js:818 — "(await background(19.2)) - dark > 100"
- ac-3 — MET: A timeline with neither recording shows Silent replay and crossed speaker and camera icons. The player explains that Play advances the timeline without sound. The browser check starts and pauses that silent timeline and observes the playhead move.
  evidence: internal/webui/assets/timeline.js:336 — "const label = sound ? (session.video ? 'Audio and video' : 'Audio only') : 'Silent replay'"
  evidence: internal/webui/assets/timeline.js:337 — "icon(sound ? 'sound' : 'soundOff', 16)"
  evidence: internal/webui/assets/timeline.js:338 — "icon(session.video ? 'video' : 'videoOff', 16)"
  evidence: internal/webui/assets/ui.js:25 — "soundOff: 'M3 3l18 18M9.5 7"
  evidence: internal/webui/assets/ui.js:27 — "videoOff: 'M3 3l18 18M9 6"
  evidence: internal/webui/assets/timeline.js:333 — "Play advances the timeline without sound."
  evidence: internal/webui/testdata/browser/checks.js:838 — "checkMedia(false, false)"
  evidence: internal/webui/testdata/browser/checks.js:840 — "+get('seek').value > 0.05, 'silent playback without any recordings'"
  evidence: internal/webui/testdata/browser/checks.js:859 — "get('play').getAttribute('aria-label') === 'Play silent timeline'"
- ac-4 — MET: Audio alone keeps Play and hides Watch screen. When video is the only playable recording, the camera icon and Watch screen remain available. The browser exercises audio playback, then separately verifies silent timeline and video playback with invalid audio timing and a damaged WAV. Neither video replay offers unavailable narration.
  evidence: internal/webui/library.go:127 — "if video, _ := openVideo(dir); video != nil"
  evidence: internal/webui/assets/timeline.js:110 — "const hasAudio = () => !!audio && !audio.error"
  evidence: internal/webui/assets/timeline.js:354 — "button('watch-screen', 'Watch screen recording from playhead'"
  evidence: internal/webui/assets/timeline.js:237 — "closeReplay = replay({audio: hasAudio(), offset}, path, now, entry, Number(speed.value))"
  evidence: internal/webui/assets/replay.js:10 — "const voice = session.audio ? el('audio') : null"
  evidence: internal/webui/assets/replay.js:24 — "'clip-controls row', toggle, time, slider, voice && narration"
  evidence: internal/webui/video_test.go:84 — "check(mp4, "video/mp4")"
  evidence: internal/webui/testdata/browser/checks.js:524 — "prompts === 3 && !get('watch-screen')"
  evidence: internal/webui/testdata/browser/checks.js:554 — "checkMedia(true, false)"
  evidence: internal/webui/testdata/browser/checks.js:556 — "+get('seek').value > 0, 'listening without a screen API'"
  evidence: internal/webui/testdata/browser/checks.js:1150 — "location.search === '?offset' || location.search === '?damaged'"
  evidence: internal/webui/testdata/browser/checks.js:1159 — "document.querySelector('#notice').textContent.includes('Unable to play audio.wav')"
  evidence: internal/webui/testdata/browser/checks.js:1162 — "checkMedia(false, true)"
  evidence: internal/webui/testdata/browser/checks.js:1165 — "+get('seek').value > 0.06, 'silent timeline with an unusable recording'"
  evidence: internal/webui/testdata/browser/checks.js:1167 — "get('movie')?.currentTime > 0.18 && !get('movie').paused, 'watching without audio'"
  evidence: internal/webui/testdata/browser/checks.js:1168 — "!get('narration') && !document.querySelector('dialog audio')"

Gap audit:
- honoured:
  - Alice can make a local sample from the command line or welcome screen without an account, a microphone or an installed speech engine.
    evidence: internal/cli/sample.go:12 — "result, err := sample.Create(root)"
    evidence: internal/webui/library.go:61 — "result, err := sample.Create(l.opts.Root)"
    evidence: examples/sample.go:11 — "//go:embed sample-media/audio.wav sample-media/screen.webm"
  - The quoted words, Save action and narrated screen share the same session clock.
    evidence: internal/webui/testdata/browser/checks.js:1390 — "+get('seek').value === 22 && get('entry-utt-004').querySelector('mark')"
    evidence: internal/webui/testdata/browser/checks.js:1392 — "get('nearby')?.innerText.includes('00:24') && get('jump-ev-004')?.innerText.includes('Save')"
    evidence: internal/webui/testdata/browser/checks.js:794 — "!voice.paused && !voice.muted && Math.abs(voice.currentTime - movie.currentTime) < 0.3"
  - The player explains what Play does and identifies which recordings are available.
    evidence: internal/webui/assets/timeline.js:344 — "status.title = (sound ? 'Play starts the audio.' : hint.textContent)"
    evidence: internal/webui/assets/timeline.js:346 — "status.setAttribute('aria-label', label + '. ' + status.title)"
    evidence: internal/webui/testdata/browser/checks.js:770 — "icons.length === 2 && icons[0].classList.contains('missing') === !audio"
    evidence: internal/webui/testdata/browser/checks.js:771 — "icons[1].classList.contains('missing') === !video"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612291521494321 — survived: The sample combines synthetic speech with the project’s settings demo. The welcome action opens the embedded recordings without microphone access, screen sharing or speech setup.
  evidence: examples/sample.go:6 — "Sample includes the six text inputs and two synthetic recordings."
  evidence: internal/demo/assets/index.html:108 — "< button class="btn" data-testid="save-btn">Save< /button>"
  evidence: examples/sample-session/manifest.json:11 — "mirrors the demo app's intentional save-feedback flaw."
  evidence: internal/sample/sample_test.go:46 — "if err != nil || !bytes.Equal(in, b)"
  evidence: internal/webui/library_test.go:141 — "t.Setenv("PATH", "")"
  evidence: internal/webui/testdata/browser/checks.js:1335 — "get('entry-utt-001'), 'sample without a speech model'"
- cond-2612291521499181 — survived: The executable embeds the WAV and VP8 WebM files. Both local endpoints serve byte ranges, and the browser decodes both streams. Each run prepares a separate directory and publishes it in one rename. Repeated creation preserves the earlier session and its edited report.
  evidence: examples/sample.go:11 — "//go:embed sample-media/audio.wav sample-media/screen.webm"
  evidence: internal/sample/sample.go:27 — "return create(root, examples.Sample)"
  evidence: internal/sample/sample.go:37 — "stage, err := os.MkdirTemp(root, ".sample-")"
  evidence: internal/sample/sample.go:86 — "if err := os.Rename(stage, dir); err != nil"
  evidence: internal/webui/library_test.go:155 — ""/audio": "RIFF", "/video":"
  evidence: internal/webui/library_test.go:160 — "w.Code != http.StatusPartialContent || w.Body.String() != header"
  evidence: internal/webui/testdata/browser/checks.js:799 — "voice.duration === 82 && movie.videoWidth > 0"
  evidence: internal/cli/getting_started_test.go:310 — "string(b) != "local notes""
<!-- abcd-review-end receipt=rcp-ab712f969cce -->
