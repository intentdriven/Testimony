# Acknowledgements

## Development

The maintainer directs the project. OpenAI Codex assists with the local
interface implementation and testing. OpenAI image generation renders
the README icon from the maintainer’s waveform reference. Firefox supplies an isolated browser
and synthetic microphone for the optional acceptance checks. The
[whisper.cpp project](https://github.com/ggml-org/whisper.cpp) supplies the
optional speech recogniser used in offline testing. A Chromium-based
browser supplies an independent check of screen replay and timing.

The sample pairs the project's settings demo with a synthetic reading of
its example transcript. [Kokoro-82M](https://huggingface.co/hexgrad/Kokoro-82M)
and its [af_heart voice](https://huggingface.co/hexgrad/Kokoro-82M/blob/main/VOICES.md)
provide the narration through [kokoro-onnx](https://pypi.org/project/kokoro-onnx/),
ONNX Runtime and eSpeak NG. Chromium renders the mock and the pointer
movements. Only the finished audio and video accompany the text inputs.

## Inspirations

The local interface follows the project's evidence-first review practice.
Each finding is checked against the participant's words and the surrounding
events before the reviewer makes a decision.

The supplied design guide, its second-generation design system and the
desktop and phone mock-ups inform the solid reading surfaces, floating
controls and colour roles. [Bitrig](https://bitrig.com/) inspires the use
of colour and depth on the welcome screen. The waveform is original artwork.

The terminal layout draws on the abcd CLI's compact summaries, semantic
colour roles and inline interviews. Its one next command and plain text
fallback guide the session view and optional review prompts. The
[abcd README](https://github.com/intentdriven/abcd) also informs the
badge layout for the GitHub introduction.

## References

- [MDN on processing audio blocks](https://developer.mozilla.org/en-US/docs/Web/API/AudioWorkletProcessor/process)
  informs the microphone capture worklet.
- [MDN on decoding audio](https://developer.mozilla.org/en-US/docs/Web/API/BaseAudioContext/decodeAudioData)
  describes the sample-rate conversion used for imported recordings.
- [Firefox profile directory overrides](https://bugzilla.mozilla.org/show_bug.cgi?id=2060476)
  inform the isolation of browser test data.
- [Whisper models for whisper.cpp](https://huggingface.co/ggerganov/whisper.cpp)
  include the English model used for local speech checks.
- [Homebrew’s whisper.cpp formula](https://formulae.brew.sh/formula/whisper.cpp)
  supplies the installation command. The
  [Tiny English model metadata](https://huggingface.co/ggerganov/whisper.cpp/blob/main/ggml-tiny.en.bin)
  supplies the size and checksum for the guided download.
- The [Large v3 Turbo model metadata](https://huggingface.co/ggerganov/whisper.cpp/blob/fb5ed9369c26eaf08392504d8446da431e0fffb9/ggml-large-v3-turbo.bin)
  supplies the SHA-256 checksum for the multilingual model.
- [MDN on display capture](https://developer.mozilla.org/en-US/docs/Web/API/MediaDevices/getDisplayMedia)
  and [recording media](https://developer.mozilla.org/en-US/docs/Web/API/MediaRecorder/dataavailable_event)
  inform the surface chooser and the handling of recorded chunks.
- The [WebM container guidelines](https://www.webmproject.org/docs/container/),
  [Matroska element definitions](https://www.matroska.org/technical/elements.html)
  and [cue guidance](https://www.matroska.org/technical/cues.html)
  describe timing, keyframes and seek positions for locally recorded WebM.
- [GnuPG status records](https://github.com/gpg/gnupg/blob/master/doc/DETAILS)
  describe the signing key, primary key, and validity fields used to
  check the optional media tools.
- [XTerm control sequences](https://invisible-island.net/xterm/ctlseqs/ctlseqs.html)
  and the [iTerm2 hyperlink reference](https://iterm2.com/documentation-escape-codes.html)
  describe the terminal controls that surround visible output. A local
  GNU Coreutils directory listing supplies the hyperlink test case.
