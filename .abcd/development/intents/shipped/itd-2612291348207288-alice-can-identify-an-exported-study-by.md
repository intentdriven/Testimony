---
id: itd-2612291348207288
slug: alice-can-identify-an-exported-study-by
spec_id: spc-2612291348204785
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612281446367122, itd-2612290948225168]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# Choose a report or the complete session

## Press Release

> Alice can identify an exported study by its filename and choose between one report and the complete local record. The report references the transcript and recordings when present.

## Why This Matters

A file called report.md is hard to recognise after downloading several studies. Raw recordings may contain information beyond the quoted words. The operator needs a meaningful choice and a clear inventory before downloading a complete session.

## Mechanism

A preview distinguishes Markdown from an archive of recognised session files. Names distinguish working copies of the same study. Relative links to files beside the report continue to work when an archive moves or is extracted.

## Scope Conditions

- A local session with a saved timeline or a recording supplies the report. ZIP exports include only recognised, regular session files. The operator chooses where a download goes. <!-- cond: cond-2612291348209586 -->

## Acceptance Criteria

- **Given** a merged session, **when** Alice selects Export, **then** the interface asks them to choose each time and offers a session-specific Markdown filename and a distinct ZIP filename.
- **Given** raw captures and recordings, **when** Alice inspects the complete export, **then** they see the included names and a privacy warning before any download. The ZIP contains current recognised files and a freshly rendered report, excluding unrelated and temporary files.
- **Given** a merged session with a transcript, audio or video recording, **when** Alice reads the report, **then** the report links to the available files using relative paths and agrees with the command line.
- **Given** a recording with no saved timeline, **when** Alice selects Export, **then** both formats are available. The report shows the session details, recording links and a notice that the timeline is unavailable. The ZIP preserves the media. No export creates missing evidence.

## Decisions

The maintainer chooses a complete session ZIP over a smaller review bundle. A standalone report stays available separately. The maintainer chooses both formats before transcription. A recording-only summary omits the unknown timeline statistics. The command-line report requires a timeline and keeps its canonical local name by default.

## Audit Notes

Check the contents of the downloaded files and control behaviour before declaring readiness.

