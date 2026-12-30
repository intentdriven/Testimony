// Exercise only the visible app and its public HTTP responses.
async function authorized(path, init) {
  const {apiFetch} = await import('./ui.js');
  return apiFetch(path.slice('/api/'.length), init);
}
const get = id => document.querySelector('[data-testid="' + id + '"]');
const click = id => {
  const node = get(id);
  if (!node || node.disabled) throw Error('Unavailable control: ' + id);
  node.click();
};
const check = (ok, message) => { if (!ok) throw Error(message); };
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));

async function waitFor(condition, label) {
  const limit = performance.now() + 6000;
  while (!await condition()) {
    if (performance.now() > limit) {
      if (typeof label === 'function') throw Error('Waiting for ' + label());
      throw Error('Waiting for ' + label + '. ' + document.body.innerText.slice(-380));
    }
    await sleep(20);
  }
}

function choose(id, name, data) {
  const dt = new DataTransfer();
  dt.items.add(new File([data], name));
  const field = get(id);
  field.files = dt.files;
  field.dispatchEvent(new Event('input', {bubbles: true}));
  field.dispatchEvent(new Event('change', {bubbles: true}));
}

function searchTimeline(term) {
  const field = get('search-timeline');
  field.value = term;
  field.dispatchEvent(new Event('input'));
}

// Let an action finish while a single browser request is in flight.
async function delayed(path, start, during, before = false) {
  const request = window.fetch;
  let release, resumed;
  window.fetch = async (url, init) => {
    if (url !== path || release) return request(url, init);
    const response = before ? null : await request(url, init);
    await new Promise(resolve => { release = resolve; });
    resumed = true;
    return response || request(url, init);
  };
  try {
    start();
    await waitFor(() => release, 'holding ' + path);
    await during();
  } finally {
    window.fetch = request;
    release?.();
  }
  await waitFor(() => resumed, 'resuming ' + path);
}

// Observe the recording the next workspace opens using a real media element.
function nextAudio() {
  const AudioElement = window.Audio;
  const player = new AudioElement();
  window.Audio = function() {
    window.Audio = AudioElement;
    return player;
  };
  return player;
}

// Let the test choose when metadata arrives.
function holdRecording(onDuration) {
  const player = nextAudio();
  let loadRecording;
  const mediaSeeks = [];
  if (onDuration) player.addEventListener('durationchange', onDuration, {once: true});
  const time = Object.getOwnPropertyDescriptor(HTMLMediaElement.prototype, 'currentTime');
  Object.defineProperty(player, 'currentTime', {
    get() { return time.get.call(player); },
    set(value) {
      mediaSeeks.push({value, duration: player.duration, readyState: player.readyState});
      time.set.call(player, value);
    },
  });
  Object.defineProperty(player, 'src', {set(url) {
    loadRecording = () => new Promise((resolve, reject) => {
      player.addEventListener('loadedmetadata', resolve, {once: true});
      player.addEventListener('error', reject, {once: true});
      player.setAttribute('src', url);
    });
  }});
  return {load: () => loadRecording(), mediaSeeks};
}

function checkLayout(step, root = document.querySelector('dialog[open]') || document.body) {
  const issues = [];
  for (const node of [root, ...root.querySelectorAll('section, aside, header, nav, .row, .player, button, a, select, input, textarea, summary')]) {
    if (!node.getClientRects().length || node.closest('[inert]')) continue;
    const name = node.dataset.testid || node.classList[0] || node.localName;
    if (node.matches('button, a, select, input, textarea, summary')) {
      const target = node.closest('.search') || node;
      const box = target.getBoundingClientRect();
      if (Math.min(box.width, box.height) < 43.9) issues.push(name + ' under 44');
    }
    if (!node.matches('input, textarea, select') && node.scrollWidth > node.clientWidth + 1) {
      issues.push(name + ' overflows by ' + (node.scrollWidth - node.clientWidth));
    }
  }
  check(!issues.length, step + ': ' + issues.join(', '));
}

// Include transparent controls over solid surfaces. Forced colors can
// change both the foreground and its backing independently.
function checkContrast(id) {
  const channels = color => color.match(/[\d.]+/g).map(Number);
  function over(back, front) {
    const alpha = front[3] ?? 1;
    return back.map((v, i) => v * (1 - alpha) + front[i] * alpha);
  }
  function luminance(rgb) {
    return rgb.reduce((sum, c, i) => {
      c /= 255;
      return sum + [0.2126, 0.7152, 0.0722][i] * (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4);
    }, 0.05);
  }
  const node = get(id);
  const layers = [];
  for (let e = node; e; e = e.parentElement) layers.unshift(channels(getComputedStyle(e).backgroundColor));
  const background = layers.reduce(over, [255, 255, 255]);
  const foreground = over(background, channels(getComputedStyle(node).color));
  const ratio = luminance(background) / luminance(foreground);
  check(Math.max(ratio, 1 / ratio) >= 4.5, 'Low contrast on ' + id);
}

function checkImportError() {
  click('save-session');
  const dialog = document.querySelector('dialog[open]');
  const error = dialog.querySelector('[role="alert"]');
  check(error.innerText.includes('Choose audio'), 'Expected input guidance');
  const bounds = error.getBoundingClientRect();
  const action = get('save-session');
  check(bounds.top >= 0 && bounds.bottom <= action.getBoundingClientRect().top &&
    document.elementFromPoint(bounds.x + 3, bounds.y + 4) === error, 'Error out of view');
  const footer = action.closest('.form-footer').getBoundingClientRect();
  check(Math.abs(footer.bottom - dialog.getBoundingClientRect().bottom) <= 2, 'Form continues behind the save button');
}

// The sample preview is an invitation to create a copy. Reading it or
// changing appearance should never create a session in the library.
async function settled(node) {
  await waitFor(() => !node.getAnimations().length, 'completion of the visual transition');
}

async function dismissDialog() {
  click('close-dialog');
  await waitFor(() => !document.querySelector('dialog[open]'), 'dialog dismissal');
}

async function appearanceChecks(large) {
  const root = document.documentElement;
  const welcome = get('explore-sample');
  const mark = document.querySelector('.topbar .brand-icon svg');
  const strokes = () => Array.from(mark.children, n => getComputedStyle(n).stroke);
  const ink = 'rgb(22, 26, 34)', blue = 'rgb(43, 95, 174)', red = 'rgb(198, 62, 59)', amber = 'rgb(227, 154, 46)';
  const marks = {
    light: [blue, red, amber, 'rgb(62, 154, 69)', blue, ink, ink, ink],
    dark: [ink, ink, ink, ink, ink, blue, red, amber],
  };
  const checkMark = () => check(mark?.getAttribute('aria-hidden') === 'true' &&
    String(strokes()) === String(marks[root.dataset.theme]), 'The mark does not match the ' + root.dataset.theme + ' appearance');
  checkMark();
  check(document.querySelector('.welcome h1')?.innerText === 'Start your first session', 'Incorrect empty library welcome');
  check(welcome.innerText.includes('00:22') && welcome.innerText.includes('I clicked save and nothing happened') &&
    welcome.innerText.includes('Narrated replay'), 'The invitation does not show the sample quote, time and narrated replay');
  const sidebar = document.querySelector('.sidebar');
  check((!get('search-sessions').offsetWidth || sidebar.inert) && get('welcome-record-session').offsetWidth && get('welcome-import-session').offsetWidth,
    'An empty library competes with the first-session actions');
  if (large) {
    check(parseFloat(getComputedStyle(root).fontSize) === 32 &&
      parseFloat(getComputedStyle(welcome).fontSize) >= 28, 'Default text size does not follow the browser');
    check(matchMedia('(prefers-reduced-motion: reduce)').matches, 'Reduced-motion fixture is inactive');
  } else {
    check(matchMedia('(prefers-color-scheme: dark)').matches && getComputedStyle(root).colorScheme === 'dark',
      'The first visit ignores the system appearance');
  }
  const description = (welcome.getAttribute('aria-describedby') || '').split(' ')
    .map(id => document.getElementById(id)?.textContent).join(' ');
  check(welcome.getAttribute('aria-label') === 'Explore a sample session' &&
    description.includes('00:22') && description.includes('I clicked save') && description.includes('Narrated replay'),
    'The sample button conceals the preview from screen readers');
  checkLayout('Welcome');
  function checkHeader() {
    const bar = document.querySelector('.workspace header');
    const bounds = bar.getBoundingClientRect();
    const mode = get('appearance').getBoundingClientRect();
    check(bar.contains(get('appearance')) && mode.top >= bounds.top && mode.right <= innerWidth &&
      Array.from(bar.querySelectorAll('button, a')).every(n => !n.offsetWidth || n.getBoundingClientRect().right <= mode.right + 1),
      'Appearance is missing from the top right of the header');
    check(!get('sample-copy'), 'The library offers a permanent sample shortcut');
  }
  checkHeader();
  const theme = get('appearance');
  const chooseTheme = mode => {
    theme.value = mode;
    theme.dispatchEvent(new Event('change'));
    check(getComputedStyle(root).colorScheme === (mode === 'system' ?
      (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light') : mode), 'Wrong appearance after ' + mode);
    checkMark();
  };
  chooseTheme('dark');
  chooseTheme('light');
  check(localStorage.getItem('testimony.appearance') === 'light', 'This browser lost the chosen appearance');
  chooseTheme('system');
  check(!localStorage.getItem('testimony.appearance'), 'The system setting kept a manual override');
  function checkMotion(node, label) {
    const moving = node.getAnimations().some(a => a.effect.getTiming().duration >= 200);
    check(moving !== large, label + ' ignores the requested motion preference');
  }
  const checkFrost = background => {
    if (!matchMedia('(prefers-reduced-transparency: reduce), (forced-colors: active)').matches) {
      check(getComputedStyle(background).filter.includes('blur('), 'The screen behind the overlay is still legible');
    }
  };
  await settled(sidebar);
  click('show-library');
  checkMotion(sidebar, 'Opening the library');
  await settled(sidebar);
  checkFrost(document.querySelector('.workspace'));
  check(document.activeElement === get('search-sessions') && document.querySelector('.workspace').inert,
    'Opening the library leaves keyboard focus behind the drawer');
  checkLayout('Drawer');
  check(!get('dismiss-library').innerText, 'The backdrop prints a second close label over the page');
  document.activeElement.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}));
  check(document.activeElement === get('show-library') && !document.querySelector('.workspace').inert,
    'Closing the library failed to restore keyboard focus');
  checkMotion(sidebar, 'Closing the library');
  check(sidebar.inert, 'Focus can move back into the closing drawer');
  await settled(sidebar);
  click('welcome-setup');
  await waitFor(() => get('setup-alternatives'), 'terminal options');
  await settled(document.querySelector('dialog[open]'));
  checkStepAlignment();
  await checkModelDisclosure();
  await dismissDialog();
  get('welcome-import-session').focus();
  click('welcome-import-session');
  await waitFor(() => get('audio-file'), 'an import from the welcome screen');
  const modal = document.querySelector('dialog[open]');
  checkMotion(modal, 'Opening a dialog');
  await settled(modal);
  checkFrost(document.getElementById('app'));
  click('add-evidence');
  const longName = 'Alice-reviews-the-display-preferences-and-saves-changes.wav';
  choose('audio-file', longName, 'clip');
  check(get('audio-file').closest('label').innerText.includes(longName), 'Selected file name is truncated');
  checkLayout('Import');
  click('remove-audio-file');
  check(!get('audio-file').files.length && !get('audio-offset').offsetWidth &&
    get('audio-file').closest('label').innerText.includes('Choose file'), 'Removing audio left its offset or filename');
  choose('interaction-file', 'interactions.jsonl', 'partial');
  check(get('start-ms').offsetWidth, 'No interaction start field');
  click('remove-interaction-file');
  check(!get('start-ms').offsetWidth && !get('remove-interaction-file').offsetWidth,
    'Removing the log left the clock field or remove action visible');
  click('close-dialog');
  checkMotion(modal, 'Closing a dialog');
  await waitFor(() => !modal.open, 'import closing');
  check(document.activeElement === get('welcome-import-session'), 'Dismissed import lost its opener');
  check(!(await (await authorized('/api/sessions')).json()).sessions.length, 'A preview created a session');
  welcome.focus();
  const request = window.fetch;
  window.fetch = async (url, init) => {
    if (url !== '/api/sample') return request(url, init);
    await sleep(70);
    return new Response('Cannot save the sample.', {status: 500});
  };
  try {
    click('explore-sample');
    await waitFor(() => !welcome.disabled, 'sample retry');
    check(document.activeElement === welcome && !welcome.disabled,
      'A failed sample request lost the keyboard retry action');
  } finally {
    window.fetch = request;
  }
  await delayed('/api/sample', () => click('explore-sample'), () => {
    check(welcome.disabled && !get('sample-copy'), 'Another action can create the same pending sample');
  });
  await waitFor(() => get('entry-utt-004'), 'the previewed session');
  check(document.activeElement === get('session-details'), 'Opening the sample lost keyboard focus');
  const word = get('entry-utt-004');
  check(word.innerText.includes('I clicked save and nothing happened') && !word.innerText.includes('Hmmm') && word.querySelector('time').innerText === '00:22',
    'The sample invitation differs from the saved timeline');
  checkLayout('Session');
  checkHeader();
  check(!get('explore-sample'), 'Sample invitation is visible during review');
  if (!large) {
    await settled(sidebar);
    click('collapse-sidebar');
    checkMotion(sidebar, 'Collapsing the desktop library');
    await settled(sidebar);
    check(sidebar.inert && document.activeElement === get('show-library'), 'Hidden library remains reachable');
    click('show-library');
    checkMotion(sidebar, 'Expanding the desktop library');
    await settled(sidebar);
    check(document.activeElement === get('search-sessions'), 'Expanding the library lost search focus');
  }
  if (large) click('mobile-findings');
  for (const id of ['speed', 'filter-findings']) {
    const menu = get(id);
    const arrow = menu.parentElement.querySelector('svg');
    const edge = menu.getBoundingClientRect().right;
    const bounds = arrow?.getBoundingClientRect();
    check(menu instanceof HTMLSelectElement && bounds && bounds.right < edge - 7 &&
      bounds.left >= edge - parseFloat(getComputedStyle(menu).paddingRight),
      'Menu label and arrow compete for space on ' + id);
  }
  check(get('finding-F-002').querySelector('.badge svg') && get('finding-F-001').querySelector('.badge svg'),
    'The review states have no visible marks');
  click('finding-F-002');
  check(get('entry-utt-006').querySelector('mark') && get('entry-utt-006').getAttribute('aria-current') === 'true',
    'The selected quote is missing its current-row indication');
  if (large) click('mobile-findings');
  click('duplicate-F-002');
  checkLayout('Review');
  click('session-details');
  checkLayout('Details');
  await dismissDialog();

  history.back();
  await waitFor(() => get('welcome-import-session'), 'the original welcome screen');
  get('welcome-import-session').focus();
  click('welcome-import-session');
  await waitFor(() => get('audio-file'), 'import after returning from review');
  click('add-evidence');
  choose('transcript-file', 'transcript.jsonl', '{"id":"utt-001","t0":1,"t1":2,"text":"Ready."}');
  click('save-session');
  await waitFor(() => get('entry-utt-001'), 'opening a transcript from the initial view');
  check(document.activeElement === get('session-details'), 'A successful import lost its keyboard position');
}

