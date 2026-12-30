---
id: itd-2612291337481837
slug: alice-sets-up-local-transcription-from-a
spec_id: spc-2612291338213868
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612290948225168, itd-2612281446377500]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# Guide local speech setup and keep the workspace in view

## Press Release

> Alice sets up local transcription from a recording with a short guide, checks the engine and model, and returns to the same session. The sample is an invitation on the welcome screen. Controls stay in reach and overlays are easy to follow.

## Why This Matters

A recording is useful without installation. People who want a transcript need to know which local component is missing, where to run each command and how to get back to the recording. A permanent sample shortcut and a moving appearance control distract from repeated reviews.

## Mechanism

Separating engine and model discovery lets the guide show a concrete next action. An explicit recheck can discover installed files without scanning recordings. The same appearance control remains in the header, and eased transitions keep the relationship between a control and its overlay visible.

## Scope Conditions

- Review and recording use the existing local command, storage and browser. Installation is an explicit user action in a terminal. Only setup of missing tools needs a connection. <!-- cond: cond-2612291338216439 -->
- The guided installation example targets a Mac with Homebrew and English audio. Existing engine, language, model and library choices remain available. <!-- cond: cond-2612291338218377 -->

## Acceptance Criteria

- **Given** an empty library, **when** Alice opens Testimony, **then** the welcome screen offers the offline sample and speech setup, and the session library has no recurring sample action.
- **Given** a missing engine or model, **when** Alice opens the guide, **then** it identifies missing components, offers the relevant commands one at a time and supports manual copying if browser clipboard access fails.
- **Given** a saved recording, **when** Alice checks setup after installing the required files, **then** the interface reports the new status and they can return to that recording without creating another session or starting recognition automatically.
- **Given** the welcome screen or an open session, **when** Alice uses the appearance control, sidebar, overlays and selection menus, **then** the control stays at the top right, the menus have room for their labels and arrows, the background recedes under an overlay and transitions respect reduced motion.
- **Given** an open session, **when** Alice reads the title on a phone or a desktop, **then** a single green **On this computer** pill appears with the date under the title and the library leaves the label out.

## Decisions

The maintainer selects a guided setup window with explicit copy actions. A checklist leaves the connection between installation and readiness unclear. Automatic installation would require new privileges. The sample invitation belongs to onboarding only.

## Audit Notes

The review checks real browser behaviour and the command that serves it.

