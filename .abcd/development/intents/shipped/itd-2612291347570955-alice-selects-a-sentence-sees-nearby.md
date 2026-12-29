---
id: itd-2612291347570955
slug: alice-selects-a-sentence-sees-nearby
spec_id: spc-2612291347588394
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612281445293471, itd-2612281446377500, itd-2612290948225168]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# See what happened while a participant spoke

## Press Release

> Alice selects a sentence, sees nearby clicks and terminal output, and can jump to each event. With explicit permission they can also record a local video of a mock and replay the moments around a sentence without repeating the action.

## Why This Matters

A timestamp alone is difficult to interpret. A visible action target or the screen at the moment of a comment helps a reviewer check what happened. Running an old mock again can produce a different result or repeat an unwanted action.

## Mechanism

The same speech window as the report identifies nearby events on the shared session clock. A separate optional recording of the chosen surface lets a reviewer watch the result in context. Captured images do not run the original mock.

## Scope Conditions

- Click targets come from an instrumented app or an imported log. A terminal recording supplies output. Neither a screen recording nor audio by itself supplies semantic click targets. <!-- cond: cond-2612291347589836 -->
- Visual capture requires a supported browser, a surface chosen by the operator and the participant’s consent. Testing uses synthetic media and existing session formats on a single computer. <!-- cond: cond-2612291347583716 -->

## Acceptance Criteria

- **Given** a transcript and a saved event stream, **when** Alice selects a sentence, **then** nearby actions appear beneath it with times and a target or terminal output, and a jump selects the correct original event even across filters and pages.
- **Given** a recording without visual consent or without browser support, **when** Alice records audio, **then** the browser makes no display request and ordinary recording and review continue to work.
- **Given** explicit visual capture and a chosen surface, **when** Alice stops and saves, **then** a separate local video accompanies the narration and the interface provides recovery if saving fails.
- **Given** a saved screen recording, **when** Alice replays a sentence or its nearby action, **then** a short clip plays on the session clock without running mock code and they can stop playback and return to the evidence.

## Decisions

The maintainer chooses local video for fidelity and direct actions beneath a selected sentence. Reconstructing a page from snapshots requires sanitisation and cannot reliably reproduce a custom renderer.

## Audit Notes

Use the installed command with synthetic evidence and browser checks.

<!-- abcd-review: INGESTED receipt=rcp-19f106c901f6 -->
Fidelity review — receipt rcp-19f106c901f6 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:34129594739e12df8c8a0aa66de897b98151323d6ec303c3eb74686dab6ea12b
Input attestations: diff:d48237e to local worktree including untracked files, binary git diffs for cited paths in sorted order@sha256:e6529020a13f5bde82bb98995d3a72e528cb39ece28495464f9d0749d52f3569; snapshot:Contents of cited paths in sorted path order@sha256:4018baba3b24d2c9d02a215106ff3c4e0044c4010c92edc315d9edef8b936aa7;