// Supply only a generated mock to the display picker. The browser records
// and plays the actual media. These tests never request the operator's screen.
// Some encoders wrap blocks with alpha data in BlockGroup. Only a group
// without a ReferenceBlock is a valid seek point, even with track 1.
async function webmCues() {
  const {indexRecording} = await import('/webm.js');
  const header = [0x18, 0x53, 0x80, 0x67, 0xff, 0x15, 0x49, 0xa9, 0x66, 0x87, 0x2a, 0xd7, 0xb1, 0x83, 0x0f, 0x42, 0x40];
  const cluster = [0x1f, 0x43, 0xb6, 0x75, 0xff, 0xe7, 0x82];
  const block = [0xa1, 0x84, 0x81, 0, 0, 0];
  const frames = [...cluster, 0, 0, 0xa0, 0x86, ...block,
    ...cluster, 0x0b, 0xb8, 0xa0, 0x89, ...block, 0xfb, 0x81, 0xff,
    ...cluster, 0x13, 0x88, 0xa0, 0x86, ...block];
  const raw = new Blob([new Uint8Array([...header, ...frames])], {type: 'video/webm'});
  const movie = await indexRecording(raw, 6000);
  const data = new DataView(await movie.arrayBuffer());
  check(movie.size === raw.size + 60 && data.getFloat64(23) === 6000 && data.getUint32(31) === 0x1c53bb6b,
    'Missing duration or cues for grouped WebM blocks');
  const first = 31 + 8, second = first + 19;
  check(data.getUint32(first + 4) === 0 && data.getUint32(second + 4) === 5000 &&
    data.getUint32(first + 15) === 72 && data.getUint32(second + 15) === 109,
    'A non-keyframe or wrong offset entered the index');
  check(frames.every((b, i) => data.getUint8(77 + i) === b), 'An encoded block changed');
  check(await indexRecording(movie, 7000) === movie, 'Reindexed an existing recording');
  const truncated = raw.slice(0, raw.size - 1);
  check(await indexRecording(truncated, 6000) === truncated, 'Indexed incomplete blocks');
}

async function microphoneClock() {
  let advances = false, reads = 0, track;
  const camera = navigator.mediaDevices;
  const mic = camera.getUserMedia.bind(camera);
  camera.getUserMedia = async (...args) => {
    const stream = await mic(...args);
    track = stream.getAudioTracks()[0];
    return stream;
  };
  let display = false;
  Object.defineProperty(camera, 'getDisplayMedia', {value: () => { display = true; throw Error(); }, configurable: true});
  const NativeAudio = window.AudioContext;
  window.AudioContext = class extends NativeAudio {
    get currentTime() { reads++; return advances ? super.currentTime : 0; }
  };
  async function pending() {
    track = null;
    reads = 0;
    click('welcome-record-session');
    await waitFor(() => get('start-recording'), 'clock test');
    click('start-recording');
    await waitFor(() => track && (reads > 1 || get('stop-recording')), 'checking the microphone clock');
    check(!display && !get('stop-recording') && get('start-recording')?.disabled,
      'Recording began with a stalled audio clock');
  }
  await pending();
  click('close-dialog');
  await waitFor(() => track.readyState === 'ended' && !get('start-recording'), 'canceling a stalled microphone');
  await pending();
  advances = true;
  await waitFor(() => get('stop-recording'), 'a live microphone clock');
  await sleep(300);
  click('stop-recording');
  await waitFor(() => get('save-session') && track.readyState === 'ended', 'stopping a live microphone');
  check(!display, 'Audio capture requested the display without consent');
  click('save-session');
  await waitFor(() => get('transcribe'), 'saving microphone audio');
}

async function interruptedRecording() {
  const frame = document.createElement('canvas');
  const ctx = frame.getContext('2d');
  const camera = navigator.mediaDevices;
  let requests = 0;
  Object.defineProperty(camera, 'getDisplayMedia', {value: async () => {
    requests++;
    const stream = frame.captureStream(20);
    stream.getVideoTracks()[0].getSettings = () => ({displaySurface: 'browser'});
    return stream;
  }, configurable: true});
  const Worklet = window.AudioWorkletNode;
  const Recorder = window.MediaRecorder;
  window.AudioWorkletNode = class extends Worklet {
    constructor(...args) {
      super(...args);
      // A stopped worklet that has received no input has one empty flush.
      const port = {postMessage() { port.onmessage({data: {done: true, data: new ArrayBuffer(0), peak: 0}}); }};
      Object.defineProperty(this, 'port', {value: port});
    }
  };
  const drawing = setInterval(() => ctx.fillRect(0, 0, 16, 16), 50);
  try {
    click('welcome-record-session');
    await waitFor(() => get('record-screen'), 'starting the interrupted capture');
    click('record-screen');
    click('start-recording');
    await waitFor(() => get('stop-recording'), 'the first clip');
    await sleep(450);
    click('stop-recording');
    await waitFor(() => get('rescue-video') && get('start-recording'), 'recovering video without audio');
    const first = get('rescue-video').href;
    check(!get('save-session') && first.startsWith('blob:'), 'Missing recovery for a failed microphone');
    checkLayout('First clip recovery');
    window.AudioWorkletNode = Worklet;
    let discard = false;
    window.confirm = () => discard;
    click('start-recording');
    check(requests === 1 && get('rescue-video')?.href === first, 'Starting again discards unsaved footage silently');
    discard = true;
    const before = Date.now();
    click('start-recording');
    await waitFor(() => get('stop-recording'), 'a second clip');
    await sleep(450);
    click('stop-recording');
    await waitFor(() => get('save-session'), 'saving the second clip');
    const fetchSession = window.fetch;
    window.fetch = () => Promise.reject(new Error('No connection'));
    try {
      click('save-session');
      await waitFor(() => get('rescue-recording'), 'recovering second audio');
      check(get('rescue-video')?.href.startsWith('blob:') && get('rescue-video').href !== first, 'Second video recovery missing');
      checkLayout('Second clip recovery');
    } finally { window.fetch = fetchSession; }
    const epoch = Number(get('rescue-start')?.textContent);
    click('add-recorded-actions');
    choose('interaction-file', 'broken.jsonl', 'incomplete');
    click('save-session');
    await waitFor(() => !get('save-session').disabled &&
      document.querySelector('.form-error').innerText.includes('JSONL'), 'a malformed optional action log');
    check(epoch >= before && epoch <= Date.now() && get('remove-interaction-file')?.offsetWidth,
      'Recovery lacks the session start or a way to detach a broken action log');
    click('remove-interaction-file');
    check(!get('interaction-file').files.length && document.activeElement === get('interaction-file'),
      'Cannot clear the invalid optional log and return to its chooser');
    click('save-session');
    await waitFor(() => get('transcribe'), 'saving without the broken action log');
    const detail = await (await authorized('/api/sessions/' + location.hash.slice(1))).json();
    check(detail.manifest.t0_epoch_ms === epoch && detail.audio && detail.video && !detail.interactions,
      'Recovery changed the clock or media after removing a broken log');
    checkMedia(true, true);
    check(get('export-report')?.offsetWidth, 'A saved recording has no export until transcription');
    click('export-report');
    await waitFor(() => get('download-archive'), 'exporting a recording without speech');
    const dialog = document.querySelector('dialog[open]');
    check(dialog.innerText.includes('audio.wav') && dialog.innerText.includes('screen.webm') &&
      !dialog.innerText.includes('timeline.jsonl') && dialog.innerText.includes('private') &&
      dialog.innerText.toLowerCase().includes('timeline'), 'Incorrect recording-only export preview');
    const report = await (await fetch(get('download-report').href)).text();
    check(report.includes('Timeline unavailable') && report.includes('[Audio](audio.wav)') &&
      report.includes('[Screen recording](screen.webm)'), 'Missing original recording links before transcription');
    click('download-archive');
    await waitFor(async () => (await (await fetch('/downloads')).text()).includes('-session.zip'),
      'ZIP before transcription');
    checkLayout('Recording before transcription');
    await waitFor(() => !document.querySelector('dialog[open]'), 'finishing the download');

    click('export-report');
    await waitFor(() => get('download-archive'), 'second recording preview');
    const transcript = await authorized('/api/sessions/' + location.hash.slice(1) + '/transcribe', {method: 'POST'});
    check(transcript.ok, 'The second tab could not transcribe this recording');
    click('download-report');
    await waitFor(() => document.querySelector('dialog [role=alert]')?.innerText.includes('changed'),
      'stopping a recording-only download after a second tab adds speech');
    check(document.activeElement === get('download-report') && !(await (await fetch('/downloads')).text()).includes('.md'),
      'A changed recording downloaded new speech or lost focus');
    await dismissDialog();

    // Losing the encoder is different from losing the microphone. Keep
    // the only video copy available even after a failed audio-only save.
    location.hash = '';
    await waitFor(() => get('welcome-record-session'), 'another take');
    let encoder;
    window.MediaRecorder = class extends Recorder {
      constructor(...args) { super(...args); encoder = this; }
    };
    click('welcome-record-session');
    await waitFor(() => get('record-screen'), 'an interrupted video');
    click('record-screen');
    click('start-recording');
    await waitFor(() => get('stop-recording'), 'recording video and sound');
    await sleep(550);
    encoder.dispatchEvent(new Event('error'));
    await waitFor(() => get('rescue-video') && get('save-session'), 'recovering the interrupted video');
    const backup = get('rescue-video').href;
    let prompts = 0;
    window.confirm = () => { prompts++; return discard; };
    click('add-recorded-actions');
    choose('interaction-file', 'broken.jsonl', 'partial');
    click('save-session');
    await waitFor(() => get('rescue-recording') && !get('save-session').disabled, 'retry after the audio save fails');
    check(prompts === 1 && /without video/i.test(get('save-session').innerText), 'Missing audio-only warning on retry');
    click('remove-interaction-file');
    discard = false;
    click('save-session');
    check(prompts === 2 && get('rescue-video')?.href === backup,
      'Canceling a save discarded the last video copy');
    click('rescue-video');
    await waitFor(async () => {
      const response = await fetch('/download.webm');
      return response.ok && (await response.blob()).size > 0;
    }, 'the actual partial video download');
    discard = true;
    click('save-session');
    await waitFor(() => get('transcribe'), 'saving audio with consent');
    check(prompts === 3 && !get('watch-screen'), 'A partial video was saved');
    checkMedia(true, false);

    // A recorder may reject stop synchronously. A good microphone track
    // still belongs to the participant and must be saveable.
    location.hash = '';
    await waitFor(() => get('welcome-record-session'), 'a take with a failing encoder');
    let track;
    window.MediaRecorder = class extends Recorder {
      constructor(...args) { super(...args); track = this.stream.getVideoTracks()[0]; }
      stop() { throw new DOMException('Encoder unavailable', 'InvalidStateError'); }
    };
    click('welcome-record-session');
    await waitFor(() => get('record-screen'), 'screen capture after an interruption');
    click('record-screen');
    click('start-recording');
    await waitFor(() => get('stop-recording'), 'a final recording');
    await sleep(550);
    click('stop-recording');
    await waitFor(() => get('save-session'), 'saving audio after an encoder failed to stop');
    check(track.readyState === 'ended' && /without video/i.test(get('save-session').innerText),
      'An encoder failure left screen sharing on or hid audio recovery');
    click('save-session');
    await waitFor(() => get('transcribe'), 'the audio recovered from a failed encoder');
    checkMedia(true, false);
  } finally {
    window.MediaRecorder = Recorder;
    window.AudioWorkletNode = Worklet;
    clearInterval(drawing);
  }
}

