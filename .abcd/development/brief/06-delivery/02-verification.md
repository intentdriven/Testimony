# Verification

## Gates

Run from the repo root; CI (`.github/workflows/ci.yml`) runs the same gates on
every push and pull request, on Ubuntu, plus checks with no local command
below: an installer syntax check (`sh -n install.sh && bash -n install.sh`),
installer flag-handling tests (`--help`/`--dir`/`--version`/`--bogus`), a
compile-only cross-check for the other release platforms, and a version-stamp
ldflags check (builds with a synthetic `-X` tag and asserts `version` reports
it, so a moved `internal/cli.Version` symbol or module path fails here before
release.yml's real stamp goes silently unapplied). Two further CI jobs guard
the supply chain: `gitleaks` scans the full history for committed secrets, and
`zizmor` audits the workflows themselves. The offline installer test exercises the staged binary and
its failure paths with a synthetic release.

A version tag (`vX.Y.Z`) or a call from `auto-release.yml` runs
`.github/workflows/release.yml` against the resolved release commit.
The verification job checks the installer's version pin and syntax, runs
its offline tests, and runs the Go format, build, vet, test and race gates.
The publish job packages four archives with the licence, checksums them
and installs the native archive in a temporary directory to verify the
version stamp. Public releases carry provenance for the archives and
checksum manifest. After publication the workflow verifies the downloads
against the local manifest and exercises the public installer for public
releases. It checks that the release job pushes nothing to the default
branch.

```bash
gofmt -l .                              # format: any output fails
go build -o testimony ./cmd/testimony
go vet ./...
go test -race ./...
./testimony merge  -session examples/sample-session   # pipeline smoke
./testimony report -session examples/sample-session
```

The pipeline smoke test asserts that `timeline.jsonl` and `report.md` are
non-empty and that the report renders the sample session's fixed content: the
`## Timeline` and `## Findings` headings, the `_Provenance` line, the confirmed
`F-001` finding, the "save button" utterance text, the `save-btn` selector, the
exact `**Utterances:** 10 · **Events:** 10` header count, and one indented event
bullet naming that same selector. The provenance assertion pins the line's
presence, not a particular backend: the bundled sample declares none — its
findings were hand-authored for the repository rather than produced by any model,
and a sample claiming `local` would plant a false provenance claim in the one
artefact users copy from — so the grep catches the record being dropped by the
reader or the renderer, which would silently strip the one statement the report
makes about its own origin. The header count is what catches events
going missing from the merge: every other assertion up to it still passes with
`interactions.jsonl` deleted ("save button" comes from the utterance's own
text, and the `save-btn` selector renders from `findings.jsonl` regardless of
events). But the header count is computed from raw entry counts, before the
join, so it stays `10 · 10` even when every event is detached from the speech
it accompanies — the indented bullet is what catches that: an unattached event
renders as a standalone, unindented bullet, so only a genuinely joined event
can produce one at the expected indent.

## Local interface checks

Run the browser checks explicitly with an installed Firefox on the path
or in the standard macOS application directory.

```bash
go test -count=1 -v ./internal/webui/testdata/browser
```

The tests use a disposable profile, a simulated microphone and a local
recogniser fixture. They exercise the embedded interface at desktop and
phone widths. The checks include narrated and silent playback, nearby
actions, consent for screen recording, keyboard review, both export
choices, missing-model guidance and time alignment. They compare an
actual recovery download after a simulated save failure with a successful
save. Both the downloads and the session library use temporary directories.
The normal Go suite checks the CLI process and HTTP handlers independently.

For a live check, run `go run ./cmd/testimony ui -out "$library" -model "$model"`
with a temporary library and an installed ggml model. Import synthetic
speech, choose **Transcribe**, seek to the final utterance and export
the report. Check the download against `testimony report` in the same
session directory. Stop the server with Ctrl+C.

## Live end-to-end procedure (macOS)

CI cannot exercise capture or ASR, so a live run on the target Mac verifies
the full loop (ffmpeg + an ASR engine installed):

1. `./testimony demo` — note the printed session directory.
2. Start a QuickTime audio recording, say "session start" aloud, click
   through the demo app while thinking aloud, stop both.
3. `./testimony transcribe -session ~/Testimony/sessions/<dir> -audio <recording>.m4a`
   — check the printed offset and its provenance; if it looks wrong, locate
   the spoken marker in the transcript and re-run with `-offset`.
4. `./testimony merge -session ~/Testimony/sessions/<dir>` then
   `./testimony report -session ~/Testimony/sessions/<dir>`.
5. Read `report.md`: utterances must interleave with the right events — in
   particular, the save-button complaint must sit next to the save-button
   click.

A real captured session is kept under `~/Testimony/sessions/` as evidence of the last
live verification.