<!-- abcd-review: INGESTED receipt=rcp-ad1ffa65f4ce -->
Fidelity review — receipt rcp-ad1ffa65f4ce (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:bb9c1a3dab444a9d87bad5229cea5558399f5140ddeba4c24b62aa66a68f159c
Input attestations: diff:d48237e to local worktree including untracked files, binary git diffs for cited paths in sorted order@sha256:f287a575fbf395285ac41ea58706a91e8164fe4a74d0866d6a97c016ea1cf23d; snapshot:Contents of cited paths in sorted path order@sha256:c144127c1035b4179b16fa19a541b7b6f28cb44aef269887300cff03f0b244ab;

Acceptance rollup: MET 4 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: The embedded app opens a fresh choice on every Export click. Cancelling leaves the download folder empty. The browser receives the chosen Markdown or ZIP filename, and a short folder identifier distinguishes copies of the same study.
  evidence: cmd/testimony/main.go:18 — "os.Exit(cli.Run(os.Args[1:]))"
  evidence: internal/cli/cli.go:136 — "case "ui":"
  evidence: internal/cli/cli.go:152 — "webui.Run(opts, outputView(terminal(os.Stdout), false).uiBanner)"
  evidence: internal/webui/server.go:47 — "NewHandler(opts, host)"
  evidence: internal/webui/server.go:97 — "< script type="module" src="/app.js">< /script>"
  evidence: internal/webui/assets/app.js:446 — "const trigger = button('export-report', 'Export', 'btn export', async () => {"
  evidence: internal/webui/assets/app.js:449 — "if (trigger.isConnected && !dialogOpen()) showExport(path, nameOf({...m, id: s.id}), s.merged);"
  evidence: internal/webui/assets/export.js:4 — "const dlg = modal('Export session');"
  evidence: internal/webui/assets/export.js:23 — "dlg.showModal();"
  evidence: internal/webui/assets/export.js:65 — "const info = await api(path + '/export');"
  evidence: internal/webui/server.go:141 — "mux.HandleFunc("GET /api/sessions/{id}/export", lib.withSession(lib.previewExport))"
  evidence: internal/webui/export.go:50 — "id := sha256.Sum256([]byte(filepath.Base(dir)))"
  evidence: internal/webui/export.go:222 — ""reportName": base + "-report.md", "archiveName": base + "-session.zip""
  evidence: internal/webui/testdata/browser/checks.js:1009 — "check(!(await files()).length && trigger === document.activeElement"
  evidence: internal/webui/testdata/browser/checks.js:1018 — "(await files()).includes(filename) && !document.querySelector('dialog[open]')"
  evidence: internal/webui/testdata/browser/checks.js:1019 — "check((await files()).length === 1"
  evidence: internal/webui/testdata/browser/checks.js:1038 — "(await files()).includes(filename.replace(/-report\.md$/, '-session.zip'))"
- ac-2 — MET: The ZIP choice lists the files and warns about private material before download. The server checks the preview revision, renders a fresh report and checks the inventory again. The archive test compares every entry with the preview and expected bytes, including raw captures and excluding unrelated files and temporary work.
  evidence: internal/webui/assets/export.js:70 — "for (const file of info.files) files.append(el('li', '', el('code', '', file)));"
  evidence: internal/webui/assets/export.js:77 — "Raw captures and recordings can contain private information. Check the files before sharing."
  evidence: internal/webui/assets/export.js:73 — "() => download(archive, url, info.archiveName), icon('download'), 'Download ZIP');"
  evidence: internal/webui/assets/export.js:71 — "const url = '/api/' + path + '/archive?revision=' + encodeURIComponent(info.revision);"
  evidence: internal/webui/server.go:142 — "mux.HandleFunc("GET /api/sessions/{id}/archive", lib.withSession(lib.archive))"
  evidence: internal/webui/export.go:56 — "session.FindingsFile, session.TestsFile, session.RefsFile, session.RawEventsFile,"
  evidence: internal/webui/export.go:57 — "session.TerminalCastFile, session.AudioOffsetFile, session.AudioFile, session.ScreenFile, session.ScreenWebMFile,"
  evidence: internal/webui/export.go:155 — "if revision != a.revision {"
  evidence: internal/webui/export.go:163 — "md, _, err := report.RenderExport(dir)"
  evidence: internal/webui/export.go:180 — "if !a.matchesInventory(dir) {"
  evidence: internal/webui/export.go:273 — "add(session.ReportFile, strings.NewReader(a.report), int64(len(a.report)))"
  evidence: internal/webui/export.go:286 — "add(f.name, src, f.info.Size())"
  evidence: internal/webui/export_test.go:199 — ""notes.txt": "private notes", "other.jsonl": "unrelated", ".testimony.tmp-1": "staged","
  evidence: internal/webui/export_test.go:217 — "if !slices.Equal(names, want) {"
  evidence: internal/webui/export_test.go:269 — "if !bytes.Equal(got, expected) {"
  evidence: internal/webui/export_test.go:273 — "if !slices.Equal(entries, preview.Files) {"
- ac-3 — MET: The report download and the command line use the same renderer and default time window. It links only to regular files by their relative names. Tests cover a transcript, audio, WebM and MP4, and compare the downloaded Markdown with the command-line result byte for byte. Both requests require the report type that the operator selects. If the timeline disappears, the browser keeps the choice open and the server refuses a silent switch to a recording summary.
  evidence: internal/webui/server.go:140 — "mux.HandleFunc("GET /api/sessions/{id}/report", lib.withSession(lib.export))"
  evidence: internal/webui/library.go:224 — "md, recordingOnly, err := report.RenderExport(dir)"
  evidence: internal/cli/cli.go:211 — "fs.Float64("window", report.DefaultWindow"
  evidence: internal/cli/cli.go:232 — "md, err := report.Render(sess, *window)"
  evidence: internal/report/report.go:25 — "md, _, err := render(dir, window, false)"
  evidence: internal/report/report.go:33 — "return render(dir, DefaultWindow, true)"
  evidence: internal/report/report.go:77 — "if session.HasFile(dir, source.name) {"
  evidence: internal/report/report.go:78 — "sources = append(sources, "["+source.label+"] ("+source.name+")")"
  evidence: internal/report/report_test.go:63 — ""[Transcript] (transcript.jsonl)", "[Audio] (audio.wav)", "[Screen recording] (screen.webm)""
  evidence: internal/report/report_test.go:76 — "!strings.Contains(md, "[Screen recording] (screen.mp4)") || strings.Contains(md, session.AudioFile)"
  evidence: internal/webui/export_test.go:233 — "md, err := report.Render(dir, report.DefaultWindow)"
  evidence: internal/webui/export_test.go:237 — "if got := request(h, "GET", path+"/report", ""); got.Code != 200 || got.Body.String() != md {"
  evidence: internal/webui/library.go:231 — "if choice == "recording=1" && !recordingOnly || choice == "timeline=1" && recordingOnly {"
  evidence: internal/webui/export_test.go:104 — "if err := os.Rename(timeline, timeline+".save"); err != nil {"
  evidence: internal/webui/export_test.go:107 — "for _, method := range []string{"HEAD", "GET"} {"
  evidence: internal/webui/export_test.go:109 — "if r.Code != 409 || r.Header().Get("Content-Disposition") != "" || strings.Contains(r.Body.String(), "Timeline unavailable") {"
  evidence: internal/webui/testdata/browser/checks.js:1029 — "check(warning() && document.activeElement === get(choice) && (await files()).length === 1,"
- ac-4 — MET: The app offers both choices for a saved recording before transcription. The report gives session details, links and a missing timeline notice without inventing counts or duration. The archive preserves the original media bytes. The session gains no report, timeline or transcript.
  evidence: internal/webui/assets/app.js:445 — "if (s.merged || s.audio || s.video || s.audioError) {"
  evidence: internal/webui/assets/export.js:6 — "report.href = '/api/' + path + '/report' + (merged ? '?timeline=1' : '?recording=1');"
  evidence: internal/report/report.go:42 — "recordingOnly := allowRecording && errors.Is(err, fs.ErrNotExist) && session.HasRecording(dir)"
  evidence: internal/report/report.go:86 — "b.WriteString("_Timeline unavailable. This recording has no saved timeline._\n")"
  evidence: internal/webui/testdata/browser/checks.js:462 — "await waitFor(() => get('download-archive'), 'exporting a recording without speech');"
  evidence: internal/webui/testdata/browser/checks.js:468 — "check(report.includes('Timeline unavailable') && report.includes('[Audio] (audio.wav)') &&"
  evidence: internal/webui/testdata/browser/checks.js:469 — "report.includes('[Screen recording] (screen.webm)')"
  evidence: internal/webui/testdata/browser/checks.js:471 — "await waitFor(async () => (await (await fetch('/downloads')).text()).includes('-session.zip'),"
  evidence: internal/webui/export_test.go:119 — "for _, video := range []string{"", webm, mp4} {"
  evidence: internal/webui/export_test.go:135 — "for _, s := range []string{"Settings", "P1", "Save changes", "[Audio] (audio.wav)", "Timeline unavailable"} {"
  evidence: internal/webui/export_test.go:140 — "if strings.Contains(body, "**Duration:**") || strings.Contains(body, "**Utterances:**") ||"
  evidence: internal/webui/export_test.go:166 — "if err != nil || !bytes.Equal(expected, got) {"
  evidence: internal/webui/export_test.go:170 — "for _, name := range []string{session.ReportFile, session.TimelineFile, session.TranscriptFile} {"
  evidence: internal/webui/export_test.go:171 — "if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {"

Gap audit:
- honoured:
  - The filenames identify the study and distinguish separate working copies. Both downloads use the names offered in the preview.
    evidence: internal/webui/export.go:29 — "for _, c := range m.App {"
    evidence: internal/webui/export.go:48 — "b.WriteString(time.UnixMilli(m.T0EpochMS).UTC().Format(time.DateOnly))"
    evidence: internal/webui/export.go:51 — "return b.String() + "-" + hex.EncodeToString(id[:6])"
    evidence: internal/webui/export_test.go:52 — "testimony-save-settings-2024-01-01-[a-f0-9]{12}-report\.md"$\`).MatchString(disposition) || last == disposition"
    evidence: internal/webui/export_test.go:57 — "preview.ArchiveName != strings.TrimSuffix(preview.ReportName, "-report.md")+"-session.zip""
    evidence: internal/webui/library.go:235 — "sendDocument(w, "text/markdown", exportBase(dir, m)+"-report.md", md)"
    evidence: internal/webui/export.go:247 — "w.Header().Set("Content-Disposition", `attachment; filename="`+exportBase(dir, m)+`-session.zip"`)"
  - Alice can inspect the inventory and choose the report alone or the complete record. Changes during preparation stop the download and the saved report stays untouched.
    evidence: internal/webui/testdata/browser/checks.js:1003 — "dlg.innerText.includes('transcript.jsonl') && dlg.innerText.includes('report.md')"
    evidence: internal/webui/testdata/browser/checks.js:1004 — "dlg.innerText.includes('recordings') && dlg.innerText.includes('private')"
    evidence: internal/webui/testdata/browser/checks.js:1019 — "check((await files()).length === 1"
    evidence: internal/webui/testdata/browser/checks.js:1038 — "(await files()).includes(filename.replace(/-report\.md$/, '-session.zip'))"
    evidence: internal/webui/export_snapshot_test.go:39 — "for _, change := range []string{"add findings", "replace findings", "remove audio", "edit timeline"} {"
    evidence: internal/webui/export_snapshot_test.go:73 — "if status := a.prepareDownload(dir, stream); status != http.StatusConflict {"
    evidence: internal/webui/export_test.go:264 — "if string(expected) != "outdated" {"
    evidence: internal/webui/export_test.go:267 — "expected = []byte(md)"
  - The report links to the available transcript and recordings beside it, including when the files are extracted together.
    evidence: internal/report/report.go:78 — "sources = append(sources, "["+source.label+"] ("+source.name+")")"
    evidence: internal/report/report_test.go:63 — ""[Transcript] (transcript.jsonl)", "[Audio] (audio.wav)", "[Screen recording] (screen.webm)""
    evidence: internal/report/report_test.go:76 — "!strings.Contains(md, "[Screen recording] (screen.mp4)") || strings.Contains(md, session.AudioFile)"
    evidence: internal/webui/export_test.go:273 — "if !slices.Equal(entries, preview.Files) {"
  - Before a merge the browser can export the recording without creating evidence. A damaged timeline remains an error.
    evidence: internal/webui/testdata/browser/checks.js:468 — "check(report.includes('Timeline unavailable') && report.includes('[Audio] (audio.wav)') &&"
    evidence: internal/webui/testdata/browser/checks.js:471 — "await waitFor(async () => (await (await fetch('/downloads')).text()).includes('-session.zip'),"
    evidence: internal/webui/export_test.go:170 — "for _, name := range []string{session.ReportFile, session.TimelineFile, session.TranscriptFile} {"
    evidence: internal/webui/export_test.go:171 — "if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {"
    evidence: internal/webui/export_test.go:184 — "if res := request(h, "GET", path+"/report", ""); res.Code != 422 {"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612291348209586 — survived: A local timeline or recording supplies the report. The archive opens only recognised names and rejects links and non-regular files. The browser saves each attachment according to the operator’s download settings.
  evidence: internal/report/report.go:42 — "recordingOnly := allowRecording && errors.Is(err, fs.ErrNotExist) && session.HasRecording(dir)"
  evidence: internal/session/session.go:78 — "return HasFile(dir, AudioFile) || HasFile(dir, ScreenFile) || HasFile(dir, ScreenWebMFile)"
  evidence: internal/webui/export.go:117 — "for _, name := range archiveInputs {"
  evidence: internal/webui/export.go:118 — "f, err := session.OpenFileNoFollowRead(filepath.Join(dir, name))"
  evidence: internal/session/session.go:254 — "f, err := os.OpenFile(path, flag|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, perm)"
  evidence: internal/session/session.go:269 — "if !fi.Mode().IsRegular() {"
  evidence: internal/webui/export_test.go:314 — "for _, kind := range []string{"symlink", "FIFO", "directory"} {"
  evidence: internal/webui/export_test.go:339 — "res.Code != 422 || strings.Contains(res.Body.String(), root)"
  evidence: internal/webui/server.go:167 — "w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)"
  evidence: internal/webui/export.go:247 — "w.Header().Set("Content-Disposition", `attachment; filename="`+exportBase(dir, m)+`-session.zip"`)"
  evidence: internal/webui/testdata/browser/browser_test.go:103 — "user_pref("browser.download.dir", ` + strconv.Quote(downloads) + `);"
  evidence: internal/webui/testdata/browser/browser_test.go:235 — "entries, err := os.ReadDir(downloads)"
<!-- abcd-review-end receipt=rcp-ad1ffa65f4ce -->