async function recordScreen() {
  const camera = navigator.mediaDevices;
  const frame = document.createElement('canvas');
  frame.width = 480;
  frame.height = 270;
  const ctx = frame.getContext('2d');
  function draw(saved) {
    ctx.fillStyle = saved ? '#195f44' : '#1b3070';
    ctx.fillRect(0, 0, frame.width, frame.height);
    ctx.fillStyle = '#fff';
    ctx.font = 'bold 38px sans-serif';
    ctx.fillText(saved ? 'Changes saved' : 'Save changes', 65, 135);
  }

  Object.defineProperty(camera, 'getDisplayMedia', {value: undefined, configurable: true});
  click('welcome-record-session');
  await waitFor(() => get('start-recording'), 'microphone without display sharing');
  check(!get('record-screen') && document.querySelector('.media').innerText.includes('audio only'),
    'A browser without display capture offers the option or no explanation');
  await recordAndSave(380);
  await waitFor(() => get('transcribe') && !get('play').disabled, 'audio without display capture');
  checkMedia(true, false);
  click('play');
  await waitFor(() => +get('seek').value > 0, 'listening without a screen API');
  location.hash = '';
  await waitFor(() => get('welcome-record-session'), 'another recording after audio only');

  let calls = 0, source = '', track, displayOptions, confirm;
  const mic = camera.getUserMedia.bind(camera);
  let micCalls = 0;
  camera.getUserMedia = (...args) => { micCalls++; return mic(...args); };
  Object.defineProperty(camera, 'getDisplayMedia', {value: async options => {
    if (source === 'late') {
      await new Promise(resolve => { confirm = resolve; });
      source = 'browser';
    } else calls++;
    displayOptions = options;
    if (!source) throw new DOMException('No selection', 'NotAllowedError');
    draw(false);
    const stream = frame.captureStream(20);
    track = stream.getVideoTracks()[0];
    const settings = track.getSettings();
    track.getSettings = () => ({...settings, displaySurface: source});
    return stream;
  }, configurable: true});
  click('welcome-record-session');
  await waitFor(() => get('start-recording'), 'recording options');
  check(get('record-screen') && !get('record-screen').checked && !calls, 'No explicit opt-in for screen recording');
  checkLayout('Share a window');
  source = 'late';
  click('record-screen');
  click('start-recording');
  await waitFor(() => confirm, 'pending surface chooser');
  click('close-dialog');
  confirm();
  await waitFor(() => !get('start-recording') && track?.readyState === 'ended', 'a late answer after closing the dialog');
  click('welcome-record-session');
  await waitFor(() => get('start-recording'), 'a fresh surface choice');
  check(!get('record-screen').checked && !micCalls, 'Visual consent was carried to a new recording');
  source = '';
  track = null;
  click('record-screen');
  click('start-recording');
  await waitFor(() => !get('start-recording').disabled && document.querySelector('.form-error').innerText.includes('screen'),
    'canceling screen permission');
  check(calls === 1 && !get('stop-recording'), 'Cancel started another recording');
  source = 'monitor';
  click('start-recording');
  await waitFor(() => track?.readyState === 'ended' && !get('start-recording').disabled, 'refusing the entire desktop');
  check(!micCalls, 'The microphone started before a valid display choice');
  source = 'window';
  click('start-recording');
  await waitFor(() => get('stop-recording'), 'screen and microphone');
  check(calls === 3 && micCalls === 1 && displayOptions.audio === false && get('record-screen').disabled, 'System audio or unrequested surface');
  const from = performance.now();
  const drawing = setInterval(() => draw(performance.now() - from > 900), 50);
  let clicked;
  try {
    await sleep(4100);
    clicked = Date.now();
    await sleep(3700);
    track.dispatchEvent(new Event('ended'));
    await waitFor(() => get('save-session'), 'stopping when the window closes');
  } finally {
    clearInterval(drawing);
  }
  check(track.readyState === 'ended', 'The shared stream is still live');
  click('add-recorded-actions');
  choose('interaction-file', 'interactions.jsonl', JSON.stringify({t: clicked, kind: 'click', text: 'Save', route: '#general'}));
  const request = window.fetch;
  window.fetch = (url, options) => url === '/api/sessions' && options?.method === 'POST' ?
    Promise.resolve(new Response('Server interrupted', {status: 503})) : request(url, options);
  try {
    click('save-session');
    await waitFor(() => get('rescue-video') && get('rescue-recording'), 'both recovery downloads');
    checkLayout('Recovery with video');
  } finally {
    window.fetch = request;
  }
  click('rescue-video');
  let rescue;
  await waitFor(async () => {
    const download = await fetch('/download.webm');
    if (!download.ok) return false;
    rescue = new Uint8Array(await download.arrayBuffer());
    return rescue.length > 300;
  }, 'recovery download from the browser');
  click('save-session');
  await waitFor(() => get('transcribe') && get('entry-ev-001'), 'saving a shared window and its action');
  const path = '/api/sessions/' + location.hash.slice(1);
  const screen = await authorized(path + '/video');
  const media = new Uint8Array(await screen.arrayBuffer());
  check(screen.ok && media.length > 300 && media.length === rescue.length && media.every((b, i) => b === rescue[i]),
    'The screen recovery download differs from saved evidence');
  const view = await (await authorized(path)).json();
  check(view.video && view.audio && view.timeline[0].t > 3.9 && view.timeline[0].t < 5,
    'The recorded click is missing or uses the wrong clock');
  const player = document.createElement('video');
  player.muted = true;
  player.src = view.links.video;
  await waitFor(() => player.readyState >= 2, 'screen preview');
  player.currentTime = 1.6;
  await waitFor(() => player.readyState >= 2 && !player.seeking, 'seeking in the saved video');
  ctx.drawImage(player, 0, 0);
  check(ctx.getImageData(8, 8, 1, 1).data[1] > 80, 'Seeking shows the first frame instead of the saved state');
  player.removeAttribute('src');
  player.load();

  check(get('watch-screen') && !document.querySelector('video'), 'Screen playback missing or started without a request');
  click('transcribe');
  await waitFor(() => get('entry-utt-001'), 'speech alongside the recorded action');
  click('entry-utt-001');
  check(get('jump-ev-001') && get('replay-ev-001') && get('replay-utt-001') && !document.querySelector('video'),
    'Missing replay options on the sentence and nearby click');
  checkLayout('Screen replay choices');
  click('replay-utt-001');
  await waitFor(() => get('movie')?.currentTime > 1.65 && !get('movie').paused, 'automatic clip at a sentence');
  const clip = get('movie');
  const voice = document.querySelector('dialog audio');
  const slider = get('clip-seek');
  check(clip.muted && clip.currentTime < 4.1 && +slider.min === 1.6 && +slider.max === 7, 'Wrong speech clip bounds');
  ctx.drawImage(clip, 0, 0);
  check(ctx.getImageData(8, 8, 1, 1).data[1] > 80, 'The replay frame does not match the action');
  await waitFor(() => voice && !voice.paused && Math.abs(voice.currentTime - clip.currentTime) < 0.3, 'aligned narration');
  checkLayout('Screen replay');
  // A temporary stall can occur between successful seeks. The media clock
  // remains authoritative even while the browser still schedules repaints.
  clip.dispatchEvent(new Event('waiting'));
  await sleep(220);
  check(voice.paused, 'A stalled frame restarted the microphone before video resumed');
  clip.dispatchEvent(new Event('playing'));
  await waitFor(() => !voice.paused && Math.abs(voice.currentTime - clip.currentTime) < 0.3, 'resuming narration after a stall');
  click('narration');
  await sleep(120);
  check(voice.paused && get('narration').getAttribute('aria-pressed') === 'false', 'Muted narration resumed on the next frame');
  click('narration');
  await waitFor(() => !voice.paused && Math.abs(voice.currentTime - clip.currentTime) < 0.3, 'turning narration back on');
  click('clip-play');
  check(clip.paused && voice.paused, 'Pause left the narration running');
  const frameTime = clip.currentTime;
  const reportDuration = value => {
    Object.defineProperty(clip, 'duration', {configurable: true, value});
    clip.dispatchEvent(new Event('durationchange'));
  };
  reportDuration(6);
  check(+slider.max === 6 && slider.getAttribute('aria-valuetext').endsWith('00:06') &&
    clip.paused && voice.paused && clip.currentTime === frameTime, 'A measured duration lost the paused range or frame');
  reportDuration(10);
  check(+slider.max === 7, 'A revised duration lost the sentence window');
  delete clip.duration;
  slider.value = 6.6;
  slider.dispatchEvent(new Event('input'));
  click('clip-play');
  await waitFor(() => clip.paused && clip.currentTime >= 6.99 && voice.paused, 'automatic clip stop');
  check(clip.currentTime < 7.4 && !clip.ended, 'Clip continued to the end of the file');
  click('clip-play');
  await waitFor(() => !clip.paused && clip.currentTime < 4.1, 'playing the clip again');
  reportDuration(1);
  check(clip.paused && voice.paused && slider.disabled && get('clip-play').disabled &&
    document.querySelector('dialog[open] [role="status"]').textContent.includes('outside'),
    'A clip outside the measured recording kept playing');
  click('close-dialog');
  check(clip.paused && voice.paused, 'Sound or video continued during dismissal');
  await waitFor(() => !get('movie'), 'return to the selected sentence');
  check(!clip.hasAttribute('src') && !voice.hasAttribute('src') && get('nearby') && +get('seek').value === 4.1,
    'Closing replay lost the sentence or kept a media resource');
  click('replay-ev-001');
  await waitFor(() => get('movie') && !get('movie').paused, 'a clip around the click');
  check(Math.abs(+get('clip-seek').min - (view.timeline[0].t - 2.5)) < 0.001 &&
    Math.abs(+get('clip-seek').max - (view.timeline[0].t + 2.5)) < 0.001, 'Wrong action interval');
  click('close-dialog');
  await waitFor(() => !get('movie'), 'closing the action');
  get('speed').value = '1.5';
  get('speed').dispatchEvent(new Event('change'));
  click('watch-screen');
  await waitFor(() => get('movie')?.currentTime >= 4.1 && !get('movie').paused, 'watching from the playhead');
  check(+get('clip-seek').min === 0 && +get('clip-seek').max > 7.2, 'No full screen playback');
  check(get('movie').playbackRate === 1.5 && document.querySelector('dialog audio').playbackRate === 1.5,
    'Screen playback ignored the chosen speed');
  click('close-dialog');
  await waitFor(() => !get('movie'), 'closing playback at the selected speed');

  // Some unindexed recordings expose the duration only at the very end.
  const proto = HTMLVideoElement.prototype;
  const duration = Object.getOwnPropertyDescriptor(proto, 'duration');
  Object.defineProperty(proto, 'duration', {configurable: true, get: () => Infinity});
  try {
    click('watch-screen');
    await waitFor(() => get('movie')?.controls, 'fallback video controls');
    const alt = document.querySelector('dialog audio');
    check(get('narration').offsetWidth > 0, 'No way to mute narration with the native video controls');
    await get('movie').play();
    await waitFor(() => !alt.paused, 'fallback narration');
    get('movie').playbackRate = 0.75;
    await waitFor(() => alt.playbackRate === 0.75, 'narration following native playback speed');
    check(document.querySelector('dialog[open] [role="status"]').textContent.includes('video controls'),
      'Native playback lost the duration guidance');
    click('narration');
    check(alt.paused && !get('movie').paused, 'Narration switch did not mute only the microphone');
    Object.defineProperty(get('movie'), 'duration', {configurable: true, value: 8});
    get('movie').dispatchEvent(new Event('durationchange'));
    check(get('movie').controls && !get('movie').paused && alt.paused &&
      !document.querySelector('dialog[open] [role="status"]').textContent,
      'A late duration interrupted native playback or left stale guidance');
  } finally {
    if (duration) Object.defineProperty(proto, 'duration', duration);
    else delete proto.duration;
  }
  const abandoned = get('movie');
  location.hash = '';
  await waitFor(() => !get('movie') && get('welcome-import-session'), 'leaving the session during replay');
  check(abandoned.paused && !abandoned.hasAttribute('src'), 'Playback survived a workspace change');

  const wav = await (await authorized(path + '/audio')).blob();
  click('welcome-import-session');
  await waitFor(() => get('add-evidence'), 'restoring the recovery copies');
  click('add-evidence');
  check(get('video-file'), 'The backup video cannot be restored with its WAV');
  choose('video-file', 'screen.webm', rescue);
  click('save-session');
  await waitFor(() => document.querySelector('.form-error').innerText.includes('audio'), 'missing narration');
  choose('audio-file', 'recording.wav', wav);
  get('audio-offset').value = '1.25';
  choose('transcript-file', 'transcript.jsonl', '{"id":"utt-001","t0":4.1,"t1":4.5,"text":"Change theme."}');
  click('save-session');
  await waitFor(() => get('watch-screen') && get('entry-utt-001'), 'the recovered recording');
  click('entry-utt-001');
  click('replay-utt-001');
  await waitFor(() => {
    const audio = document.querySelector('dialog audio'), video = get('movie');
    return video && audio && !audio.paused && Math.abs(video.currentTime - audio.currentTime - 1.25) < 0.3;
  }, 'offset narration without a click log');
  click('close-dialog');
}

function checkMedia(audio, video) {
  const local = document.querySelector('.byline .local-status');
  check(local?.offsetWidth && local.innerText === 'On this computer' &&
    !document.querySelector('.sidebar').innerText.includes('On this computer'), 'Local status is missing or repeated in the sidebar');
  const label = get('playback-media');
  const tracks = label?.querySelectorAll('[role=img]');
  check(label?.offsetWidth && tracks.length === 2 &&
    tracks[0].getAttribute('aria-label') === (audio ? 'Audio' : 'No audio') &&
    tracks[1].getAttribute('aria-label') === (video ? 'Video' : 'No video') &&
    tracks[0].querySelector('svg') && tracks[1].querySelector('svg'),
    'Audio and video need independent icons for the available files');
  check(tracks[1].getBoundingClientRect().left - tracks[0].getBoundingClientRect().right >= 8,
    'Audio and video icons are crowded');
  check(label.innerText.trim() === (audio ? (video ? 'Audio and video' : 'Audio only') : 'Silent replay'),
    'Missing playback mode label');
  const css = getComputedStyle(label), key = getComputedStyle(label.closest('.legend').querySelector('.key') || label.parentElement);
  check(css.color === key.color && css.fontSize === key.fontSize && css.fontWeight === key.fontWeight &&
    css.backgroundColor === 'rgba(0, 0, 0, 0)' && !label.classList.contains('badge'), 'Playback mode differs from the legend');
  check(!document.querySelector('.playback-hint') && !document.querySelector('.player').innerText.includes('without sound') &&
    get('play').getAttribute('aria-describedby') === label.id, 'Playback description is repeated or disconnected');
  const privacy = getComputedStyle(local);
  check(parseFloat(privacy.borderRadius) >= 12 && privacy.backgroundColor !== 'rgba(0, 0, 0, 0)', 'Missing privacy pill');
}

async function replayRecovery() {
  // Simulate a browser that requires a gesture for one of the tracks.
  const original = HTMLMediaElement.prototype.play;
  const hint = () => document.querySelector('dialog[open] [role="status"]')?.textContent;
  for (const [track, prompt, action] of [['VIDEO', 'Press Play', 'clip-play'], ['AUDIO', 'Turn on narration', 'narration']]) {
    HTMLMediaElement.prototype.play = function () {
      if (this.closest('dialog') && this.tagName === track) {
        return Promise.reject(new DOMException('User gesture required', 'NotAllowedError'));
      }
      return original.call(this);
    };
    try {
      click('watch-screen');
      await waitFor(() => hint()?.includes(prompt), 'blocked ' + track);
    } finally {
      HTMLMediaElement.prototype.play = original;
    }
    if (track === 'AUDIO') click('clip-play');
    click(action);
    if (track === 'AUDIO') {
      check(get('movie').paused && !hint() && get('narration').getAttribute('aria-pressed') === 'true',
        'Paused video asks to turn on enabled narration');
      click('clip-play');
    }
    const voice = document.querySelector('dialog[open] audio');
    await waitFor(() => !voice.paused && !get('movie').paused && !hint(), 'clear advice after resuming ' + track);
    if (track === 'AUDIO') {
      voice.src = '/'; // A real response that cannot be decoded as a recording.
      voice.load();
      await waitFor(() => get('narration').disabled && hint()?.includes('unavailable'), 'unavailable microphone');
      check(get('narration').getAttribute('aria-pressed') === 'false' && !get('movie').paused,
        'Unavailable narration remains on or interrupts video');
    }
    await dismissDialog();
  }
}

