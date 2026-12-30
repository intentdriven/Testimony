# Transcribe a recording

Use `testimony transcribe` to turn speech into a timed transcript in
`transcript.jsonl`. Speech recognition runs on your computer. The engine
may need to download model files before it can work offline.

Start with a session directory containing `manifest.json`. Replace the
example path and run the commands in the same terminal.

```sh
session="$HOME/Testimony/sessions/2026-07-17_174858"
```

## Choose an engine

If you already have an engine and model, skip to the recording options
below. By default, the CLI looks for `whisperx` on your command path,
then `whisper-cli`. It runs the first one it finds. If that program fails,
use `-engine` to select the other one explicitly.

### WhisperX (word-level timestamps)

If you use uv, install WhisperX with

```sh
uv tool install whisperx
```

Add `-engine whisperx` to the transcription command to select it.
WhisperX can supply a time for each word. Use `-model` to choose a model.
The default is `large-v3-turbo`.

### whisper.cpp (segment-level timestamps)

The browser and CLI both support whisper.cpp. With Homebrew, install it
using `brew install whisper.cpp`. You also need a model file. The
[browser guide](use-the-local-interface.md#transcribe-on-this-computer)
covers setting up Tiny English.
For the default multilingual model, paste this block into a terminal.
It checks the download with `shasum` or `sha256sum` before saving it.
If a file already exists, check it or move it aside before downloading.

```sh
mkdir -p "$HOME/.cache/whisper.cpp" && (
  cd "$HOME/.cache/whisper.cpp" || exit 1
  name=ggml-large-v3-turbo.bin
  if [ -e "$name" ] || [ -L "$name" ]; then
    echo "File exists. Check it or move it aside first." >&2
    exit 1
  fi
  if command -v shasum >/dev/null 2>&1; then
    verify() { shasum -a 256 -c -; }
  elif command -v sha256sum >/dev/null 2>&1; then
    verify() { sha256sum -c -; }
  else
    echo "Install shasum or sha256sum first." >&2
    exit 1
  fi
  tmp=$(mktemp .model.XXXXXX) || exit 1
  trap 'rm -f "$tmp"' EXIT
  curl -fL --create-dirs -o "$tmp" "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/$name" &&
  test -s "$tmp" &&
  echo "1fc70f774d38eb169993ac391eea357ef47c88757ef72ee5943879b7e8e2bc69  $tmp" | verify &&
  ln "$tmp" "$name"
)
```

Add `-engine whispercpp` to select this engine. For `-model NAME`,
Testimony looks for `ggml-NAME.bin` in `~/.cache/whisper.cpp`,
`~/.cache/whisper`, `~/.local/share/whisper.cpp` and `~/models`.
You can also pass a model file directly. For example, if you have
`ggml-base.en.bin` in `~/models`, use
`-engine whispercpp -model ~/models/ggml-base.en.bin`.

## Transcribe the session’s own recording

Use this command if the session already contains `audio.wav`, for example
after a microphone recording on macOS. Wait for capture to finish.

```sh
testimony transcribe -session "$session"
```

Testimony reads the audio in place and skips the conversion step.
A successful run replaces any existing transcript. If you need to keep
a reviewed transcript and the findings that cite it, work on a copy of
the session.

## Transcribe an external recording

If you use a separate voice recorder alongside
[click capture](instrument-your-own-app.md#1-start-the-capture-server),
pass the recording to `transcribe` with `-audio`. Use a `.m4a`, `.mov` or
`.wav` file. The conversion needs ffmpeg on your command path. With
Homebrew, run `brew install ffmpeg`.

**Keep a separate copy of the original recording.** A successful external
transcription replaces the session’s `audio.wav`, `audio.offset.json` and
`transcript.jsonl`.

```sh
testimony transcribe -session "$session" -audio recording.m4a
```

Testimony converts the recording to 16 kHz mono audio and saves the
time adjustment beside it. For another pass on the same recording,
omit `-audio` to reuse the converted file and its saved adjustment.

If conversion fails or produces no samples, check the original recording
and export a complete copy. If conversion, recognition or the combined
timeline size check fails, the existing files stay in place.

## Transcribe a language other than English

English (`en`) is the default. Choose a multilingual model and supply
the spoken language code. An English-only model such as Tiny English is
refused for any other language, before any audio is processed. For German speech with the default model, run

```sh
testimony transcribe -session "$session" -language de
```

## Tune WhisperX

The following options apply to WhisperX. To run on the CPU with 8-bit
integer calculations, use

```sh
testimony transcribe -session "$session" -engine whisperx \
  -device cpu -compute_type int8
```

- `-device auto` uses the CPU on macOS. Elsewhere it selects `cuda` if
  `nvidia-smi` is on the command path and `CUDA_VISIBLE_DEVICES` is
  neither empty nor `-1`. An unset variable allows detection. Use
  `-device cpu` if the graphics processor is unavailable.
- `-compute_type auto` chooses `int8` for CPU and `float16` for CUDA.
- `-vad auto` uses `silero` to detect speech. Use `-vad pyannote` only
  if your local installation supports it.

## Check the transcript against the session

After transcription, rebuild the timeline and report. Open `report.md`
in the session directory and compare a familiar action with what the
participant says at the time.

```sh
testimony merge -session "$session"
testimony report -session "$session"
```

## Fix a wrong clock offset

The offset is the number of seconds Testimony adds to times in the audio
file. A positive value moves speech later. The command prints the value
and where it comes from, for example

```text
offset: +3.20s (derived: audio creation_time − manifest t0)
```

Find a spoken marker in `transcript.jsonl` and compare its `t0` with the
time of an action you know happens at the same moment. Use the precise
times in `timeline.jsonl`. Only use zero as the target if you actually
say the marker at the session start.

For example, with an offset of `+3.20s`, a marker appears at 12.4 seconds
and the matching action at 10 seconds. The speech is 2.4 seconds late.
Subtract 2.4 from 3.2 and pass the corrected **total** of 0.8 seconds.

```sh
testimony transcribe -session "$session" -offset 0.8
testimony merge -session "$session"
testimony report -session "$session"
```

Keep the same engine, model and language options as in your first run.
For an external recording, the correction updates `audio.offset.json`.
If there is no offset file, as with microphone audio from `record`, pass
the correction each time you transcribe.

See [How alignment works](../explanation/how-alignment-works.md) and the
[transcription options](../reference/cli.md#testimony-transcribe).
