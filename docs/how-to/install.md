# Install Testimony

Choose the installer for macOS or Linux. You can try the narrated
sample without installing a speech engine, a model, or recording tools.

## Install a release

Open a terminal and run

```sh
curl -fsSL https://raw.githubusercontent.com/intentdriven/Testimony/main/install.sh | sh
```

If the installer prints a line starting with `export PATH=`, copy the
whole line into the terminal and press **Enter**. Add the same line to
your shell's start-up file to keep Testimony available in new terminals.

Check which commands your installation supports.

```sh
testimony --help
```

Run `testimony open` to open your [local library](use-the-local-interface.md)
in a browser. Keep Terminal open while you work. If `open` or `sample`
is missing from the list, check which copy runs with `command -v testimony`.
Use a release that includes both commands or [build from source](#build-from-source).

For clicks alone, use the command shown in the list. **On v0.4.0, use
`testimony demo`.** That release can start the microphone even if you
only ask for help with `record clicks`.

The installer checks the archive against the release checksums. With a
compatible, authenticated GitHub CLI it also checks that the release
workflow built the archive. If it cannot start this second check, it
prints a notice and uses the checksum alone. If either check fails,
the installer stops.

The installer offers ffmpeg and a speech-recognition engine. To inspect
the script and choose the installation options yourself, download it first.

```sh
curl -fsSLO https://raw.githubusercontent.com/intentdriven/Testimony/main/install.sh
less install.sh
sh install.sh --no-deps   # binary only
```

Use `sh install.sh --yes` to accept the default choices for optional
tools without prompting. If no speech engine is available, this selects
WhisperX for the CLI. For browser transcription, choose whisper.cpp or
follow [Speech setup](use-the-local-interface.md#transcribe-on-this-computer)
in the browser. The offline sample needs neither engine.
On Apple Silicon, choose Homebrew for native ffmpeg or put native
`ffmpeg` and `ffprobe` executables on your PATH. The installer offers the
[Intel-only local build](https://evermeet.cx/ffmpeg/apple-silicon-arm)
only on Macs that can run it.

## Build from source

Use [Go](https://go.dev/dl/) 1.24 or later on macOS and 1.22 or later on
Linux. If you already have a trusted checkout, open a terminal in its
top-level directory. Otherwise, get a copy with Git.

```sh
git clone https://github.com/intentdriven/Testimony.git
cd Testimony
```

Install the command for use from any directory and check its version.

```sh
GOBIN="$HOME/.local/bin" go install ./cmd/testimony
export PATH="$HOME/.local/bin:$PATH"
testimony --version
testimony --help
```

`testimony --version` prints `testimony dev` for a source build. If a different
version runs, check `command -v testimony`. To keep the installation on your
PATH in new terminals, add the `export` line above to your shell's start-up
file. Run `testimony open` to [open the browser library](use-the-local-interface.md)
or `testimony sample` to [try the offline sample](../tutorials/getting-started.md).

If macOS reports `missing LC_UUID load command`, rebuild with
[Go 1.24 or later](https://go.dev/doc/go1.24#linker), which includes the
required identifier by default. With Go 1.22, you can also run
`export CGO_ENABLED=0` in this terminal and repeat the build to use
the release settings.

## Open the sample without installing the CLI

From the checkout, run

```sh
go run ./cmd/testimony open
```

Choose **Explore a sample session** on the welcome screen. Press Ctrl+C
to stop the server. To create a sample directly from the terminal, use
`go run ./cmd/testimony sample`. The sample includes audio and video
and needs no microphone or speech model.