<!-- abcd-review: INGESTED receipt=rcp-f7c4a61b8924 -->
Fidelity review — receipt rcp-f7c4a61b8924 (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:7f2b1a54049ef69916dcae547018828b70a6df257726c4dea0622845f2f8b05e
Input attestations: diff:d48237e to local worktree including untracked files, binary git diffs for cited paths in sorted order@sha256:f59f439742aa41a1f853d297be0d45ff53f5c80736bcb04fb0e14d9f7435a861; snapshot:Contents of cited paths in sorted path order@sha256:1acf83b3dbc250d78ed269412e6744c54241f3c7f9c66bb4cf27b6a4a79f92c4;

Acceptance rollup: MET 5 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: The local interface opens the welcome screen for an empty library. It pairs Speech setup with an invitation to open the bundled sample. The sidebar keeps Import, Record and speech settings. A browser check opens the sample without a model and checks that the invitation disappears during review.
  evidence: internal/webui/assets/app.js:345 — "const target = session ? workspace(session) : welcome();"
  evidence: internal/webui/assets/app.js:253 — "const demo = button('explore-sample', action, 'sample-link', createSample,"
  evidence: internal/webui/assets/app.js:265 — "welcomeSetup), demo));"
  evidence: internal/webui/assets/app.js:119 — "const result = await api('sample', {method: 'POST'});"
  evidence: internal/webui/server.go:138 — "mux.HandleFunc("POST /api/sample", lib.sample)"
  evidence: internal/webui/library.go:61 — "result, err := sample.Create(l.opts.Root)"
  evidence: internal/sample/sample.go:27 — "return create(root, examples.Sample)"
  evidence: examples/sample.go:11 — "//go:embed sample-media/audio.wav sample-media/screen.webm"
  evidence: internal/webui/testdata/browser/checks.js:927 — "check(get('welcome-setup') && get('explore-sample'), 'No speech guide on the welcome screen');"
  evidence: internal/webui/testdata/browser/checks.js:277 — "check(!get('explore-sample'), 'Sample invitation is visible during review');"
  evidence: internal/webui/testdata/browser/checks.js:1335 — "await waitFor(() => get('entry-utt-001'), 'sample without a speech model');"
  evidence: internal/webui/testdata/browser/checks.js:188 — "check(!get('sample-copy'), 'The library offers a permanent sample shortcut');"
- ac-2 — MET: The guide shows separate engine and model checks. The current step offers the Homebrew command when the engine is missing, then the model command if needed. When the clipboard rejects a write, the guide selects the full command and gives the keyboard shortcut.
  evidence: internal/webui/assets/app.js:208 — "const {guide} = await import('./setup.js');"
  evidence: internal/webui/speech.go:44 — "state.EngineReady, state.ModelReady, err = transcribe.CheckWhisperCpp(l.opts.Model)"
  evidence: internal/webui/assets/setup.js:100 — "steps.append(step(1, state.engineReady, 'Speech engine', state.engineReady ? 'Installed' : 'Needed'),"
  evidence: internal/webui/assets/setup.js:101 — "step(2, state.modelReady || tiny, 'Speech model', state.modelReady || tiny ? 'Found' : 'Needed'));"
  evidence: internal/webui/assets/setup.js:112 — "command('engine', engine),"
  evidence: internal/webui/assets/setup.js:118 — "command('model', download));"
  evidence: internal/webui/assets/setup.js:32 — "range.selectNodeContents(code);"
  evidence: internal/webui/testdata/browser/checks.js:935 — "check(!get('copy-model'), 'More than one setup step competes for attention');"
  evidence: internal/webui/testdata/browser/checks.js:949 — "check(!get('copy-engine'), 'Already installed engine is offered again');"
  evidence: internal/webui/testdata/browser/checks.js:958 — "await waitFor(() => getSelection().toString() === command, 'manual copying after denied clipboard access');"
  evidence: internal/webui/assets/setup.js:36 — "status.textContent = 'Press ⌘C or Ctrl+C to copy the selection.';"
- ac-3 — MET: Check setup refreshes the recording controls in place. In the browser check Alice chooses Tiny English, keeps the same session address and player, then clicks Transcribe. The library still contains one session. A later check recognises the configured model when the starter disappears.
  evidence: internal/webui/assets/setup.js:73 — "const next = await api('speech');"
  evidence: internal/webui/server.go:130 — "mux.HandleFunc("GET /api/speech", func(w http.ResponseWriter, r *http.Request) {"
  evidence: internal/webui/server.go:131 — "sendJSON(w, lib.speechState())"
  evidence: internal/webui/assets/setup.js:77 — "if (!state.tinyReady) selectedTiny = false;"
  evidence: internal/webui/assets/setup.js:103 — "ready ? 'Ready to transcribe' : offer ? 'Tiny English is available' : 'Setup needed'"
  evidence: internal/webui/assets/setup.js:133 — "if (state !== initial || selectedTiny !== initial.tiny) update(state, selectedTiny);"
  evidence: internal/webui/assets/app.js:212 — "updateSpeechAction?.();"
  evidence: internal/webui/assets/app.js:470 — "const run = button('transcribe', 'Transcribe', 'btn primary', async () => {"
  evidence: internal/webui/assets/app.js:481 — "const done = await api(path + route, {method: 'POST', signal: controller.signal});"
  evidence: internal/webui/server.go:135 — "mux.HandleFunc("POST /api/sessions/{id}/transcribe", lib.withSession(lib.transcribe))"
  evidence: internal/webui/testdata/browser/checks.js:974 — "check(document.activeElement === get('transcribe') && seek === get('seek') && location.hash === id && !get('entry-utt-001'),"
  evidence: internal/webui/testdata/browser/checks.js:976 — "click('transcribe');"
  evidence: internal/webui/testdata/browser/checks.js:978 — "check(location.hash === id && (await (await fetch('/api/sessions')).json()).sessions.length === 1,"
  evidence: internal/webui/testdata/browser/checks.js:988 — "check(document.querySelector('dialog').innerText.includes('Model · other.bin'),"
- ac-4 — MET: Both headers place the same appearance control at the right edge. Native menus reserve space for the selected text and arrow. Drawers and dialogs dim and blur the background. Browser checks exercise both headers, menu spacing, opening and closing transitions, and the reduced motion setting.
  evidence: internal/webui/assets/app.js:230 — "return el('header', 'topbar row', brand(), el('span', 'spacer'), openLibrary, appearance);"
  evidence: internal/webui/assets/app.js:418 — "const bar = el('header', 'session-bar row', openLibrary, heading, actions, appearance);"
  evidence: internal/webui/assets/ui.js:89 — "const size = () => { wrap.dataset.label = node.selectedOptions[0]?.text || ''; };"
  evidence: internal/webui/assets/app.css:121 — ".picker::before, .picker select { padding: 6px 34px 6px 14px; white-space: nowrap; }"
  evidence: internal/webui/assets/timeline.js:357 — "sizedSelect(speed)"
  evidence: internal/webui/assets/findings.js:18 — "sizedSelect(filter)"
  evidence: internal/webui/assets/app.css:497 — "body:has(.dialog[open]:not([inert])) #app, .show-library .workspace { filter: blur(8px) saturate(85%); }"
  evidence: internal/webui/assets/app.css:733 — "@media (prefers-reduced-motion: reduce) {"
  evidence: internal/webui/assets/app.css:734 — "*, *::before, *::after, dialog::backdrop { animation: none !important; transition: none !important; }"
  evidence: internal/webui/testdata/browser/checks.js:185 — "check(bar.contains(get('appearance')) && mode.top >= bounds.top && mode.right <= innerWidth &&"
  evidence: internal/webui/testdata/browser/checks.js:296 — "bounds.left >= edge - parseFloat(getComputedStyle(menu).paddingRight),"
  evidence: internal/webui/testdata/browser/checks.js:209 — "check(getComputedStyle(background).filter.includes('blur('), 'The screen behind the overlay is still legible');"
  evidence: internal/webui/testdata/browser/checks.js:205 — "check(moving !== large, label + ' ignores the requested motion preference');"
  evidence: internal/webui/testdata/browser/checks.js:214 — "checkMotion(sidebar, 'Opening the library');"
  evidence: internal/webui/testdata/browser/checks.js:248 — "checkMotion(modal, 'Closing a dialog');"
- ac-5 — MET: The heading renders one green On this computer pill beside the date in the byline below the title. A wrapping byline keeps it visible on narrow screens. Desktop and phone checks verify the pill and its absence from the sidebar.
  evidence: internal/webui/assets/app.js:393 — "el('span', 'row', icon('calendar', 15), date(m.t0_epoch_ms, true)),"
  evidence: internal/webui/assets/app.js:394 — "el('span', 'badge local-status', icon('lock', 14), 'On this computer'));"
  evidence: internal/webui/assets/app.js:395 — "const heading = el('div', 'heading', el('div', 'row title', title, details), byline);"
  evidence: internal/webui/assets/app.css:328 — "flex-wrap: wrap"
  evidence: internal/webui/assets/app.css:445 — ".confirmed, .local-status { background: var(--mint); color: var(--positive); }"
  evidence: internal/webui/assets/app.css:17 — "--mint: #ddf0de;"
  evidence: internal/webui/testdata/browser/checks.js:765 — "const local = document.querySelector('.byline .local-status');"
  evidence: internal/webui/testdata/browser/checks.js:766 — "check(local?.offsetWidth && local.innerText === 'On this computer' &&"
  evidence: internal/webui/testdata/browser/checks.js:767 — "!document.querySelector('.sidebar').innerText.includes('On this computer')"
  evidence: internal/webui/testdata/browser/checks.js:778 — "parseFloat(css.borderRadius) >= 12"
  evidence: internal/webui/testdata/browser/browser_test.go:55 — "{"320,640", filepath.Join(tools, "unavailable.bin"), "?setup"},"
  evidence: internal/webui/testdata/browser/browser_test.go:58 — "{"1180,820", model, "?screen"},"

Gap audit:
- honoured:
  - Alice can explore the offline sample from the welcome screen. The library contains saved sessions and keeps sample creation out of its controls.
    evidence: internal/webui/assets/app.js:253 — "const demo = button('explore-sample', action, 'sample-link', createSample,"
    evidence: internal/webui/assets/app.js:134 — "el('div', 'actions row', start(false), start(true)),"
    evidence: internal/webui/assets/app.js:137 — "el('footer', '', setup)"
    evidence: internal/webui/testdata/browser/checks.js:188 — "check(!get('sample-copy'), 'The library offers a permanent sample shortcut');"
    evidence: internal/webui/testdata/browser/checks.js:1335 — "await waitFor(() => get('entry-utt-001'), 'sample without a speech model');"
  - The guide checks both components and lets Alice copy the current installation command even when the clipboard is unavailable.
    evidence: internal/transcribe/whispercpp.go:44 — "_, _, engineErr := detectEngine(EngineWhisperCpp)"
    evidence: internal/transcribe/whispercpp.go:45 — "_, modelErr := resolveModel(model)"
    evidence: internal/webui/assets/setup.js:32 — "range.selectNodeContents(code);"
    evidence: internal/webui/testdata/browser/checks.js:949 — "check(!get('copy-engine'), 'Already installed engine is offered again');"
    evidence: internal/webui/testdata/browser/checks.js:958 — "await waitFor(() => getSelection().toString() === command, 'manual copying after denied clipboard access');"
  - Alice returns to the same recording and chooses when to start transcription.
    evidence: internal/webui/assets/setup.js:63 — "recording ? 'Back to recording' : 'Done'"
    evidence: internal/webui/assets/app.js:470 — "const run = button('transcribe', 'Transcribe', 'btn primary', async () => {"
    evidence: internal/webui/testdata/browser/checks.js:974 — "check(document.activeElement === get('transcribe') && seek === get('seek') && location.hash === id && !get('entry-utt-001'),"
    evidence: internal/webui/testdata/browser/checks.js:976 — "click('transcribe');"
    evidence: internal/webui/testdata/browser/checks.js:978 — "check(location.hash === id && (await (await fetch('/api/sessions')).json()).sessions.length === 1,"
  - The appearance control stays in the header, menus have separate arrow space and overlays respect the motion preference.
    evidence: internal/webui/assets/app.js:230 — "return el('header', 'topbar row', brand(), el('span', 'spacer'), openLibrary, appearance);"
    evidence: internal/webui/assets/app.js:418 — "const bar = el('header', 'session-bar row', openLibrary, heading, actions, appearance);"
    evidence: internal/webui/assets/app.css:497 — "body:has(.dialog[open]:not([inert])) #app, .show-library .workspace { filter: blur(8px) saturate(85%); }"
    evidence: internal/webui/assets/app.css:734 — "*, *::before, *::after, dialog::backdrop { animation: none !important; transition: none !important; }"
    evidence: internal/webui/testdata/browser/checks.js:205 — "check(moving !== large, label + ' ignores the requested motion preference');"
    evidence: internal/webui/testdata/browser/checks.js:296 — "bounds.left >= edge - parseFloat(getComputedStyle(menu).paddingRight),"
  - The session date and green storage indicator stay together beneath the title.
    evidence: internal/webui/assets/app.js:394 — "el('span', 'badge local-status', icon('lock', 14), 'On this computer'));"
    evidence: internal/webui/assets/app.js:395 — "const heading = el('div', 'heading', el('div', 'row title', title, details), byline);"
    evidence: internal/webui/assets/app.css:445 — ".confirmed, .local-status { background: var(--mint); color: var(--positive); }"
    evidence: internal/webui/testdata/browser/checks.js:766 — "check(local?.offsetWidth && local.innerText === 'On this computer' &&"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612291338216439 — survived: The ui command serves the embedded browser application and saves recordings in the selected local library. Alice runs installation and download commands in a separate terminal. The local audio endpoint and sample remain available without speech tools.
  evidence: cmd/testimony/main.go:18 — "os.Exit(cli.Run(os.Args[1:]))"
  evidence: internal/cli/cli.go:152 — "webui.Run(opts, outputView(terminal(os.Stdout), false).uiBanner)"
  evidence: internal/webui/server.go:47 — "NewHandler(opts, host)"
  evidence: internal/webui/server.go:97 — "< script type="module" src="/app.js">< /script>"
  evidence: internal/webui/server.go:150 — "default-src 'self'"
  evidence: internal/webui/assets/capture.js:370 — "const result = await api('sessions', {method: 'POST', body: files});"
  evidence: internal/webui/server.go:134 — "mux.HandleFunc("POST /api/sessions", lib.create)"
  evidence: internal/webui/import.go:53 — "dir, err := os.MkdirTemp(l.opts.Root, "session-")"
  evidence: internal/webui/assets/setup.js:111 — "Open another terminal and run this Homebrew command."
  evidence: internal/webui/assets/setup.js:117 — "In another terminal, run this once to download and verify the English model"
  evidence: cmd/testimony/ui_test.go:82 — "for path, want := range map[string]string{"/": "< title>Testimony< /title>", "/api/sessions": `"sessions":[]`} {"
  evidence: internal/webui/speech_test.go:251 — "if w := request(h, "GET", path+"/audio", ""); w.Body.Len() != 46 {"
  evidence: internal/webui/testdata/browser/browser_test.go:163 — "app := webui.NewHandler(webui.Options{Root: root, Model: tc.model, Language: "en"}, srv.Listener.Addr().String())"
- cond-2612291338218377 — survived: The Mac example pairs Homebrew with Tiny English. The browser accepts the configured library, model and language, and limits the optional starter to English. The transcribe command retains its engine, model and language choices.
  evidence: docs/how-to/use-the-local-interface.md:107 — "Recordings play without a speech engine. For English audio on a Mac with"
  evidence: docs/how-to/use-the-local-interface.md:108 — "Homebrew, keep Testimony running during the following steps."
  evidence: internal/webui/assets/setup.js:5 — "const engine = 'brew install whisper.cpp';"
  evidence: internal/webui/assets/setup.js:8 — "name=ggml-tiny.en.bin"
  evidence: internal/cli/cli.go:151 — "opts := webui.Options{Root: *out, NoOpen: *noOpen, Model: *model, Language: *language}"
  evidence: internal/cli/cli.go:289 — "engine := fs.String("engine", "auto", "ASR engine: auto, whisperx, or whispercpp")"
  evidence: internal/cli/cli.go:408 — "Engine: *engine,"
  evidence: internal/webui/speech.go:56 — "if r.URL.RawQuery != "model=tiny.en" || l.opts.Language != "en" {"
  evidence: internal/webui/speech_test.go:187 — "if r := request(other, "POST", otherPath+"/transcribe?model=tiny.en", ""); r.Code != http.StatusBadRequest {"
  evidence: internal/webui/testdata/browser/checks.js:988 — "check(document.querySelector('dialog').innerText.includes('Model · other.bin'),"
<!-- abcd-review-end receipt=rcp-f7c4a61b8924 -->