Acceptance rollup: MET 4 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: The workspace uses the report’s inclusive speech window to list timed actions below the selected sentence. Jump pauses playback, clears filters and focuses the chosen row by its original position. The browser check distinguishes two simultaneous clicks on opposite sides of a page boundary and jumps to the terminal output at the end of the window.
  evidence: internal/webui/assets/app.js:400 — "player = timeline(s, path, strip, left);"
  evidence: internal/webui/library.go:155 — "lo, hi := timeline.WindowBounds(e.T, timeline.SpeechEnd(*e), report.DefaultWindow)"
  evidence: internal/webui/assets/timeline.js:200 — "if (!collapse && entry.src === 'speech') showNearby(entry, item);"
  evidence: internal/webui/assets/timeline.js:97 — "const link = button('jump-' + event.id, 'Jump to ' + label, 'nearby-action', () => jump(event),"
  evidence: internal/webui/assets/timeline.js:280 — "item.after(group);"
  evidence: internal/webui/assets/timeline.js:220 — "if (playing) pause();"
  evidence: internal/webui/assets/timeline.js:221 — "const index = entries.indexOf(event);"
  evidence: internal/webui/assets/timeline.js:227 — "visible[index % pageSize].focus({preventScroll: true});"
  evidence: internal/webui/testdata/browser/checks.js:847 — "check(group?.previousElementSibling === get('entry-utt-001') && !get('entry-ev-100'),"
  evidence: internal/webui/testdata/browser/checks.js:850 — "group.innerText.includes('#save') && group.innerText.includes('/settings') &&"
  evidence: internal/webui/testdata/browser/checks.js:851 — "group.innerText.includes('Saved [OK]') && !group.innerText.includes('[31m') && !group.innerText.includes('Too '),"
  evidence: internal/webui/testdata/browser/checks.js:861 — "check(get('entry-ev-100') === document.activeElement && get('entry-ev-100').getAttribute('aria-current') === 'true' &&"
  evidence: internal/webui/testdata/browser/checks.js:862 — "+get('seek').value === 0.1 && !get('entry-ev-101') && !get('search-timeline').value &&"
  evidence: internal/webui/testdata/browser/checks.js:863 — "get('filter-all').getAttribute('aria-pressed') === 'true'"
  evidence: internal/webui/testdata/browser/checks.js:867 — "check(get('entry-ev-101') === document.activeElement && get('entry-ev-101').getAttribute('aria-current') === 'true',"
  evidence: internal/webui/testdata/browser/checks.js:873 — "click('jump-ev-102');"
  evidence: internal/webui/testdata/browser/checks.js:875 — "check(output === document.activeElement && output.innerText.includes('Saved [OK]') && !output.innerText.includes('[31m') &&"
  evidence: internal/webui/testdata/browser/checks.js:876 — "+get('seek').value === 5.4"
- ac-2 — MET: The recording dialog asks for a display only if the browser supports capture and the operator selects the sharing option. The browser checks show that leaving the option off makes no display request and that a browser without the display API records, saves and plays microphone audio.
  evidence: internal/webui/assets/app.js:100 — "capture(record, created);"
  evidence: internal/webui/assets/screen.js:6 — "if (navigator.mediaDevices?.getDisplayMedia && window.MediaRecorder?.isTypeSupported) {"
  evidence: internal/webui/assets/capture.js:134 — "This browser supports audio only."
  evidence: internal/webui/assets/capture.js:203 — "if (format && share.checked) {"
  evidence: internal/webui/assets/capture.js:206 — "display = await shareWindow();"
  evidence: internal/webui/assets/capture.js:213 — "const tracks = await navigator.mediaDevices.getUserMedia({audio: {channelCount: 1}});"
  evidence: internal/webui/testdata/browser/checks.js:547 — "Object.defineProperty(camera, 'getDisplayMedia', {value: undefined, configurable: true});"
  evidence: internal/webui/testdata/browser/checks.js:550 — "check(!get('record-screen') && document.querySelector('.media').innerText.includes('audio only'),"
  evidence: internal/webui/testdata/browser/checks.js:552 — "await recordAndSave(380);"
  evidence: internal/webui/testdata/browser/checks.js:553 — "await waitFor(() => get('transcribe') && !get('play').disabled, 'audio without display capture');"
  evidence: internal/webui/testdata/browser/checks.js:554 — "checkMedia(true, false);"
  evidence: internal/webui/testdata/browser/checks.js:556 — "await waitFor(() => +get('seek').value > 0, 'listening without a screen API');"
  evidence: internal/webui/testdata/browser/checks.js:384 — "check(!display, 'Audio capture requested the display without consent');"
  evidence: internal/webui/testdata/browser/checks.js:386 — "await waitFor(() => get('transcribe'), 'saving microphone audio');"
  evidence: internal/webui/testdata/browser/checks.js:1497 — "await waitFor(() => get('transcribe') && !get('play').disabled, 'saved recording');"
  evidence: internal/webui/testdata/browser/checks.js:1508 — "await waitFor(() => +get('seek').value > 0.1, () => {"