async function sampleReplay() {
  checkMedia(true, true);
  check(get('watch-screen') && !document.querySelector('video'), 'Screen replay must wait for a request');
  click('entry-utt-004');
  check(get('jump-ev-004')?.innerText.includes('Save'), 'Missing sample Save action');
  click('replay-utt-004');
  // While the browser fetches the replay module, the timeline is still live.
  click('play');
  await waitFor(() => get('movie'), 'opening the sample replay');
  const movie = get('movie');
  const voice = document.querySelector('dialog audio');
  await waitFor(() => movie.readyState >= 2 && movie.currentTime > 19.5 && !movie.paused &&
    !voice.paused && !voice.muted && Math.abs(voice.currentTime - movie.currentTime) < 0.3, 'narrated sample clip');
  check(get('play').getAttribute('aria-label') === 'Play recording', 'Timeline audio overlaps the screen replay');
  const position = get('seek').value;
  const slider = get('clip-seek');
  check(+slider.min === 19.5 && +slider.max < 31 && Math.abs(movie.duration - 82) < 0.01 &&
    voice.duration === 82 && movie.videoWidth > 0, 'Missing recording or wrong sample duration');
  checkLayout('Narrated sample');
  await dismissDialog();
  click('watch-screen');
  await waitFor(() => +get('clip-seek')?.max === 82 && !get('movie').paused, 'whole sample');
  click('clip-play');
  const canvas = document.createElement('canvas');
  const ctx = canvas.getContext('2d', {willReadFrequently: true});
  async function background(t) {
    const scrubber = get('clip-seek');
    scrubber.value = t;
    scrubber.dispatchEvent(new Event('input'));
    const video = get('movie');
    await waitFor(() => video.readyState >= 2 && !video.seeking && Math.abs(video.currentTime - t) < 0.01,
      'sample screen at ' + t);
    ctx.drawImage(video, 0, 0);
    return ctx.getImageData(8, 8, 1, 1).data[1];
  }
  const dark = await background(42);
  check((await background(51)) - dark > 100 && (await background(19.2)) - dark > 100,
    'Seeking forward and backward shows the wrong sample screen');
  check(get('seek').value === position, 'The session kept playing behind the video');
  await dismissDialog();
  await replayRecovery();
}

async function nearbyActions() {
  click('welcome-import-session');
  await waitFor(() => get('audio-file'), 'import events');
  click('add-evidence');
  const events = Array.from({length: 99}, () => ({t: 1099, kind: 'click', text: 'Too early'}));
  events.push({t: 1100, kind: 'click', text: 'Save', selector: '#save', route: '/settings'},
    {t: 1100, kind: 'click', text: 'Apply'},
    {t: 6400, kind: 'terminal_output', text: '\u001b[31mSaved [OK]\u001b[0m'},
    {t: 6401, kind: 'click', text: 'Too late'});
  choose('interaction-file', 'interactions.jsonl', events.map(e => JSON.stringify(e)).join('\n'));
  get('start-ms').value = 1000;
  choose('transcript-file', 'transcript.jsonl', '{"id":"utt-001","t0":2.6,"t1":2.9,"text":"Testing settings."}');
  click('save-session');
  await waitFor(() => get('filter-speech'), 'a paged timeline');
  checkMedia(false, false);
  click('play');
  await waitFor(() => +get('seek').value > 0.05, 'silent playback without any recordings');
  click('play');
  click('filter-speech');
  click('find-text');
  searchTimeline('Testing');
  click('entry-utt-001');
  const group = get('nearby');
  check(group?.previousElementSibling === get('entry-utt-001') && !get('entry-ev-100'),
    'The selected sentence has no local actions under a speech filter');
  check(group.innerText.includes('Save') && group.innerText.includes('00:00') &&
    group.innerText.includes('#save') && group.innerText.includes('/settings') &&
    group.innerText.includes('Saved [OK]') && !group.innerText.includes('[31m') && !group.innerText.includes('Too '),
    'Action timestamps, targets, terminal formatting or interval boundaries are wrong');
  check(!get('watch-screen') && !get('replay-utt-001'), 'Offered a video for a session without one');
  checkLayout('Nearby actions');
  click('play');
  check(get('play').getAttribute('aria-label') === 'Pause', 'Timeline stopped before Jump');
  click('jump-ev-100');
  await sleep(130);
  check(get('play').getAttribute('aria-label') === 'Play silent timeline',
    'Playback immediately moves to a different action at the same time after Jump');
  check(get('entry-ev-100') === document.activeElement && get('entry-ev-100').getAttribute('aria-current') === 'true' &&
    +get('seek').value === 0.1 && !get('entry-ev-101') && !get('search-timeline').value &&
    get('filter-all').getAttribute('aria-pressed') === 'true', 'Jump missed the event on the previous page');
  click('later');
  click('entry-utt-001');
  click('jump-ev-101');
  check(get('entry-ev-101') === document.activeElement && get('entry-ev-101').getAttribute('aria-current') === 'true',
    'A jump confused two actions with the same timestamp');
  click('entry-utt-001');
  click('entry-utt-001');
  check(!get('nearby') && get('entry-utt-001').getAttribute('aria-expanded') === 'false', 'Closing nearby actions failed');
  click('entry-utt-001');
  click('jump-ev-102');
  const output = get('entry-ev-102');
  check(output === document.activeElement && output.innerText.includes('Saved [OK]') && !output.innerText.includes('[31m') &&
    +get('seek').value === 5.4, 'Jump missed the terminal output or restored terminal formatting');
}

async function saveMicrophoneRecording(duration) {
  click('welcome-record-session');
  await waitFor(() => get('start-recording'), 'microphone');
  await recordAndSave(duration);
}

async function recordAndSave(duration) {
  click('start-recording');
  await waitFor(() => get('stop-recording'), 'capture');
  await sleep(duration);
  click('stop-recording');
  await waitFor(() => get('save-session'), 'audio ready');
  click('save-session');
}

async function speechReadiness() {
  await saveMicrophoneRecording(300);
  await waitFor(() => get('transcribe'), 'recording ready to transcribe');
  const request = window.fetch;
  const path = '/api/sessions/' + location.hash.slice(1);
  const initial = await (await authorized('/api/speech')).json();
  const missing = {...initial, ready: false, engineReady: false};
  const tiny = {...initial, ready: false, modelReady: false, tinyReady: true};
  let checks = 0, release, route;
  const issues = [];
  window.fetch = async (url, opts) => {
    if (url === '/api/speech') {
      checks++;
      return Response.json(release ? tiny : missing);
    }
    if (url.startsWith(path + '/transcribe')) {
      route = url;
      return new Response('Engine unavailable', {status: release ? 409 : 503});
    }
    const response = await request(url, opts);
    if (url === '/api/sessions') {
      const data = await response.json();
      await new Promise(resolve => { release = resolve; });
      return Response.json({...data, speech: missing});
    }
    return response;
  };
  try {
    const previous = get('seek');
    await delayed(path + '/transcribe', () => click('transcribe'), async () => {
      click('export-report');
      await waitFor(() => get('download-archive'), 'an export while speech starts');
    });
    await waitFor(() => get('setup') && !get('cancel-transcription'), 'setup after missing speech engine');
    await waitFor(() => !document.querySelector('dialog[inert]'), 'settling the export');
    if (get('seek') !== previous || !document.querySelector('dialog[open] [data-testid="download-archive"]')) {
      issues.push('A missing engine reset the review or canceled Export');
    }
    if (document.querySelector('dialog[open]')) await dismissDialog();
    if (checks !== 1 || !get('setup') || !get('speech-setup').innerText.includes('Speech setup')) {
      issues.push('Missing engine still offered Transcribe or skipped the readiness check');
    }
    const before = get('seek');
    click('refresh');
    await waitFor(() => release, 'a delayed library response');
    click('speech-setup');
    await waitFor(() => get('check-speech'), 'rechecking before refresh completes');
    click('check-speech');
    await waitFor(() => get('use-tiny'), 'a newly installed English model');
    click('use-tiny');
    await waitFor(() => !document.querySelector('dialog') && get('transcribe'), 'use the new model');
    release();
    await waitFor(() => get('seek') && get('seek') !== before, 'the old library response');
    if (!get('transcribe')) issues.push('An older library response undid setup');
    else {
      const ready = get('seek');
      click('transcribe');
      await waitFor(() => get('seek') && get('seek') !== ready, 'handling busy transcription');
      if (route !== path + '/transcribe?model=tiny.en' || checks !== 2) {
        issues.push('A busy response changed the model or checked again');
      }
    }
  } finally {
    release?.();
    window.fetch = request;
  }
  check(!issues.length, issues.join('. '));
}

async function checkSetupDuringTranscription() {
  await waitFor(() => get('transcribe'), 'recording for a setup change');
  const request = window.fetch;
  const path = '/api/sessions/' + location.hash.slice(1);
  const missing = {...await (await authorized('/api/speech')).json(), engineReady: false, ready: false};
  window.fetch = (url, options) => {
    if (url === '/api/speech') return Promise.resolve(Response.json(missing));
    if (url === path) return Promise.reject(new TypeError('Disconnected'));
    return request(url, options);
  };
  try {
    await delayed(path + '/transcribe', () => click('transcribe'), async () => {
      const cancel = get('cancel-transcription');
      click('speech-setup');
      await waitFor(() => get('check-speech'), 'checking setup during transcription');
      click('check-speech');
      await waitFor(() => get('copy-engine'), 'engine no longer on the path');
      await dismissDialog();
      await waitFor(() => get('speech-setup').innerText.includes('Speech setup'), 'refreshing the missing engine');
      check(cancel && cancel === get('cancel-transcription') && cancel.offsetWidth && !get('setup'),
        'Rechecking setup hid the active transcription and its Cancel action');
      cancel.focus();
      click('cancel-transcription');
    }, true);
    await waitFor(() => document.querySelector('#notice').textContent.includes('unavailable'), 'offline after cancel');
    check(!get('transcribe') && document.activeElement === get('setup') && get('setup')?.offsetWidth,
      'Cancel offered a missing engine or lost focus instead of returning to setup');
  } finally { window.fetch = request; }
  click('refresh');
  await waitFor(() => get('transcribe'), 'speech engine available again');
}

function checkCopyButton(id) {
  const copy = get('copy-' + id);
  const button = copy.getBoundingClientRect();
  const code = copy.closest('.command-box').querySelector('code');
  const text = code.getBoundingClientRect(), style = getComputedStyle(code);
  const line = text.top + parseFloat(style.paddingTop) + parseFloat(style.lineHeight) / 2;
  check(!copy.textContent.trim() && copy.querySelector('svg') && copy.getAttribute('aria-label') === 'Copy command' &&
    button.left >= text.right && Math.abs(button.top + button.height / 2 - line) <= 1,
    'Copy needs an accessible icon beside the first command line');
}

async function checkModelDisclosure() {
  const toggle = get('setup-alternatives');
  const panel = document.getElementById(toggle.getAttribute('aria-controls'));
  check(panel && panel.inert && !panel.offsetHeight, 'Terminal options should start collapsed');
  const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const dialog = toggle.closest('dialog');
  for (const open of [true, false]) {
    const before = dialog.offsetHeight;
    click('setup-alternatives');
    check(toggle.getAttribute('aria-expanded') === String(open) && panel.inert === !open, 'Incorrect terminal option state');
    const motion = panel.getAnimations().find(a => a.transitionProperty === 'grid-template-rows');
    check(reduced ? !motion : motion?.effect.getTiming().duration >= 300, 'Terminal options should expand and collapse smoothly');
    const resizing = dialog.getAnimations().some(a => a.effect.getKeyframes().some(k => k.height));
    await settled(panel);
    if (!reduced && Math.abs(dialog.offsetHeight - before) > 1) {
      check(resizing, 'Speech dialog must animate the visible height even when content is taller than the window');
    }
    check(!!panel.offsetHeight === open, 'Terminal options did not finish resizing');
    if (open && get('copy-launch')) checkCopyButton('launch');
  }
}

function checkStepAlignment() {
  const center = node => {
    const rect = node.getBoundingClientRect();
    return rect.left + rect.width / 2;
  };
  const heading = document.querySelector('.guide-title h3').getBoundingClientRect().left;
  const axis = center(document.querySelector('.guide-title .mini-art'));
  const steps = document.querySelectorAll('.setup-steps .step-number');
  check(steps.length === 2 && [...steps].every(step =>
    Math.abs(center(step) - axis) < 1 && Math.abs(step.nextElementSibling.getBoundingClientRect().left - heading) < 1),
    'Speech setup steps are misaligned with the heading');
}

