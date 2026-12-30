import {api, button, closeModal, el, icon, modal} from './ui.js';

// Only fixed commands are copyable. Never interpolate a path, model,
// language or label supplied by a session or a command-line option.
const engine = 'brew install whisper.cpp';
const download = `mkdir -p "$HOME/models" && (
  cd "$HOME/models" || exit 1
  name=ggml-tiny.en.bin
  if [ -e "$name" ] || [ -L "$name" ]; then
    echo "File exists. Check setup or move it aside first." >&2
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
  tmp=$(mktemp .tiny.XXXXXX) || exit 1
  trap 'rm -f "$tmp"' EXIT
  curl -fL https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-tiny.en.bin -o "$tmp" &&
  echo "921e4cf8686fdd993dcd081a5da5b6c365bfde1162e72b08d75ac75289920b1f  $tmp" | verify &&
  ln "$tmp" "$name"
)`;

function command(id, text) {
  const code = el('code', 'command', text);
  if (text.includes('\n')) code.tabIndex = 0;
  const status = el('span', 'small');
  status.setAttribute('role', 'status');
  let reset;
  const copy = button('copy-' + id, 'Copy command', 'icon-btn', async () => {
    clearTimeout(reset);
    status.textContent = '';
    copy.replaceChildren(icon('copy'));
    try {
      await navigator.clipboard.writeText(text);
      if (!code.isConnected) return;
      copy.replaceChildren(icon('check'));
      status.classList.add('visually-hidden');
      status.textContent = 'Copied';
      reset = setTimeout(() => {
        copy.replaceChildren(icon('copy'));
        status.textContent = '';
      }, 1800);
    } catch {
      if (!code.isConnected) return;
      const range = document.createRange();
      range.selectNodeContents(code);
      const selection = getSelection();
      selection.removeAllRanges();
      selection.addRange(range);
      status.classList.remove('visually-hidden');
      status.textContent = 'Press ⌘C or Ctrl+C to copy the selection.';
    }
  }, icon('copy'));
  return el('div', 'command-box', code, copy, status);
}

function alternatives(english) {
  const details = el('div', '',
    el('p', 'small', 'Save your session first. Stop the server with Ctrl+C. Keep the same -out directory when restarting.'));
  if (english) {
    details.append(command('launch', 'testimony open -model ~/models/ggml-tiny.en.bin'),
      el('p', 'small', 'From a source checkout, use this command in the project folder.'),
      command('source', 'go run ./cmd/testimony open -model ~/models/ggml-tiny.en.bin'));
  }
  details.append(el('p', 'small', 'For another language, choose a multilingual model and include -language with the spoken language code.'));
  const panel = el('div', 'model-options', details);
  panel.id = 'terminal-model-options';
  panel.inert = true;
  const label = 'Start with a model from the terminal';
  let resize;
  const toggle = button('setup-alternatives', label, 'row text-btn', () => {
    const dialog = toggle.closest('dialog');
    const from = dialog.offsetHeight;
    resize?.cancel();
    panel.inert = !panel.inert;
    toggle.setAttribute('aria-expanded', String(!panel.inert));

    // A short window caps the dialog before the last command is visible.
    // Animate between the visible heights so the frame moves for the
    // whole transition. Reduced motion has no panel transition to follow.
    const slide = panel.getAnimations()[0];
    if (!slide) return;
    const closed = dialog.scrollHeight - panel.offsetHeight + dialog.offsetHeight - dialog.clientHeight;
    const height = closed + (panel.inert ? 0 : details.scrollHeight);
    const to = Math.min(height, parseFloat(getComputedStyle(dialog).maxHeight));
    if (Math.abs(to - from) > 1) {
      resize = dialog.animate({height: [from + 'px', to + 'px']}, {
        duration: slide.effect.getTiming().duration, easing: getComputedStyle(panel).transitionTimingFunction,
      });
    }
  }, icon('down', 16), label);
  toggle.setAttribute('aria-expanded', 'false');
  toggle.setAttribute('aria-controls', panel.id);
  return el('div', 'optional', toggle, panel);
}