- ac-3 — MET: The browser starts the chosen video alongside the microphone and sends separate files to the local session handler. A failed save offers a WAV and a video for download and allows a retry. The browser check compares every byte of the recovered video with the saved copy and verifies both recordings share the original session start.
  evidence: internal/webui/assets/capture.js:255 — "source.connect(recorder).connect(context.destination);"
  evidence: internal/webui/assets/capture.js:257 — "const endVideo = display && startVideo(display, format, stop);"
  evidence: internal/webui/assets/capture.js:340 — "files.append('audio', audio, 'speech.pcm');"
  evidence: internal/webui/assets/capture.js:341 — "if (video) files.append('video', video, recordingName(video));"
  evidence: internal/webui/server.go:134 — "mux.HandleFunc("POST /api/sessions", lib.create)"
  evidence: internal/webui/import.go:85 — "err = session.Publish(dir, stage, append(files, session.ManifestFile)...)"
  evidence: internal/webui/assets/capture.js:378 — "if (video) offerDownload('rescue-video', 'Download video', video, recordingName(video));"
  evidence: internal/webui/assets/capture.js:381 — "offerDownload('rescue-recording', 'Download WAV', backup, 'recording.wav');"
  evidence: internal/webui/testdata/browser/checks.js:627 — "await waitFor(() => get('rescue-video') && get('rescue-recording'), 'both recovery downloads');"
  evidence: internal/webui/testdata/browser/checks.js:645 — "check(screen.ok && media.length > 300 && media.length === rescue.length && media.every((b, i) => b === rescue[i]),"
  evidence: internal/webui/testdata/browser/checks.js:457 — "check(detail.manifest.t0_epoch_ms === epoch && detail.audio && detail.video && !detail.interactions,"
  evidence: internal/webui/video_test.go:39 — "if info, err := os.Lstat(file); err != nil || info.Mode() != 0600 {"
- ac-4 — MET: Both replay buttons open a local video at the selected interval. The player aligns narration using the signed audio offset and pauses at the end of the clip. The browser checks a changed frame, both clip intervals, an offset recording and video playback when the narration file cannot be read. Closing stops playback, releases the media and preserves the sentence and its actions.
  evidence: internal/webui/assets/timeline.js:110 — "const hasAudio = () => !!audio && !audio.error;"
  evidence: internal/webui/assets/timeline.js:237 — "closeReplay = replay({audio: hasAudio(), offset}, path, now, entry, Number(speed.value));"
  evidence: internal/webui/assets/replay.js:10 — "const voice = session.audio ? el('audio') : null;"
  evidence: internal/webui/assets/timeline.js:253 — "button('replay-' + entry.id, 'Replay clip', 'text-btn', () => watch(entry)"
  evidence: internal/webui/assets/timeline.js:265 — "() => watch(event), icon('play', 16));"
  evidence: internal/webui/library.go:168 — "lo, hi := timeline.WindowBounds(e.T, e.T, report.DefaultWindow)"
  evidence: internal/webui/assets/replay.js:26 — "let [start, end] = entry?.payload.window ?? [0, Infinity];"
  evidence: internal/webui/assets/replay.js:54 — "const target = video.currentTime - session.offset;"
  evidence: internal/webui/assets/replay.js:72 — "if (video.currentTime >= end) {"
  evidence: internal/webui/assets/replay.js:73 — "if (playing) pause();"
  evidence: internal/webui/assets/replay.js:161 — "video.src = '/api/' + path + '/video';"
  evidence: internal/webui/testdata/browser/checks.js:673 — "clip.currentTime < 4.1 && +slider.min === 1.6 && +slider.max === 7"
  evidence: internal/webui/testdata/browser/checks.js:675 — "check(ctx.getImageData(8, 8, 1, 1).data[1] > 80"
  evidence: internal/webui/testdata/browser/checks.js:695 — "await waitFor(() => clip.paused && clip.currentTime >= 6.99 && voice.paused, 'automatic clip stop');"
  evidence: internal/webui/testdata/browser/checks.js:700 — "check(clip.paused && voice.paused, 'Sound or video continued during dismissal');"
  evidence: internal/webui/testdata/browser/checks.js:702 — "check(!clip.hasAttribute('src') && !voice.hasAttribute('src') && get('nearby') && +get('seek').value === 4.1,"
  evidence: internal/webui/testdata/browser/checks.js:706 — "check(Math.abs(+get('clip-seek').min - (view.timeline[0].t - 2.5)) < 0.001 &&"
  evidence: internal/webui/testdata/browser/checks.js:707 — "Math.abs(+get('clip-seek').max - (view.timeline[0].t + 2.5)) < 0.001"
  evidence: internal/webui/testdata/browser/checks.js:759 — "return video && audio && !audio.paused && Math.abs(video.currentTime - audio.currentTime - 1.25) < 0.3;"
  evidence: internal/webui/testdata/browser/checks.js:1167 — "await waitFor(() => get('movie')?.currentTime > 0.18 && !get('movie').paused, 'watching without audio');"
  evidence: internal/webui/testdata/browser/checks.js:1168 — "check(!get('narration') && !document.querySelector('dialog audio'),"