async function guidedSetup() {
  check(get('welcome-setup') && get('explore-sample'), 'No speech guide on the welcome screen');
  click('welcome-setup');
  await waitFor(() => get('copy-engine'), 'engine installation step');
  checkStepAlignment();
  checkCopyButton('engine');
  await checkModelDisclosure();
  checkLayout('Engine guide');
  let copied;
  Object.defineProperty(navigator, 'clipboard', {value: {writeText: async value => { copied = value; }}, configurable: true});
  click('copy-engine');
  await waitFor(() => copied === 'brew install whisper.cpp', 'copying the engine command');
  check(get('copy-engine').closest('.command-box').querySelector('[role=status]').textContent === 'Copied', 'Missing copy confirmation');
  check(!get('copy-model'), 'More than one setup step competes for attention');
  await dismissDialog();
  check(!(await (await authorized('/api/sessions')).json()).sessions.length, 'Opening setup created a recording');

  await saveMicrophoneRecording(270);
  await waitFor(() => get('setup'), 'guide from the recording');
  const id = location.hash;
  const seek = get('seek');
  get('setup').focus();
  click('setup');
  await waitFor(() => get('copy-engine'), 'the missing engine on the recording');
  await fetch('/fixture/engine', {method: 'POST'});
  click('check-speech');
  await waitFor(() => get('copy-model'), 'the missing model');
  check(!get('copy-engine'), 'Already installed engine is offered again');
  const alternatives = get('setup-alternatives').parentElement.textContent;
  check(alternatives.includes('testimony open -model') && alternatives.includes('go run ./cmd/testimony open -model'),
    'Setup uses a different launch command from the CLI');
  checkCopyButton('model');
  const command = document.querySelector('dialog .command').textContent;
  check(command.includes('ggml-tiny.en.bin') && command.includes('curl -fL') && command.includes('shasum') &&
    !command.includes('other.bin') && !command.includes(id.slice(1)), 'The model command contains an unsafe or incomplete path');
  copied = '';
  click('copy-model');
  await waitFor(() => copied === command, 'matching command and clipboard');
  navigator.clipboard.writeText = async () => { throw Error('Permission denied'); };
  click('copy-model');
  await waitFor(() => getSelection().toString() === command, 'manual copying after denied clipboard access');
  checkStepAlignment();
  checkLayout('Model guide');
  const request = window.fetch;
  window.fetch = (url, opts) => url === '/api/speech' ? Promise.reject(new TypeError('offline')) : request(url, opts);
  try {
    click('check-speech');
    await waitFor(() => document.querySelector('dialog [role=alert]')?.textContent.includes('unavailable'), 'setup retry');
  } finally {
    window.fetch = request;
  }
  await fetch('/fixture/model', {method: 'POST'});
  click('check-speech');
  await waitFor(() => get('use-tiny'), 'confirmation of the starter model');
  check(!get('transcribe'), 'The guide silently changed the model');
  click('use-tiny');
  await waitFor(() => !document.querySelector('dialog[open]') && get('transcribe'), 'return to recording');
  check(document.activeElement === get('transcribe') && seek === get('seek') && location.hash === id && !get('entry-utt-001'),
    'Setup lost the recording or ran recognition automatically');
  click('transcribe');
  await waitFor(() => get('entry-utt-001'), 'using the selected local model');
  check(location.hash === id && (await (await authorized('/api/sessions')).json()).sessions.length === 1,
    'Transcription left the recording or saved another copy');

  click('show-library');
  click('speech-setup');
  await waitFor(() => document.querySelector('dialog')?.innerText.includes('Model · Tiny English'), 'starter in use');
  const changed = await fetch('/fixture/launch-model', {method: 'POST'});
  check(changed.ok, 'Could not replace the starter with the requested model');
  click('check-speech');
  await waitFor(() => !get('check-speech').disabled, 'checking a replacement model');
  check(document.querySelector('dialog').innerText.includes('Model · other.bin'),
    'The setup guide still names a starter model that is no longer installed');
  await dismissDialog();
}

async function exportChoices() {
  const trigger = get('export-report');
  check(trigger instanceof HTMLButtonElement && trigger.getAttribute('aria-label') === 'Export',
    'Export downloads a generic report without asking');
  const files = async () => (await (await fetch('/downloads')).text()).split('\n').filter(Boolean);
  const show = async () => {
    trigger.focus();
    trigger.click();
    await waitFor(() => document.querySelector('dialog[open] [data-testid="download-archive"]'), 'export choices');
    const dlg = document.querySelector('dialog[open]');
    check(dlg.innerText.includes('transcript.jsonl') && dlg.innerText.includes('report.md') &&
      dlg.innerText.includes('recordings') && dlg.innerText.includes('private'), 'Export conceals sensitive files');
    checkLayout('Export');
  };
  await show();
  await dismissDialog();
  check(!(await files()).length && trigger === document.activeElement, 'Cancel downloaded a file or lost focus');
  await show();
  const markdown = get('download-report');
  const report = await (await fetch(markdown.href)).text();
  check(report.includes('Confirmed (2)') && report.includes('Unverified (1)') &&
    report.includes('[Transcript](transcript.jsonl)'), 'Report is stale or has no source link');
  const filename = markdown.download;
  check(filename.startsWith('testimony-') && filename.endsWith('-report.md'), 'Missing session name on report');
  markdown.click();
  await waitFor(async () => (await files()).includes(filename) && !document.querySelector('dialog[open]'), 'report download');
  check((await files()).length === 1, 'Report choice also downloaded the study');
  await show();
  const request = window.fetch;
  window.fetch = (url, opts) => opts?.method === 'HEAD' && (url.includes('/archive?') || url.includes('/report?timeline=1&')) ?
    Promise.resolve(new Response(null, {status: 409})) : request(url, opts);
  try {
    for (const choice of ['download-report', 'download-archive']) {
      click(choice);
      const warning = () => document.querySelector('dialog [role=alert]')?.textContent.includes('changed');
      await waitFor(() => warning() || !document.querySelector('dialog[open]'), 'changed session warning');
      check(warning() && document.activeElement === get(choice) && (await files()).length === 1,
        'A changed session closed Export, lost focus or downloaded ' + choice);
    }
  } finally {
    window.fetch = request;
  }
  await dismissDialog();
  await show();
  click('download-archive');
  await waitFor(async () => (await files()).includes(filename.replace(/-report\.md$/, '-session.zip')) &&
    !document.querySelector('dialog[open]'), 'complete ZIP download');
  check(trigger === document.activeElement && (await files()).length === 2, 'A download lost focus or submitted twice');
}

async function denseTimeline() {
  click('welcome-import-session');
  await waitFor(() => get('add-evidence'), 'large event log');
  click('add-evidence');
  const rows = Array.from({length: 2000}, (_, i) => JSON.stringify({
    kind: 'click', t: 2000 + Math.floor(i / 1000) * 1000, text: 'Settings ' + i, route: '/profile',
  }));
  choose('interaction-file', 'interactions.jsonl', rows.join('\n'));
  const speech = Array.from({length: 1998}, (_, i) => ({
    id: 'utt-' + (i + 1000), text: 'Speech ' + i, t0: 3, t1: 3.2,
  }));
  speech.push({id: 'utt-2998', text: 'Longer', t0: 3, t1: 4},
    {id: 'utt-2999', text: 'Separate', t0: 5, t1: 5.1});
  choose('transcript-file', 'transcript.jsonl', speech.map(line => JSON.stringify(line)).join('\n'));
  get('start-ms').value = 1000;
  const context = CanvasRenderingContext2D.prototype;
  const fill = context.fillRect;
  const round = context.roundRect;
  const spans = [];
  let marks = 0;
  context.roundRect = function(x, y, w, ...args) {
    if (y === 12 && x > 6) spans.push({x, w});
    return round.call(this, x, y, w, ...args);
  };
  context.fillRect = function(...args) { marks++; return fill.call(this, ...args); };
  try {
    click('save-session');
    await waitFor(() => get('entry-ev-001') && marks, 'painting dense events');
    const timeline = document.querySelector('.scrub canvas');
    const width = timeline.width;
    click('collapse-sidebar');
    await waitFor(() => timeline.width > width && Math.abs(timeline.width - timeline.clientWidth * devicePixelRatio) < 1,
      'a sharp timeline after resizing');
    check(marks < 100, 'The canvas paints every overlapping event tick on each sidebar frame (' + marks + ')');
    check(spans.length < 100, 'The canvas repaints coincident speech spans (' + spans.length + ')');
    check(spans.some(s => s.w > timeline.clientWidth * 0.15) && spans.some(s => s.x > timeline.clientWidth * 0.9),
      'A longer or separate utterance disappeared from the timeline');
    const entry = get('entry-ev-001');
    click('find-text');
    for (const term of ['set', 'setting', 'settings 0', 'PROFILE', 'settings 1999']) searchTimeline(term);
    check(get('entry-ev-2000')?.innerText.includes('1999') && !get('later'), 'A refined timeline search missed its last result');
    searchTimeline('speech 1997');
    check(get('entry-utt-2997') && !get('later'), 'Overlapping speech disappeared from the transcript');
    searchTimeline('');
    check(get('entry-ev-001') && get('later') && !entry.isConnected, 'Clearing a search did not restore the first page');
  } finally {
    context.fillRect = fill;
    context.roundRect = round;
  }
}

async function failedRefreshAfterWrite() {
  const request = window.fetch;
  const issues = [];
  let saved, refreshes = 0;
  window.fetch = async (url, options) => {
    if (url === '/api/sessions' && !options?.method) {
      refreshes++;
      return new Response('Cannot read the session library.', {status: 500});
    }
    const response = await request(url, options);
    if (url === '/api/sessions' && options?.method === 'POST') saved = (await response.clone().json()).id;
    return response;
  };
  try {
    click('welcome-import-session');
    await waitFor(() => get('add-evidence'), 'uploading the session');
    click('add-evidence');
    choose('transcript-file', 'transcript.jsonl', '{"id":"utt-001","t0":1,"t1":2,"text":"Ready."}');
    click('save-session');
    await waitFor(() => saved && refreshes && (get('entry-utt-001') || !document.querySelector('#notice').hidden),
      'the response to a failed library refresh');
    if (!get('entry-utt-001') || location.hash.slice(1) !== saved || !/saved/i.test(document.querySelector('#notice').innerText)) {
      issues.push('A failed library refresh hid a successful save');
    }
  } finally { window.fetch = request; }
  const entries = await (await authorized('/api/sessions')).json();
  check(entries.sessions.length === 1 && refreshes === 1, 'A retry made duplicate sessions');
  const original = get('seek');
  click('refresh');
  await waitFor(() => get('entry-utt-001') && get('seek') !== original, 'the recorded session');
  const current = location.hash;
  location.hash = 'missing-session';
  await waitFor(() => !document.querySelector('#notice').hidden &&
    !/saved/i.test(document.querySelector('#notice').innerText), 'the failed navigation');
  if (!get('entry-utt-001') || location.hash !== current) issues.push('The address points to a different session than the workspace');
  check(!issues.length, issues.join('. '));
}

async function retryAfterWrite(action, suffix, result) {
  await waitFor(() => get(action), 'a session ready to ' + action);
  const request = window.fetch;
  const path = '/api/sessions/' + location.hash.slice(1);
  let writes = 0, missed = false;
  window.fetch = async (url, options) => {
    if (url === path + suffix) writes++;
    if (url === path && writes && !missed) {
      missed = true;
      return new Response('Could not reload the session.', {status: 503});
    }
    return request(url, options);
  };
  try {
    get(action).focus();
    click(action);
    await waitFor(() => missed && document.querySelector('#notice').innerText.includes('Could not reload'), action + ' followed by a failed refresh');
    check(get('reload-session') && document.activeElement === get('reload-session'),
      'No keyboard retry after successful ' + action);
    if (action === 'transcribe') {
      click('speech-setup');
      await waitFor(() => get('check-speech'), 'speech guide after a failed refresh');
      click('check-speech');
      await waitFor(() => !get('check-speech').disabled, 'speech recheck after a failed refresh');
      click('finish-setup');
      await waitFor(() => !document.querySelector('dialog'), 'closing setup after a failed refresh');
      check(get('reload-session') && !get('transcribe'), 'A setup check offered to transcribe already saved speech again');
    }
    click('reload-session');
    await waitFor(() => get(result), 'reloading without building the timeline again');
    check(writes === 1 && !get(action), 'Reload wrote the timeline twice');
  } finally { window.fetch = request; }
}

async function libraryReadChecks() {
  click('explore-sample');
  await waitFor(() => get('seek'), 'a saved session');
  const owner = location.hash.slice(1);
  const request = window.fetch;
  const issues = [];
  const pending = [];
  window.fetch = async (url, opts) => {
    const response = await request(url, opts);
    if (url !== '/api/sessions' || opts?.method === 'POST') return response;
    const data = await response.json();
    await new Promise(resolve => pending.push({signal: opts?.signal, release: resolve}));
    return Response.json(data);
  };
  try {
    const slider = get('seek');
    click('refresh');
    await waitFor(() => pending.length === 1, 'a manual library scan');
    click('open-' + owner);
    await waitFor(() => get('seek') && get('seek') !== slider, 'navigation during a library scan');
    if (!pending[0].signal?.aborted) issues.push('The obsolete manual library request continued');
    pending[0].release();

    location.hash = '';
    await waitFor(() => get('explore-sample'), 'onboarding between saves');
    const sample = get('explore-sample');
    click('explore-sample');
    await waitFor(() => pending.length === 2, 'the list after sample creation');
    click('welcome-import-session');
    await waitFor(() => get('add-evidence'), 'import while waiting for summaries');
    click('add-evidence');
    choose('transcript-file', 'transcript.jsonl', '{"id":"utt-001","t0":1,"t1":2,"text":"Ready."}');
    click('save-session');
    await waitFor(() => pending.length === 3, 'the list after import');
    click('show-library');
    click('open-' + owner);
    await waitFor(() => location.hash.slice(1) === owner, 'returning to the original review');
    pending[1].release();
    await waitFor(() => !sample.disabled, 'applying the earlier list');
    pending[2].release();
    await waitFor(() => document.querySelectorAll('.session').length === 3,
      () => [...issues, 'The newer save is missing from the library'].join('. '));
    if (location.hash.slice(1) !== owner) issues.push('A late save changed the current session');
  } finally {
    window.fetch = request;
    pending.forEach(item => item.release());
  }
  check(!issues.length, issues.join('. '));
}

