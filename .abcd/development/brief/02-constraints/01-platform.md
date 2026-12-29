# Platform

- **macOS is the primary target.** Only macOS supports managed microphone
  and screen capture via `record` using ffmpeg's avfoundation backend.
  Device auto-detection for `transcribe` excludes CUDA on Darwin.
- **macOS and Linux** both build the same CLI with its embedded `ui`
  command. Browser recording depends on microphone access and AudioWorklet.
  Optional screen recording requires a compatible display capture API
  and media recorder. The browser and CLI run on the same computer.
  On Linux, `record` creates the session and can serve `-demo` without
  starting either recorder.
- **CI runs on `ubuntu-latest`** (`.github/workflows/ci.yml`), which keeps
  the core honest: everything except live capture must build, test, and run
  the sample pipeline on plain Linux with no ASR engine installed.
- Go version as pinned in `go.mod` (currently 1.22); a single static binary
  built from `cmd/testimony`.