Gap audit:
- honoured:
  - The `ui` command serves the recording and timeline modules through the same handler that the browser checks exercise.
    evidence: cmd/testimony/main.go:18 — "os.Exit(cli.Run(os.Args[1:]))"
    evidence: internal/cli/cli.go:152 — "if err := webui.Run(opts, outputView(terminal(os.Stdout), false).uiBanner); err != nil {"
    evidence: internal/webui/server.go:47 — "NewHandler(opts, host)"
    evidence: internal/webui/server.go:116 — ""timeline.js", "findings.js", "capture.js", "mic.js", "screen.js", "webm.js", "replay.js""
    evidence: internal/webui/testdata/browser/browser_test.go:163 — "app := webui.NewHandler(webui.Options{Root: root"
    evidence: cmd/testimony/ui_test.go:82 — "for path, want := range map[string]string{"/": "< title>Testimony< /title>", "/api/sessions": `"sessions":[]`} {"
  - Selecting a sentence shows nearby clicks and terminal output. Each action links back to its own event, including entries with identical times.
    evidence: internal/report/report.go:20 — "const DefaultWindow = 2.5"
    evidence: internal/webui/assets/timeline.js:262 — "const link = actionLink(event, jump);"
    evidence: internal/webui/assets/timeline.js:226 — "seek(event.t, index);"
    evidence: internal/webui/testdata/browser/checks.js:849 — "check(group.innerText.includes('Save') && group.innerText.includes('00:00') &&"
    evidence: internal/webui/testdata/browser/checks.js:851 — "group.innerText.includes('Saved [OK]') && !group.innerText.includes('[31m') && !group.innerText.includes('Too '),"
    evidence: internal/webui/testdata/browser/checks.js:867 — "check(get('entry-ev-101') === document.activeElement && get('entry-ev-101').getAttribute('aria-current') === 'true',"
  - With permission, a chosen tab or window is saved locally as a separate recording alongside the microphone. Both files can be recovered after a failed save.
    evidence: internal/webui/assets/screen.js:18 — "const stream = await navigator.mediaDevices.getDisplayMedia({"
    evidence: internal/webui/assets/screen.js:19 — "audio: false, video: {frameRate: {max: 30}, width: {max: 1920}},"
    evidence: internal/webui/import.go:140 — "if err := savePart(stage, file, src); err != nil {"
    evidence: internal/webui/import.go:148 — "if seen["video"] && !seen["audio"] {"
    evidence: internal/webui/testdata/browser/checks.js:627 — "await waitFor(() => get('rescue-video') && get('rescue-recording'), 'both recovery downloads');"
    evidence: internal/webui/testdata/browser/checks.js:648 — "check(view.video && view.audio && view.timeline[0].t > 3.9 && view.timeline[0].t < 5,"
  - Replay shows recorded frames and plain text without loading the original application or repeating an action. Dismissing the clip returns to the evidence.
    evidence: internal/webui/server.go:137 — "mux.HandleFunc("GET /api/sessions/{id}/video", lib.withSession(lib.video))"
    evidence: internal/webui/video.go:59 — "http.ServeContent(w, r, filepath.Base(f.Name()), time.Time{}, f)"
    evidence: internal/webui/assets/replay.js:8 — "const video = control('video', 'movie', 'Recorded screen');"
    evidence: internal/webui/assets/replay.js:166 — "dialog.append(el('p', 'clip-caption', el('time', 'small', clock(entry.t)),"
    evidence: internal/webui/assets/ui.js:56 — "else if (typeof part === 'string' || typeof part === 'number') node.append(String(part));"
    evidence: internal/webui/testdata/browser/checks.js:675 — "check(ctx.getImageData(8, 8, 1, 1).data[1] > 80"
    evidence: internal/webui/testdata/browser/checks.js:702 — "check(!clip.hasAttribute('src') && !voice.hasAttribute('src') && get('nearby') && +get('seek').value === 4.1,"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612291347589836 — survived: Only saved event rows supply actions. The recording form accepts an optional interaction log and the terminal importer supplies output events. A recorded session saved without its log contains both media files and no interactions.
  evidence: internal/webui/assets/capture.js:286 — "Choose a Testimony interaction log from the same session to show clicks alongside speech."
  evidence: internal/cast/cast.go:35 — "const OutputKind = timeline.TerminalOutputKind"
  evidence: internal/webui/assets/timeline.js:245 — "events ??= entries.filter(e => e.src === 'event');"
  evidence: internal/webui/assets/timeline.js:93 — "const parts = [text, selector, route].filter(s => typeof s === 'string' && s);"
  evidence: internal/webui/library.go:175 — "e.Payload["text"] = session.SafeTextLines(e.DisplayText())"
  evidence: internal/webui/testdata/browser/checks.js:621 — "kind: 'click', text: 'Save', route: '#general'"
  evidence: internal/webui/testdata/browser/checks.js:457 — "check(detail.manifest.t0_epoch_ms === epoch && detail.audio && detail.video && !detail.interactions,"
  evidence: internal/webui/terminal_display_test.go:26 — "data.Timeline[2].Payload["text"] != "Path\nDone" ||"