async function switchSessionChecks() {
  await waitFor(() => get('merge'), 'the first saved session');
  const first = location.hash.slice(1);
  const second = document.querySelector('.session:not([aria-current])').title;
  const request = window.fetch;
  const issues = [];
  let resume, signal;
  window.fetch = async (url, opts) => {
    const response = await request(url, opts);
    if (url === '/api/sessions/' + second && !resume) {
      signal = opts?.signal;
      await new Promise(resolve => { resume = resolve; });
    }
    return response;
  };
  try {
    click('open-' + second);
    await waitFor(() => resume, 'the old session request');
    click('session-details');
    if (document.querySelector('dialog[open]')) {
      issues.push('Stale details could still open while a different session was loading');
      await dismissDialog();
    }
    const before = get('merge');
    click('open-' + first);
    await waitFor(() => get('merge') && get('merge') !== before, 'the replacement session');
    if (!signal?.aborted) issues.push('A superseded session read continued');
  } finally {
    window.fetch = request;
    resume?.();
  }
  click('open-' + second);
  await waitFor(() => location.hash.slice(1) === second, 'the next session');
  click('merge');
  await waitFor(() => get('export-report'), 'the merged session');
  click('export-report');
  await waitFor(() => get('download-archive'), 'the export preview');
  let release, clicks = 0;
  const original = HTMLAnchorElement.prototype.click;
  HTMLAnchorElement.prototype.click = function() {
    if (this.hasAttribute('download')) clicks++;
    else original.call(this);
  };
  window.fetch = async (url, init) => {
    const response = await request(url, init);
    if (init?.method === 'HEAD') await new Promise(resolve => { release = resolve; });
    return response;
  };
  try {
    click('download-archive');
    await waitFor(() => release, 'a pending archive');
    history.back();
    await waitFor(() => get('open-' + first).getAttribute('aria-current') === 'page', 'the prior session');
    const dialog = document.querySelector('dialog[open]');
    if (dialog && !dialog.inert) issues.push('Navigation left the old export open');
    release();
    await sleep(60);
    if (clicks) issues.push('The earlier session downloaded after navigation');
  } finally {
    release?.();
    window.fetch = request;
    HTMLAnchorElement.prototype.click = original;
  }
  await waitFor(() => !document.querySelector('dialog'), 'closing the previous export');
  click('open-' + second);
  await waitFor(() => location.hash.slice(1) === second, 'opening details on the next session');
  click('session-details');
  const details = document.querySelector('dialog[open]');
  check(details?.textContent.includes(second), 'Details did not identify the session');
  history.back();
  await waitFor(() => get('open-' + first).getAttribute('aria-current') === 'page', 'going back from session details');
  if (details.open && !details.inert) issues.push('The prior session details remained active');
  check(!issues.length, issues.join('. '));
}

async function uploadLimitChecks() {
  click('welcome-import-session');
  await waitFor(() => get('add-evidence'), 'the import dialog');
  click('add-evidence');
  const request = window.fetch;
  const read = File.prototype.arrayBuffer;
  const size = Object.getOwnPropertyDescriptor(Blob.prototype, 'size').get;
  const issues = [];
  let uploads = 0, decodes = 0;
  Object.defineProperty(File.prototype, 'size', {configurable: true, get() {
    return this.name.startsWith('large') ? 16 * 1024 * 1024 + 1 : size.call(this);
  }});
  File.prototype.arrayBuffer = async function() { decodes++; return read.call(this); };
  const block = (url, opts) => {
    if (opts?.method === 'POST') { uploads++; return Promise.resolve(new Response('unexpected upload', {status: 400})); }
    return request(url, opts);
  };
  try {
    window.fetch = block;
    choose('audio-file', 'voice.wav', 'unreadable');
    for (const field of ['transcript-file', 'interaction-file', 'start-ms']) {
      choose(field === 'start-ms' ? 'interaction-file' : field, field === 'start-ms' ? 'actions.jsonl' : 'large.jsonl', '{}');
      get('start-ms').value = field === 'start-ms' ? 253402300800000 : 1000;
      click('save-session');
      await waitFor(() => !get('save-session').disabled, 'the file size check');
      const warning = document.querySelector('.form-error').innerText;
      if (!warning.includes(field === 'start-ms' ? 'start time' : '16 MiB')) issues.push('No early warning for ' + field);
      click(field === 'transcript-file' ? 'remove-transcript-file' : 'remove-interaction-file');
    }
    get('start-ms').value = 1000;
    for (const field of ['transcript-file', 'interaction-file']) {
      choose(field, 'empty.jsonl', '');
      click('save-session');
      await waitFor(() => !get('save-session').disabled, 'the empty file check');
      if (!document.querySelector('.form-error').innerText.includes('empty')) issues.push('No empty warning for ' + field);
      click('remove-' + field);
    }
    for (const offset of [-1000000001, 1000000001]) {
      get('audio-offset').value = offset;
      click('save-session');
      await waitFor(() => !get('save-session').disabled, 'the offset check');
      if (!document.querySelector('.form-error').innerText.includes('offset')) issues.push('No early audio offset warning');
    }
    window.fetch = request;
    click('remove-audio-file');
    choose('transcript-file', 'speech.jsonl', '{"id":"utt-001","t0":0,"t1":1,"text":"Save."}');
    click('save-session');
    await waitFor(() => get('import-findings'), 'a transcript with findings to import');
    window.fetch = block;
    choose('import-findings', 'large.json', '[]');
    await waitFor(() => !get('import-findings').disabled, 'an answer size check');
    if (!document.querySelector('#notice').textContent.includes('16 MiB')) issues.push('No answer size warning');
    choose('import-findings', 'empty.json', '');
    await waitFor(() => !get('import-findings').disabled, 'an empty answer check');
    if (!document.querySelector('#notice').textContent.includes('empty')) issues.push('No empty answer warning');
    if (uploads || decodes) issues.push(uploads + ' uploads, ' + decodes + ' audio decodes');
  } finally {
    window.fetch = request;
    delete File.prototype.size;
    File.prototype.arrayBuffer = read;
  }
  check(!issues.length, issues.join('. '));
}

