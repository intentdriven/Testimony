---
id: itd-2612290948225168
slug: alice-opens-testimony-on-this-computer
spec_id: spc-2612290949110170
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612281446367122, itd-2612281446377500, itd-2612281446379396]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# Start and review a local session at a comfortable size

## Press Release

> Alice opens Testimony on this computer, recognises what to do next and checks a finding against the participant’s own words. They can read the evidence in light or dark, enlarge it or use a keyboard without losing the action they need. “I can try the sample straight away and keep my place while I review,” says Alice.

## Why This Matters

On a narrow screen the sample invitation extends past the right edge. A reviewer needs to reach playback, see the source of a claim and recover a recording even when text is enlarged.

## Mechanism

A single set of visual rules separates reading surfaces from controls and gives each state a word and a shape. If it works, a reviewer can enlarge the text, open the saved evidence, make an explicit decision and find their place again without scrolling sideways. All application assets travel inside the executable.

## Scope Conditions

- Testimony and the browser run on the same computer. The sample uses only bundled, synthetic evidence. Recording and transcription retain their existing requirements. <!-- cond: cond-2612290949117108 -->
- Checks cover desktop and narrow browser windows from 320 CSS pixels, light and dark appearances and a doubled text size. A narrow window models layout only. Device microphones and native clients are outside this change. <!-- cond: cond-2612290949111928 -->

## Acceptance Criteria

- **Given** an empty library without a speech model or internet access, **when** Alice opens the local interface, **then** they can identify and start the sample, recording and import paths without any automatic capture or write.
- **Given** a sample or a saved session, **when** Alice opens a finding, **then** they can see the cited words and nearby events, return to the finding, distinguish a pending decision from a saved one and export the same report as the command line.
- **Given** a narrow window or larger text, **when** Alice reviews a session or recovers a failed recording, **then** controls and readable copy stay within the view, scroll vertically when necessary and have touch targets of at least 44 CSS pixels.
- **Given** light and dark display preferences, **when** Alice works through a session using the keyboard, **then** text and status labels have sufficient contrast, focus stays visible and dialogs return it to an available control.

## Decisions

The library, capture and review intents define what the interface does. This intent covers finding and using those capabilities under different viewing conditions. The maintainer selects a welcoming start followed by a focused session workspace. A library-first view gives empty rows too much weight. A single-finding view adds steps when comparing evidence. The chosen view uses the bundled sample for the invitation and pairs the timeline with the findings once a session opens.

## Audit Notes

The review compares the built interface against the observable checks above.