- cond-2612291347583716 — survived: Participant consent remains the operator’s responsibility. Capture requires explicit selection and a supported browser returning a single tab or window. The local checks use a synthetic microphone and a generated canvas, reject a monitor and verify a fresh choice for each recording.
  evidence: docs/how-to/use-the-local-interface.md:40 — "1. Obtain [consent] (../explanation/privacy.md#consent) and select **Record**."
  evidence: internal/webui/assets/capture.js:133 — "Only share with permission. Everything visible is saved locally, up to 512 MiB."
  evidence: internal/webui/assets/screen.js:23 — "if (!['browser', 'window'].includes(track?.getSettings().displaySurface) || stream.getTracks().length !== 1) {"
  evidence: internal/webui/testdata/browser/browser_test.go:95 — "prefs := \`user_pref("media.navigator.streams.fake", true);"
  evidence: internal/webui/testdata/browser/browser_test.go:163 — "app := webui.NewHandler(webui.Options{Root: root"
  evidence: internal/webui/testdata/browser/checks.js:572 — "const stream = frame.captureStream(20);"
  evidence: internal/webui/testdata/browser/checks.js:591 — "check(!get('record-screen').checked && !micCalls, 'Visual consent was carried to a new recording');"
  evidence: internal/webui/testdata/browser/checks.js:601 — "await waitFor(() => track?.readyState === 'ended' && !get('start-recording').disabled, 'refusing the entire desktop');"
  evidence: internal/webui/testdata/browser/checks.js:606 — "micCalls === 1 && displayOptions.audio === false && get('record-screen').disabled"
<!-- abcd-review-end receipt=rcp-19f106c901f6 -->