export function guide(initial, recording, update) {
  const dlg = modal('Speech setup');
  const body = el('section', 'speech-guide');
  const error = el('p', 'form-error');
  error.setAttribute('role', 'alert');
  const controls = el('div', 'form-actions row');
  let state = initial, selectedTiny = initial.tiny, checked = false;
  const finish = button('finish-setup', recording ? 'Back to recording' : 'Done', 'btn primary', () => closeModal(dlg));
  const use = button('use-tiny', 'Use Tiny English', 'btn primary', () => {
    selectedTiny = true;
    closeModal(dlg);
  });
  const check = button('check-speech', 'Check setup', 'btn', async () => {
    check.disabled = true;
    error.textContent = '';
    check.textContent = 'Checking…';
    try {
      const next = await api('speech');
      if (!dlg.open || dlg.inert) return;
      checked = state.engineReady === next.engineReady && state.modelReady === next.modelReady;
      state = next;
      if (!state.tinyReady) selectedTiny = false;
      check.disabled = false;
      render();
      dlg.scrollTop = 0;
      controls.lastElementChild.focus({preventScroll: true});
    } catch (e) {
      error.textContent = e.message;
    } finally {
      check.textContent = 'Check setup';
      check.disabled = false;
      if (error.textContent && dlg.open && !dlg.inert) check.focus();
    }
  }, 'Check setup');

  function render() {
    const english = state.language === 'en';
    const tiny = english && state.tinyReady;
    const ready = state.ready || selectedTiny && state.engineReady && tiny;
    const offer = !ready && state.engineReady && tiny;
    const steps = el('ol', 'setup-steps');
    const step = (num, done, title, value) => el('li', done ? 'row done' : 'row',
      el('span', 'step-number', done ? icon('check') : num), el('span', '', title),
      el('span', 'small', value));
    steps.append(step(1, state.engineReady, 'Speech engine', state.engineReady ? 'Installed' : 'Needed'),
      step(2, state.modelReady || tiny, 'Speech model', state.modelReady || tiny ? 'Found' : 'Needed'));
    body.replaceChildren(el('div', 'row guide-title', el('span', 'mini-art', icon('logo', 24)),
      el('h3', '', ready ? 'Ready to transcribe' : offer ? 'Tiny English is available' : 'Setup needed')), steps);
    if (ready) {
      body.append(el('p', '', 'Select Transcribe on a saved recording. Your audio stays on this computer.'),
        el('p', 'small', 'Model · ' + (selectedTiny ? 'Tiny English' : state.model) + '   /   Language · ' + state.language));
    } else if (offer) {
      body.append(el('p', '', 'Use the English-only model for this tab. This keeps your launch settings and your recording in place.'));
    } else if (!state.engineReady) {
      body.append(el('h3', '', 'Install whisper.cpp'),
        el('p', 'small', 'Open another terminal and run this Homebrew command. Keep Testimony running, then choose Check setup.'),
        command('engine', engine),
        el('p', 'small', checked ? 'Still missing. Make sure whisper-cli is on the command path. If you changed PATH, restart Testimony in that terminal.' :
          'No Homebrew? Install it from brew.sh or add an existing whisper-cli to your PATH. You can record without speech setup.'));
    } else if (english) {
      body.append(el('h3', '', 'Download Tiny English'),
        el('p', 'small', 'In another terminal, run this once to download and verify the English model (78 MB). Then choose Check setup.'),
        command('model', download));
      if (checked) body.append(el('p', 'small warn', 'No complete model found. Wait for the download to finish. Move any incomplete ggml-tiny.en.bin aside before downloading again.'));
    } else {
      body.append(el('h3', '', 'Choose a multilingual model'),
        el('p', 'small', state.englishOnly ?
          'This model recognizes English only. Stop the server with Ctrl+C, then start it with a multilingual model, or with -language en for English speech.' :
          'Place the selected model file on this computer, then choose Check setup.'),
        el('p', 'small', 'Model · ' + state.model + '   /   Language · ' + state.language));
    }
    body.append(alternatives(english));
    check.classList.toggle('primary', !ready && !offer);
    controls.replaceChildren(check);
    if (ready || offer) controls.append(ready ? finish : use);
  }

  dlg.append(body, el('div', 'form-footer', error, controls));
  dlg.addEventListener('close', () => {
    if (state !== initial || selectedTiny !== initial.tiny) update(state, selectedTiny);
  });
  render();
  dlg.showModal();
}