<!-- abcd-review: INGESTED receipt=rcp-e640dab88d9a -->
Fidelity review — receipt rcp-e640dab88d9a (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:97467c8eba0998692f4151d1e3f647bf92a6afbbdaf22c378546acde0719d16e
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:4d162ea34200a1805f7978b6cffb134f3c3c4fac3776405efefc72578c190b64; snapshot:Local working files cited in this review, each once in sorted path order@sha256:6319c20c1c602a0ed14a0b7da50679a0339929a9deeded9c1e49109b8d89fcbe;

Acceptance rollup: MET 4 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: The welcome screen offers Import, Record and a preview of the bundled sample. Opening and dismissing the import dialog leaves the library empty. The sample starts on request without a model, and the microphone requires a separate Start recording action.
  evidence: internal/webui/assets/app.js:245 — "start(false, 'welcome-'), start(true, 'welcome-')"
  evidence: internal/webui/assets/app.js:235 — "button('explore-sample', action, 'sample-link', createSample,"
  evidence: internal/webui/assets/capture.js:123 — "button('start-recording', 'Start recording', 'btn record', begin,"
  evidence: internal/webui/testdata/browser/checks.js:201 — "check(!(await (await fetch('/api/sessions')).json()).sessions.length,"
  evidence: internal/webui/testdata/browser/checks.js:399 — "await waitFor(() => get('entry-utt-001'), 'sample without a speech model');"
- ac-2 — MET: Selecting a finding clears the timeline filter, highlights the cited words among nearby events and keeps the finding open for review. Labels and symbols distinguish decisions. The browser and command line use the same report renderer, and the sample export matches the saved report byte for byte.
  evidence: internal/webui/assets/timeline.js:359 — "filter = 'all';"
  evidence: internal/webui/testdata/browser/checks.js:454 — "+get('seek').value === 22 && get('entry-utt-004').querySelector('mark')"
  evidence: internal/webui/testdata/browser/checks.js:232 — "if (large) click('mobile-findings');"
  evidence: internal/webui/assets/findings.js:4 — "unverified: 'To review', confirmed: 'Confirmed', rejected: 'Rejected', duplicate: 'Duplicate',"
  evidence: internal/webui/testdata/browser/checks.js:474 — "report.includes('Confirmed (2)') && report.includes('Unverified (1)')"
  evidence: internal/webui/library.go:198 — "md, err := report.Render(dir, report.DefaultWindow)"
  evidence: internal/cli/cli.go:231 — "md, err := report.Render(sess, *window)"
  evidence: internal/webui/library_test.go:162 — "report.Body.String() != string(saved)"
- ac-3 — MET: The workspace and evidence lists scroll vertically. The narrow and enlarged layouts keep the review controls within the window. The browser checks measure target dimensions against 44 CSS pixels and check horizontal overflow, including the recovery dialog after a failed save.
  evidence: internal/webui/assets/app.css:43 — "--control: 44px;"
  evidence: internal/webui/assets/app.css:149 — "flex-direction: column; overflow-y: auto;"
  evidence: internal/webui/assets/app.css:339 — "overflow-y: auto; flex: 1; min-height: 0;"
  evidence: internal/webui/testdata/browser/checks.js:102 — "Math.min(box.width, box.height) < 43.9"
  evidence: internal/webui/testdata/browser/checks.js:104 — "node.scrollWidth > node.clientWidth + 1"
  evidence: internal/webui/testdata/browser/checks.js:234 — "checkLayout('Review');"
  evidence: internal/webui/testdata/browser/checks.js:536 — "checkLayout('Recording recovery');"
- ac-4 — MET: The four status labels have a minimum calculated contrast of 6.43 to 1 in light mode and 7.38 to 1 in dark mode. Visible focus outlines accompany keyboard navigation. Dismissing an import restores its opener, a successful import focuses session details and a failed save focuses the WAV download.
  evidence: internal/webui/assets/app.css:375 — "background: var(--inset); color: var(--quiet);"
  evidence: internal/webui/assets/app.css:379 — ".confirmed { background: var(--mint); color: var(--positive); }"
  evidence: internal/webui/assets/app.css:16 — "--positive: #215f2a;"
  evidence: internal/webui/assets/app.css:17 — "--mint: #ddf0de;"
  evidence: internal/webui/assets/app.css:56 — "--quiet: #b1bac9;"
  evidence: internal/webui/assets/app.css:61 — "--inset: #232a35;"
  evidence: internal/webui/assets/app.css:107 — "outline: 3px solid var(--accent); outline-offset: 2px;"
  evidence: internal/webui/testdata/browser/checks.js:200 — "document.activeElement === get('welcome-import-session')"
  evidence: internal/webui/testdata/browser/checks.js:248 — "document.activeElement === get('session-details')"
  evidence: internal/webui/testdata/browser/checks.js:537 — "document.activeElement === link, 'Failed recording did not focus the download action'"

Gap audit:
- honoured:
  - A sample request that finishes after a new selection adds the sample to the library without replacing the review or taking its keyboard focus.
    evidence: internal/webui/assets/app.js:285 — "if (push && previous === sessions) loadLibrary(data.sessions);"
    evidence: internal/webui/testdata/browser/checks.js:368 — "document.activeElement === get('search-timeline')"
    evidence: internal/webui/testdata/browser/checks.js:369 — "document.querySelectorAll('.session').length === 4"
  - Opening a finding preserves the review queue, and saving a verdict returns focus to an available control.
    evidence: internal/webui/testdata/browser/checks.js:450 — "firstFinding === get('finding-F-001') && secondFinding === get('finding-F-002')"
    evidence: internal/webui/testdata/browser/checks.js:472 — "document.activeElement === get('finding-F-002')"
    evidence: internal/webui/testdata/browser/checks.js:496 — "document.activeElement === filter"
  - The recovery WAV contains the same bytes as the recording saved on a subsequent attempt.
    evidence: internal/webui/testdata/browser/checks.js:557 — "backup.length === original.length && backup.every((b, i) => b === original[i])"
  - The merge and transcription actions restore keyboard focus after the workspace changes.
    evidence: internal/webui/testdata/browser/checks.js:304 — "document.activeElement === get('session-details')"
    evidence: internal/webui/testdata/browser/checks.js:667 — "document.activeElement === get('session-details')"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612290949117108 — survived: The executable serves its embedded interface on the same computer and builds each sample from bundled synthetic files. Recording still uses browser microphone access. Transcription checks for the local recogniser and model.
  evidence: internal/webui/server.go:87 — "//go:embed assets/*"
  evidence: internal/webui/server.go:83 — "Open the URL above in a browser on this computer."
  evidence: internal/sample/sample.go:26 — "return create(root, examples.Sample)"
  evidence: examples/sample.go:9 — "//go:embed sample-session/manifest.json sample-session/transcript.jsonl sample-session/interactions.jsonl"
  evidence: internal/webui/assets/capture.js:163 — "await navigator.mediaDevices.getUserMedia({audio: {channelCount: 1}})"
  evidence: internal/webui/speech.go:22 — "if err := transcribe.CheckWhisperCpp(l.opts.Model); err != nil {"
- cond-2612290949111928 — survived: The browser checks span desktop and narrow windows down to 320 CSS pixels, both appearances and a doubled default text size. The microphone is simulated. These checks cover browser layouts and behaviour only.
  evidence: internal/webui/testdata/browser/browser_test.go:53 — "{"1440,900", model, ""}"
  evidence: internal/webui/testdata/browser/browser_test.go:57 — "{"1200,800", model, "?dark"}"
  evidence: internal/webui/testdata/browser/browser_test.go:58 — "{"320,760", model, "?large"}"
  evidence: internal/webui/testdata/browser/checks.js:157 — "parseFloat(getComputedStyle(root).fontSize) === 32"
  evidence: internal/webui/testdata/browser/checks.js:178 — "chooseTheme('light');"
  evidence: internal/webui/testdata/browser/browser_test.go:66 — "user_pref("media.navigator.streams.fake", true);"
<!-- abcd-review-end receipt=rcp-e640dab88d9a -->