async function exercise() {
  check(!/^#(access|launch)=/.test(location.hash), 'Access was left in the browser address');
  if (location.search === '?locked') {
    await waitFor(() => get('retry-library'), 'the private link reminder');
    check(/private link/.test(document.body.textContent), 'A locked tab needs a link from the terminal');
    check(!get('explore-sample'), 'A locked tab offered to change the library');
    const toggle = get('show-library');
    if (toggle && !toggle.disabled && !toggle.inert) toggle.click();
    for (const id of ['record-session', 'import-session']) {
      const control = get(id);
      check(!control || control.disabled || control.closest('[inert],[hidden]'), 'Locked tab exposed ' + id);
    }

    // Supply a synthetic, empty library to check recovery in this tab.
    // The actual server still rejects the placeholder credential.
    const request = window.fetch;
    const placeholder = 'x'.repeat(32);
    const mistyped = 'y'.repeat(32);
    let reads = 0, refused = 0;
    window.fetch = (url, init) => {
      if (init?.headers.get('Authorization') === 'Bearer ' + mistyped) {
        refused++;
        return Promise.resolve(new Response('Open the full private link.', {status: 401}));
      }
      if (url === '/api/sessions' && init?.headers.get('Authorization') === 'Bearer ' + placeholder) {
        reads++;
        return Promise.resolve(Response.json({sessions: [], speech: {ready: false}}));
      }
      return request(url, init);
    };
    try {
      location.hash = 'access=' + placeholder;
      await waitFor(() => get('explore-sample'), 'a private link in a previously locked tab');
      check(!location.hash, 'Private link stayed visible');
      click('show-library');
      check(!get('record-session').closest('[inert],[hidden]') && !get('record-session').disabled,
        'Record unavailable after unlocking');
      location.hash = 'access=' + mistyped;
      await waitFor(() => refused && !location.hash, 'refusal of a mistyped link');
      click('refresh');
      await waitFor(() => reads > 1 || refused > 1, 'refresh after a mistyped link');
      check(reads > 1 && sessionStorage.getItem('testimony.access') === placeholder,
        'A rejected private link replaced working tab access');
    } finally { window.fetch = request; }
    return;
  }
  const compact = innerWidth < 711;
  const library = () => { if (innerWidth <= 900) click('show-library'); };
  const findings = () => { if (compact) click('mobile-findings'); };
  if (location.search === '?offset' || location.search === '?damaged') {
    await waitFor(() => get('entry-utt-001'), 'a saved session without usable audio');
    if (location.search === '?offset') {
      const heading = document.querySelector('.heading h1');
      check(document.querySelector('.workspace').innerText.includes('audio.offset.json') && get('export-report').offsetWidth,
        'A recording problem hides the warning or report');
      check(heading.offsetHeight <= 2 * parseFloat(getComputedStyle(heading).lineHeight) + 1,
        'The audio warning splits the short session name into fragments');
    } else {
      await waitFor(() => document.querySelector('#notice').textContent.includes('Unable to play audio.wav'),
        'a warning for an undecodable recording');
    }
    checkMedia(false, true);
    checkLayout('Audio warning');
    click('play');
    await waitFor(() => +get('seek').value > 0.06, 'silent timeline with an unusable recording');
    click('watch-screen');
    await waitFor(() => get('movie')?.currentTime > 0.18 && !get('movie').paused, 'watching without audio');
    check(!get('narration') && !document.querySelector('dialog audio'),
      'Replay offers narration even though the recording is unavailable');
    await dismissDialog();
    return;
  }
  if (location.search === '?switch') return switchSessionChecks();
  if (location.search === '?navigation') return retryAfterWrite('merge', '/merge', 'entry-ev-001');
  if (location.search === '?existing') {
    await waitFor(() => get('merge'), 'an unmerged CLI session');
    const hint = document.querySelector('.entries .none')?.textContent;
    check(!get('transcribe') && hint?.includes('Build timeline') && !hint.includes('Transcribe'),
      'The empty timeline tells a user with a transcript to transcribe it again');
    const {date} = await import('./ui.js');
    for (const full of [false, true]) {
      const expected = new Date(2000).toLocaleDateString(undefined, {day:'numeric', month:full ? 'long' : 'short', year:'numeric'});
      check(date(2000, full) === expected && date(0, full) === 'Date unknown' && date(1e20, full) === 'Date unknown',
        'Local session dates changed format or accepted an invalid date');
    }
    const owner = location.hash.slice(1);
    const other = document.querySelector('.session:not([aria-current])').title;
    const mergeRequest = window.fetch;
    window.fetch = async (url, init) => {
      if (!url.endsWith('/merge')) return mergeRequest(url, init);
      await sleep(70);
      return new Response('Session busy.', {status: 409});
    };
    try {
      get('merge').focus();
      click('merge');
      await waitFor(() => !get('merge').disabled, 'a timeline retry');
      check(document.activeElement === get('merge'), 'An interrupted merge lost the keyboard retry action');
    } finally {
      window.fetch = mergeRequest;
    }
    // While the next session is opening, the earlier merge finishes.
    await delayed('/api/sessions/' + other, () => click('open-' + other), async () => {
      click('merge');
      await waitFor(async () => (await (await authorized('/api/sessions/' + owner)).json()).merged, 'a saved timeline');
    });
    await waitFor(() => location.hash.slice(1) === other, 'the selected session after an earlier merge');
    const first = get('open-' + owner), second = get('open-' + other);
    first.focus();
    click('open-' + owner);
    await waitFor(() => get('entry-ev-001'), 'the merged event');
    check(document.activeElement === first && first.getAttribute('aria-current') === 'page' &&
      !second.hasAttribute('aria-current'), 'Opening a session discarded the selected library button and keyboard focus');
    click('find-text');
    searchTimeline('Save');
    click('entry-ev-001');
    check(+get('seek').value === 1.5, 'Unexpected event in the first session');
    click('open-' + other);
    await waitFor(() => get('merge'), 'another unmerged session');
    get('merge').focus();
    click('merge');
    await waitFor(() => get('entry-ev-001'), 'the other merged event');
    check(document.activeElement === get('session-details'), 'Building the timeline lost focus');
    check(!get('search-timeline').value && get('entry-ev-001').getAttribute('aria-expanded') === 'false',
      'A session inherited the earlier search or event selection');
    click('find-text');
    searchTimeline('Save');
    click('entry-ev-001');
    check(+get('seek').value === 2.5, 'The same query in a second session jumped to the earlier event');

    async function reloadLibrary() {
      const slider = get('seek');
      click('refresh');
      await waitFor(() => get('seek') && get('seek') !== slider, 'refreshing the selected session');
    }
    await reloadLibrary();
    check(get('open-' + owner) === first && get('open-' + other) === second,
      'Refreshing an unchanged library rebuilt every session button');
    // A refreshed summary can change labels, ordering and search results.
    let keptFocus;
    const request = window.fetch;
    window.fetch = async (url, init) => {
      const response = await request(url, init);
      if (url !== '/api/sessions') return response;
      const data = await response.json();
      first.focus();
      data.sessions.reverse();
      Object.assign(data.sessions[0], {app: 'Updated', participant: 'P2', t0_epoch_ms: 172800000});
      return new Response(JSON.stringify(data));
    };
    try {
      await reloadLibrary();
      keptFocus = document.activeElement === first;
      const updated = document.querySelector('.session');
      check(updated.title === other && updated.innerText.includes('Updated') && updated.innerText.includes('P2') &&
        updated.getAttribute('aria-current') === 'page', 'Refresh missed a changed summary or selection');
      check(updated.getAttribute('aria-label').includes('P2') && updated.getAttribute('aria-label').includes('1970'),
        'Library buttons do not announce the participant and date');
      const query = get('search-sessions');
      query.value = 'p2';
      query.dispatchEvent(new Event('input'));
      check(document.querySelectorAll('.session').length === 1 && updated.isConnected, 'Library search used stale labels');
    } finally {
      window.fetch = request;
    }

    // Return to onboarding before creating a sample. The library itself
    // has no sample shortcut, including during a pending request.
    location.hash = '';
    await waitFor(() => get('explore-sample'), 'the welcome screen with saved sessions');
    check(document.querySelector('.welcome h1')?.innerText === 'Start a session',
      'Returning to the welcome screen calls a later session the first one');
    const invitation = get('explore-sample');
    await delayed('/api/sessions', () => click('explore-sample'), async () => {
      click('show-library');
      click('open-' + other);
      await waitFor(() => get('seek'), 'selection during sample creation');
    });
    await waitFor(() => !invitation.disabled, 'superseded library refresh');
    check(keptFocus, 'Updating a different session lost keyboard focus');
    check(!get('search-sessions').value && first.isConnected, 'An empty search kept the old filter');

    // The first write can finish even later than the next session request.
    history.back();
    await waitFor(() => get('explore-sample'), 'returning to onboarding');
    const next = get('explore-sample');
    await delayed('/api/sample', () => click('explore-sample'), async () => {
      click('show-library');
      first.focus();
      click('open-' + owner);
      await waitFor(() => location.hash.slice(1) === owner, 'newer selection while writing a sample');
      click('find-text');
      searchTimeline('Save');
    });
    await waitFor(() => !next.disabled, 'late sample write');
    check(location.hash.slice(1) === owner && get('search-timeline').value === 'Save' &&
      document.activeElement === get('search-timeline'), 'A slow sample write replaced a newer review');
    check(document.querySelectorAll('.session').length === 4, 'The saved samples are absent from the library');
    return;
  }
  if (location.search === '?setup') {
    await waitFor(() => get('retry-library') || document.querySelector('#notice')?.innerText.includes('Cannot read'),
      'library error');
    check(get('retry-library') && document.querySelector('.workspace').innerText.includes('Cannot read'),
      'A library error leaves the first screen empty without a retry');
    click('retry-library');
  }
  await waitFor(() => get('explore-sample'), 'the first session');
  if (location.search === '?large' || location.search === '?dark') return appearanceChecks(location.search === '?large');
  checkLayout('Initial view');
  if (location.search === '?readiness') return speechReadiness();
  if (location.search === '?library') return libraryReadChecks();
  if (location.search === '?recognized') {
    await saveMicrophoneRecording(700);
    await checkSetupDuringTranscription();
    return retryAfterWrite('transcribe', '/transcribe', 'entry-utt-001');
  }
  if (location.search === '?limits') return uploadLimitChecks();
  if (location.search === '?writes') return failedRefreshAfterWrite();
  if (location.search === '?scale') return denseTimeline();
  if (location.search === '?guide') return guidedSetup();
  if (location.search === '?nearby') return nearbyActions();
  if (location.search === '?webm') return webmCues();
  if (location.search === '?clock') return microphoneClock();
  if (location.search === '?interrupted') return interruptedRecording();
  if (location.search === '?screen') return recordScreen();
  if (location.search === '?setup') {
    library();
    click('speech-setup');
    await waitFor(() => get('copy-model'), 'guided download');
    const dialog = document.querySelector('dialog');
    check(dialog.innerText.includes('Setup needed'), 'A model is missing');
    await settled(dialog);
    checkStepAlignment();
    await checkModelDisclosure();
    check(get('copy-model').getBoundingClientRect().bottom <= dialog.querySelector('.form-footer').getBoundingClientRect().top,
      'Copy command is behind the sticky footer on the compact screen');
    click('setup-alternatives');
    check(dialog.innerText.includes('ggml-tiny.en.bin') && dialog.innerText.includes('curl -fL') &&
      dialog.innerText.includes('go run ./cmd/testimony') && dialog.innerText.includes('-out'),
      'Guidance does not get a source build from a fresh install to local speech');
    check(dialog.scrollWidth <= dialog.clientWidth, 'Commands overflow the setup dialog');
    await dismissDialog();
    click('import-session');
    await waitFor(() => get('audio-file'), 'an import on a narrow screen');
    click('add-evidence');
    checkImportError();
    await dismissDialog();
    click('explore-sample');
    await waitFor(() => get('entry-utt-001'), 'sample without a speech model');
    return sampleReplay();
  }
  click('explore-sample');
  await waitFor(() => get('entry-ev-004'), 'the sample');
  checkLayout('Sample session');
  if (location.search === '?contrast') {
    check(matchMedia('(forced-colors: active)').matches && matchMedia('(prefers-color-scheme: dark)').matches,
      'Dark forced-color fixture is inactive');
    for (const id of ['record-session', 'open-' + location.hash.slice(1), 'play', 'speed',
      'filter-speech', 'filter-all', 'export-report', 'search-sessions', 'filter-findings']) checkContrast(id);
    check(Math.abs(get('filter-all').getBoundingClientRect().top - get('find-text').getBoundingClientRect().top) < 8,
      'Timeline search wraps onto a line by itself');
    return;
  }
  check(document.querySelectorAll('.entry').length === 20, 'Missing sample entries');
  const fieldEvent = get('entry-ev-002');
  check(fieldEvent.getAttribute('aria-label').includes('input Display name Shown on your reports Alice'),
    'The accessible event name runs the action, field and value together');
  fieldEvent.click();
  check(fieldEvent.getAttribute('aria-label').includes('#general'), 'Expanded event details are missing from the accessible name');
  fieldEvent.click();
  check(!fieldEvent.getAttribute('aria-label').includes('#general'), 'The collapsed event still announces hidden details');
  const track = document.querySelector('.scrub canvas');
  await waitFor(() => track.width && track.getContext('2d').getImageData(0, 0, track.width, track.height)
    .data.some((v, i) => i % 4 === 3 && v > 0), 'first visible timeline paint');
  check(!!get('mobile-findings').offsetHeight === compact, 'View tabs in the wrong layout');
  click('filter-event');
  check(document.querySelectorAll('.entry').length === 10, 'Filtering failed');
  click('find-text');
  searchTimeline('SAV');
  click('entry-ev-004');
  check(+get('seek').value === 24.1, 'Incorrect event clock');
  searchTimeline('save-btn');
  check(get('entry-ev-004')?.getAttribute('aria-expanded') === 'true' &&
    document.querySelectorAll('.entry').length === 2, 'Refining the same matches closed the event details');
  searchTimeline('save');
  click('filter-speech');
  check(get('entry-utt-004') && !get('entry-ev-004'), 'Switching sources did not search all speech');
  searchTimeline('name');
  check(get('entry-utt-002') && !get('entry-utt-004'), 'Replacement query lost matches');
  click('find-text');
  findings();
  const firstFinding = get('finding-F-001');
  const secondFinding = get('finding-F-002');
  const duplicateName = get('finding-F-005').getAttribute('aria-label');
  check(['00:22', 'Severity 3', 'bug'].every(part => firstFinding.getAttribute('aria-label').includes(part)) &&
    duplicateName.includes('Duplicate') && duplicateName.includes('F-001'),
    'The finding name omits its time, type, severity or duplicate target');
  firstFinding.focus();
  click('finding-F-001');
  check(firstFinding === get('finding-F-001') && secondFinding === get('finding-F-002'),
    'Opening a finding replaced the review queue');
  check(!get('target-F-001') && get('duplicate-F-001').getAttribute('aria-expanded') === 'false',
    'Opening a finding prepared the duplicate picker before it was needed');
  check(+get('seek').value === 22 && get('entry-utt-004').querySelector('mark'), 'Quote missing');
  check(get('entry-utt-004').getBoundingClientRect().height > 0, 'Evidence hidden');
  check(get('nearby')?.innerText.includes('00:24') && get('jump-ev-004')?.innerText.includes('Save'),
    'The quoted sentence does not show its Save click');
  checkLayout('Cited actions');
  click('play');
  await waitFor(() => +get('seek').value > 22, 'sample narration');
  click('play');
  findings();
  click('finding-F-002');
  findings();
  check(firstFinding.getAttribute('aria-expanded') === 'false' && !get('confirm-F-001') &&
    secondFinding.getAttribute('aria-expanded') === 'true', 'Switching findings left the wrong review tools open');
  click('finding-F-002');
  check(secondFinding === document.activeElement && secondFinding.getAttribute('aria-expanded') === 'false' &&
    !get('confirm-F-002'), 'Closing a finding lost focus or left its controls visible');
  click('finding-F-002');
  findings();
  get('confirm-F-002').focus();
  click('confirm-F-002');
  await waitFor(() => get('finding-F-002')?.innerText.includes('Confirmed'), 'review');
  check(document.activeElement === get('finding-F-002'), 'Review lost keyboard focus when saving');
  check(get('finding-F-001') === firstFinding && get('confirm-F-002').disabled,
    'Saving a verdict rebuilt unrelated findings or left its actions stale');
  await exportChoices();
  check(document.querySelector('.workspace').scrollWidth <= innerWidth, 'Horizontal overflow');
  const filter = get('filter-findings');
  filter.value = 'unverified';
  filter.dispatchEvent(new Event('change'));
  click('finding-F-004');
  findings();
  click('duplicate-F-004');
  const choices = get('target-F-004');
  check(choices === document.activeElement && choices.options.length === 5 &&
    !Array.from(choices.options).some(o => o.value === 'F-004'), 'Duplicate picker lost focus or offered the wrong findings');
  choices.value = 'F-002';
  choices.dispatchEvent(new Event('change'));
  click('duplicate-F-004');
  check(choices.offsetHeight === 0 && get('duplicate-F-004').getAttribute('aria-expanded') === 'false',
    'Closing the duplicate picker left it expanded');
  click('duplicate-F-004');
  check(choices === get('target-F-004') && choices.value === 'F-002' && choices === document.activeElement,
    'Reopening the duplicate picker lost the selection');
  for (const value of ['all', 'unverified']) {
    filter.value = value;
    filter.dispatchEvent(new Event('change'));
    check(get('target-F-004') === choices && choices.value === 'F-002' && !get('save-duplicate-F-004').disabled,
      'Filtering out other findings lost the pending duplicate choice');
  }
  get('save-duplicate-F-004').focus();
  click('save-duplicate-F-004');
  await waitFor(() => !get('finding-F-004'), 'duplicate in the filtered list');
  check(document.activeElement === filter, 'Review lost keyboard focus when the filter emptied');
  filter.value = 'all';
  filter.dispatchEvent(new Event('change'));
  check(get('finding-F-004').innerText.includes('Duplicate · F-002'), 'Missing duplicate link');
  // Hold a refresh reading the earlier verdict until the reviewer has
  // saved a change. The old reply must not undo the visible decision.
  const refresh = () => { library(); click('refresh'); };
  await delayed('/api/sessions/' + location.hash.slice(1), refresh, async () => {
    get('reject-F-004').focus();
    click('reject-F-004');
    await waitFor(() => get('finding-F-004')?.innerText.includes('Rejected'), 'revised verdict');
  });
  check(get('finding-F-004')?.innerText.includes('Rejected'), 'A delayed refresh restored a superseded verdict');

  library();
  // Both activations can arrive before the capture module finishes loading.
  click('record-session');
  click('record-session');
  await waitFor(() => get('start-recording'), 'recording dialog');
  check(document.querySelectorAll('dialog[open]').length === 1, 'Starting capture twice stacked recording dialogs');
  get('session-name').value = 'Test recording';
  click('start-recording');
  await waitFor(() => get('stop-recording'), 'synthetic microphone');
  await sleep(1200);
  click('stop-recording');
  await waitFor(() => get('save-session'), 'microphone release');
  check(document.activeElement === get('save-session'), 'Stopping a recording lost the save action');
  // Keep a local exit from the recording dialog if the server stops.
  const request = window.fetch;
  window.fetch = () => Promise.reject(new TypeError('Disconnected'));
  try {
    click('save-session');
    check(get('participant').disabled && get('session-name').disabled && get('tasks').disabled,
      'Recording details accept edits after the save request was sent');
    await waitFor(() => !get('save-session').disabled, 'save failure');
    check(!get('participant').disabled && !get('session-name').disabled && !get('tasks').disabled,
      'Cannot correct recording details after a failed save');
    const link = get('rescue-recording');
    check(link?.download.endsWith('.wav') && link.href.startsWith('blob:') && link.offsetWidth,
      'No way to keep a recording if the server goes away');
    checkLayout('Recording recovery');
    check(document.activeElement === link, 'Failed recording did not focus the download action');
    link.click();
  } finally {
    window.fetch = request;
  }
  let backup;
  await waitFor(async () => {
    const downloaded = await fetch('/download.wav');
    if (!downloaded.ok) return false;
    backup = new Uint8Array(await downloaded.arrayBuffer());
    return backup.length > 44;
  }, 'local recording download');
  const playback = nextAudio();
  const savedAt = performance.now();
  const mediaMs = {};
  const markMedia = name => { mediaMs[name] = Math.round(performance.now() - savedAt); };
  for (const event of ['loadedmetadata', 'play', 'waiting', 'playing', 'timeupdate', 'ended', 'error']) {
    playback.addEventListener(event, () => markMedia(event), {once: true});
  }
  click('save-session');
  await waitFor(() => get('transcribe') && !get('play').disabled, 'saved recording');
  const saved = await (await authorized('/api/sessions')).json();
  const id = saved.sessions.find(session => session.app === 'Test recording').id;
  const wav = await (await authorized('/api/sessions/' + id + '/audio')).blob();
  check(wav.size > 16000, 'Recording too short');
  const original = new Uint8Array(await wav.arrayBuffer());
  check(backup.length === original.length && backup.every((b, i) => b === original[i]),
    'The local recovery copy differs from the saved recording');
  requestAnimationFrame(() => markMedia('frame'));
  markMedia('click');
  click('play');
  await waitFor(() => +get('seek').value > 0.1, () => {
    const {paused, ended, currentTime, duration, readyState, error} = playback;
    markMedia('timeout');
    return 'audio playback ' + JSON.stringify({mediaMs, paused, ended, currentTime, duration, readyState,
      error: error?.code, playhead: get('seek')?.value, control: get('play')?.getAttribute('aria-label')});
  });
  library();
  click('record-session');
  await waitFor(() => get('start-recording'), 'a second recording');
  check(get('play').getAttribute('aria-label') === 'Play recording', 'Earlier participant is still playing');
  await dismissDialog();

  library();
  const sampleID = saved.sessions.find(session => session.id.startsWith('sample-')).id;
  const search = get('search-sessions');
  function searchLibrary(term, expected) {
    search.value = term;
    search.dispatchEvent(new Event('input'));
    check(document.querySelectorAll('.session').length === expected.length &&
      expected.every(id => get('open-' + id)), 'Unexpected session results for ' + JSON.stringify(term));
  }
  const savedButton = get('open-' + id);
  const list = savedButton.parentElement;
  const order = Array.from(list.children);
  const changes = new MutationObserver(() => {});
  changes.observe(list, {childList: true});
  searchLibrary('  RECORDING ', [id]);
  searchLibrary('p1', [id, sampleID]);
  const detached = changes.takeRecords().some(change => Array.from(change.removedNodes).includes(savedButton));
  changes.disconnect();
  check(!detached && order.every((item, i) => list.children[i] === item),
    'Filtering detached a matching session or changed its order');
  searchLibrary('no such session', []);
  searchLibrary('', [id, sampleID]);
  check(get('open-' + id) === savedButton && savedButton.getAttribute('aria-current') === 'page',
    'Filtering and clearing rebuilt the selected session button');
  searchLibrary(sampleID, [sampleID]);
  get('open-' + sampleID).focus();
  click('open-' + sampleID);
  await waitFor(() => get('entry-ev-004'), 'opening a session from filtered results');
  if (compact) check(document.activeElement === get('show-library'), 'Selecting a session in the drawer lost focus');

  library();
  click('import-session');
  await waitFor(() => get('audio-file'), 'import dialog');
  click('add-evidence');
  checkImportError();
  choose('audio-file', 'voice.wav', wav);
  const recorded = get('audio-file').files[0];
  let copied = false;
  const read = recorded.arrayBuffer.bind(recorded);
  recorded.arrayBuffer = () => { copied = true; return read(); };
  choose('interaction-file', 'interactions.jsonl', '{"kind":"click","t":1300,"text":"Theme"}');
  get('start-ms').value = 1000;
  get('audio-offset').value = '0.1';
  get('session-name').value = 'Imported study';
  const delayedAudio = holdRecording();
  click('save-session');
  check(['participant', 'tasks', 'session-name', 'audio-file', 'transcript-file', 'interaction-file', 'start-ms', 'audio-offset']
    .every(id => get(id).disabled), 'Import accepts changes after decoding starts');
  await waitFor(() => get('entry-ev-001') && get('transcribe'), 'imported events');
  // The last event only looks like the end until the recording loads.
  click('entry-ev-001');
  click('play');
  check(+get('seek').value === 0.3, 'Play rewound the last event before learning the recording duration');
  await delayedAudio.load();
  check(delayedAudio.mediaSeeks.some(s => Math.abs(s.value - 0.2) < 1e-6),
    'The recording did not start at the selected event');
  await waitFor(() => +get('seek').value > 0.35, 'play from the last event');
  if (get('play').getAttribute('aria-label') === 'Pause') click('play');
  // A finite media duration can be visible before loadedmetadata runs.
  let initialTime;
  const early = holdRecording(() => {
    click('play');
    initialTime = +get('seek').value;
  });
  const selected = get('seek');
  refresh();
  await waitFor(() => get('seek') && get('seek') !== selected, 'reopening imported events');
  click('entry-ev-001');
  await early.load();
  check(initialTime === 0.3, 'Play rewound the last event between durationchange and loadedmetadata');
  if (get('play').getAttribute('aria-label') === 'Pause') click('play');
  check(!copied, 'The browser decoded an entire canonical recording again');
  const imported = new Uint8Array(await (await authorized('/api/sessions/' + location.hash.slice(1) + '/audio')).arrayBuffer());
  check(imported.length === original.length && imported.every((b, i) => b === original[i]),
    'Reimporting a recording changed samples');
  const sessionPath = '/api/sessions/' + location.hash.slice(1);
  // Cancel before sending, then fail only the follow-up detail request.
  window.fetch = (url, init) => url === sessionPath ? Promise.reject(new TypeError('Disconnected')) : request(url, init);
  try {
    const reportLink = get('export-report');
    let keptLink, canCancel;
    get('transcribe').focus();
    await delayed(sessionPath + '/transcribe', () => click('transcribe'), () => {
      keptLink = reportLink.isConnected && !!reportLink.offsetWidth;
      canCancel = document.activeElement === get('cancel-transcription');
      click('cancel-transcription');
    }, true);
    await waitFor(() => document.querySelector('#notice').textContent.includes('unavailable'), 'an interrupted refresh');
    check(!get('cancel-transcription') && get('transcribe') && !get('transcribe').disabled,
      'Canceled recognition still looks in progress after the connection drops');
    check(canCancel && document.activeElement === get('transcribe'), 'Cancel lost keyboard focus after the connection dropped');
    check(keptLink && get('export-report') === reportLink, 'Transcription removed the existing report link');
  } finally {
    window.fetch = request;
  }
  await delayed(sessionPath, refresh, async () => {
    get('transcribe').focus();
    click('transcribe');
    await waitFor(() => get('cancel-transcription') || get('entry-utt-001'), 'transcribing');
    await waitFor(() => document.querySelector('#notice').textContent.includes('Transcribed'), 'recognition response');
  });
  await waitFor(() => get('entry-utt-001'), 'transcription');
  check(document.activeElement === get('session-details'), 'Finishing transcription lost keyboard focus');
  click('entry-utt-001');
  check(+get('seek').value === 0.2, 'Incorrect speech offset');
  findings();
  const prompt = await (await fetch(get('analysis-request').href)).text();
  check(prompt.includes('Change theme.'), 'Missing evidence in request');
  const answer = JSON.stringify({findings: [{
    id: 'F-001', t: 0.2, type: 'idea', severity: 1, quote: 'Change theme.',
    evidence: ['utt-001'], status: 'confirmed',
  }]});
  // A completed refresh can also replace the form before its answer arrives.
  const picker = get('import-findings');
  await delayed(sessionPath + '/findings', () => choose('import-findings', 'answer.json', answer), async () => {
    refresh();
    await waitFor(() => get('import-findings') && get('import-findings') !== picker, 'a refreshed findings form');
  }, true);
  await waitFor(() => get('finding-F-001')?.innerText.includes('To review'), 'unverified finding');

  library();
  click('import-session');
  await waitFor(() => get('transcript-file'), 'transcript picker');
  click('add-evidence');
  const segments = Array.from({length: 225}, (_, i) => JSON.stringify({
    id: 'utt-' + String(i + 1).padStart(3, '0'), speaker: i % 2 ? 'P1' : 'P2',
    t0: i === 100 ? 99 : i, t1: i + 0.5, text: 'Transcript segment ' + i + '.',
  }));
  // The analysis request and ingest both use the visible ID and treat
  // a tab between words as a space. The reviewed quote must match too.
  // Earlier context contains the same phrase under an imported ID.
  // Only the utt-* entry anchors the accepted quote.
  segments[14] = JSON.stringify({id: 'part-015', speaker: 'P2', t0: 14, t1: 14.5, text: 'Transcript segment 204.'});
  segments[204] = JSON.stringify({id: 'utt-\u200b205', speaker: 'P2', t0: 204, t1: 204.5, text: 'Transcript\tsegment 204.'});
  function halfSecond(channels) {
    const data = new Uint8Array(44 + 8000 * channels * 2);
    data.set(original.slice(0, 44));
    const header = new DataView(data.buffer);
    header.setUint32(4, data.length - 8, true);
    header.setUint16(22, channels, true);
    header.setUint32(28, 32000 * channels, true);
    header.setUint16(32, 2 * channels, true);
    header.setUint32(40, data.length - 44, true);
    return data;
  }
  const untilEnd = holdRecording();
  choose('audio-file', 'voice.wav', halfSecond(1));
  get('audio-offset').value = '0.2';
  choose('transcript-file', 'transcript.jsonl', segments.join('\n'));
  click('save-session');
  await waitFor(() => get('later'), 'a longer transcript');
  check(document.querySelectorAll('.entry').length === 100, 'Unbounded transcript rendering');

  // A transcript is ready before the recording. Let a quarter second
  // elapse on the display clock without supplying any audio metadata.
  const schedule = window.requestAnimationFrame;
  let pendingFrame;
  const holdFrame = callback => { pendingFrame = callback; return 0; };
  try {
    window.requestAnimationFrame = holdFrame;
    click('play');
    pendingFrame?.(performance.now() + 250);
    check(get('play').getAttribute('aria-label') === 'Pause' && +get('seek').value === 0,
      'Playback skipped the beginning before audio metadata arrived');
    click('play');
  } finally {
    window.requestAnimationFrame = schedule;
  }
  // Changing the position after Play is a seek, even if the recording
  // finishes loading when the new position is the end of the session.
  click('play');
  const slider = get('seek');
  slider.value = slider.max;
  slider.dispatchEvent(new Event('input'));
  await untilEnd.load();
  check(slider.value === slider.max, 'Seeking to the end during loading restarted playback at zero');
  await waitFor(() => get('play').getAttribute('aria-label') === 'Play recording', 'stop at the selected end');
  // Exactly 0.7 seconds is in the silent tail of this session.
  slider.value = '0.7';
  slider.dispatchEvent(new Event('input'));
  click('play');
  check(untilEnd.mediaSeeks.length === 0,
    'At the recording boundary the silent tail was treated as playable audio');
  await waitFor(() => +slider.value > 0.8, 'the silent tail of the session');
  click('play');
  const held = holdRecording();
  refresh();
  await waitFor(() => get('seek') && get('seek') !== slider, 'reopening the long transcript');
  get('later').focus();
  click('later');
  check(!!get('entry-utt-145'), 'Paging failed');
  check(document.activeElement === get('entry-utt-101'), 'Opening the next timeline page lost keyboard focus');
  findings();
  choose('import-findings', 'answer.json', JSON.stringify({findings: [{
    id: 'F-001', t: 14, type: 'idea', severity: 1, quote: 'Transcript segment 204.',
    evidence: ['part-015', 'utt-205\u200b'],
  }, {
    id: 'F-002', t: 99, type: 'idea', severity: 1, quote: 'Transcript segment 99.',
    evidence: ['utt-100'],
  }]}));
  await waitFor(() => get('finding-F-001'), 'a finding citing multiple pages');
  // Jump straight to the cited page without building a page of unrelated rows.
  const pages = new MutationObserver(() => {});
  pages.observe(document.querySelector('.entries'), {childList: true});
  click('finding-F-001');
  const added = pages.takeRecords().flatMap(change => [...change.addedNodes]).filter(n => n.classList?.contains('entry'));
  pages.disconnect();
  check(added.length === 25, 'A finding jump rendered ' + added.length + ' rows for a 25-row page');
  const anchor = get('entry-utt-205');
  check(anchor?.querySelector('mark')?.textContent === 'Transcript segment 204.' &&
    +get('seek').value === 204, 'The cited quote is on another page');
  check(anchor.innerText.includes('P2') && get('entry-utt-206').innerText.includes('P1'),
    'Speaker identity missing from the conversation');
  const active = anchor.getBoundingClientRect();
  check(active.top >= document.querySelector('.entries').getBoundingClientRect().top &&
    active.bottom <= innerHeight, 'The cited quote is out of view');

  findings();
  click('finding-F-002');
  check(get('entry-utt-100')?.querySelector('mark') && get('entry-utt-100').classList.contains('current'),
    'Lost the chosen quote to another row at the same time on the next page');
  click('entry-utt-100');
  check(get('entry-utt-100')?.classList.contains('current') && +get('seek').value === 99,
    'Clicked the first of two simultaneous rows and selected the second');
  click('filter-speech');
  check(get('entry-utt-100')?.classList.contains('current'), 'Filtering lost the selected simultaneous row');
  click('find-text');
  searchTimeline('segment 100.');
  check(!get('entry-utt-100') && get('entry-utt-101'), 'Search failed to narrow the transcript');
  click('find-text');
  click('later');
  get('earlier').focus();
  click('earlier');
  check(document.activeElement === get('entry-utt-001'), 'Opening the previous timeline page lost keyboard focus');
  check(get('entry-utt-100')?.classList.contains('current'), 'Search or paging lost the selected row');
  click('play');
  await held.load();
  check(get('entry-utt-100')?.classList.contains('current'), 'Late audio metadata lost the selected row');
  check(!held.mediaSeeks.some(s => s.value >= s.duration),
    'A silent part of the timeline requested media at EOF ' + JSON.stringify(held.mediaSeeks));
  await waitFor(() => get('earlier') && +get('seek').value >= 99.1, 'playback resumes on the next page');
  click('earlier');
  await waitFor(() => +get('seek').value > 99.35, 'listening while browsing');
  check(get('entry-utt-100'), 'Playback scrolls back on every frame');
  click('play');

  // Addition can round the end past the selected instant for either
  // sign of offset. Each clip is exactly half a second long.
  const extraSeeks = [];
  for (const [offset, boundary] of [[0.07, 0.57], [-0.35, 0.15]]) {
    library();
    click('import-session');
    await waitFor(() => get('audio-file'), 'offset recording picker');
    click('add-evidence');
    choose('audio-file', 'voice.wav', halfSecond(1));
    choose('transcript-file', 'transcript.jsonl', JSON.stringify({id: 'utt-001', t0: 0, t1: 2, text: 'Continue.'}));
    get('audio-offset').value = String(offset);
    const clip = holdRecording();
    const before = get('seek');
    click('save-session');
    await waitFor(() => get('seek') && get('seek') !== before, 'offset recording');
    await clip.load();
    const seek = get('seek');
    seek.value = String(boundary);
    seek.dispatchEvent(new Event('input'));
    click('play');
    if (clip.mediaSeeks.length) extraSeeks.push([offset, clip.mediaSeeks[0].value]);
    click('play');
  }
  check(!extraSeeks.length, 'Playback sought to the end of a silent clip ' + JSON.stringify(extraSeeks));

  // A WAV with a different channel count still needs browser decoding.
  library();
  click('import-session');
  await waitFor(() => get('audio-file'), 'stereo picker');
  const stereo = halfSecond(2);
  const sample = new DataView(stereo.buffer);
  for (let i = 44; i < stereo.length; i += 4) {
    sample.setInt16(i, 8192, true);
    sample.setInt16(i + 2, 16384, true);
  }
  choose('audio-file', 'stereo.wav', stereo);
  get('audio-offset').value = '0.1';
  click('save-session');
  await waitFor(() => get('transcribe'), 'decoded stereo');
  const mono = await (await authorized('/api/sessions/' + location.hash.slice(1) + '/audio')).arrayBuffer();
  check(mono.byteLength === 16044 && new DataView(mono).getInt16(44, true) === 12288,
    'Stereo audio needs conversion to mono');

  // Delay the first frame beyond the end of the recording, then hold
  // further frames. All half a second of audio must still play.
  await waitFor(() => !get('play').disabled, 'converted audio metadata');
  try {
    pendingFrame = null;
    window.requestAnimationFrame = holdFrame;
    click('play');
    pendingFrame(performance.now() + 750);
    check(+get('seek').value === 0.1 && get('play').getAttribute('aria-label') === 'Pause',
      'A late frame skipped the start of a recording after a silent lead-in');
    await waitFor(() => +get('seek').value > 0.2, 'audio without animation frames');
    await waitFor(() => get('play').getAttribute('aria-label') === 'Play recording', 'end of playback');
    check(+get('seek').value === 0.6, 'Finished playback lost its final position');
    click('play');
    check(+get('seek').value === 0 && get('play').getAttribute('aria-label') === 'Pause',
      'Play at the end did not restart the recording');
    click('play');
  } finally {
    window.requestAnimationFrame = schedule;
  }
}

try {
  await exercise();
  check((await fetch('/api/sessions')).status === 401, 'Library access leaked to an unauthenticated request');
  await fetch('/result', {method: 'POST', body: 'PASS'});
} catch (err) {
  await fetch('/result', {method: 'POST', body: err.message + '\n' + (err.stack || '').replaceAll(location.origin, '')});
}
