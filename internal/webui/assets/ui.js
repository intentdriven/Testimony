// Only program-owned icon paths become markup. Session text is always a text node.
const paths = {
  logo: 'M4 10v4m4-9v14m4-16v18m4-14v10m4-7v4',
  appearance: 'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0ZM12 3a9 9 0 0 0 0 18Z',
  panel: 'M5 4h14q2 0 2 2v12q0 2-2 2H5q-2 0-2-2V6q0-2 2-2zM9 4v16',
  mic: 'M9 6a3 3 0 0 1 6 0v6a3 3 0 0 1-6 0zM5.5 11.5v.5a6.5 6.5 0 0 0 13 0v-.5M12 19v3',
  upload: 'M4 15v4q0 2 2 2h12q2 0 2-2v-4M12 15V3m-5 5 5-5 5 5',
  download: 'M4 15v3q0 2 2 2h12q2 0 2-2v-3M12 14V3m-5 6 5 5 5-5',
  refresh: 'M20.5 9A8.5 8.5 0 1 0 20 16M21 4v6h-6',
  search: 'M17 10a7 7 0 1 1-14 0 7 7 0 1 1 14 0ZM15 15l6 6',
  library: 'M4 4h4v16H4zM12 4v16M16 5l4 14',
  lock: 'M7 10V8a5 5 0 0 1 10 0v2M6 10h12q2 0 2 2v7q0 2-2 2H6q-2 0-2-2v-7q0-2 2-2ZM12 14v3',
  info: 'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0ZM12 11v5m0-9v.3',
  arrow: 'M4 12h16M14 6l6 6-6 6',
  down: 'M6 9l6 6 6-6',
  check: 'M4.5 12 10 17.5 20 6.5',
  close: 'M6 6l12 12M18 6 6 18',
  copy: 'M4 14V5q0-2 2-2h8M10 8h9q2 0 2 2v9q0 2-2 2h-9q-2 0-2-2v-9q0-2 2-2z',
  user: 'M16 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0ZM4 21v-1a8 5 0 1 1 16 0v1',
  calendar: 'M5 5h14q2 0 2 2v12q0 2-2 2H5q-2 0-2-2V7q0-2 2-2ZM3 10h18M8 3v4m8-4v4',
  play: 'M7.5 4.8 19 12 7.5 19.2Z',
  pause: 'M7 5h2v14H7ZM15 5h2v14h-2Z',
  stop: 'M6 6h12v12H6Z',
  sound: 'M3 9h4l5-4v14l-5-4H3ZM16 8.5a5 5 0 0 1 0 7M19 5.5a9.5 9.5 0 0 1 0 13',
  soundOff: 'M3 3l18 18M9.5 7 12 5v4.5M7 9H3v6h4l5 4v-5M16 8.5a5 5 0 0 1 1.4 4M19 5.5a9.5 9.5 0 0 1 1.6 11',
  video: 'M4 6h10q2 0 2 2v8q0 2-2 2H4q-2 0-2-2V8q0-2 2-2ZM16 10l6-3.5v11L16 14',
  videoOff: 'M3 3l18 18M9 6h5q2 0 2 2v5M16 10l6-3.5v11l-3-1.8M5.5 6H4q-2 0-2 2v8q0 2 2 2h10q1.6 0 2-1.7',
  screen: 'M4 4h16q2 0 2 2v10q0 2-2 2H4q-2 0-2-2V6q0-2 2-2ZM9 21h6M10 8l5 3-5 3z',
  cursor: 'M4 3l6 17 3-7 7-3ZM14 14l6 6',
  speak: 'M5 5h14q2 0 2 2v8q0 2-2 2h-9l-5 4v-4q-2 0-2-2V7q0-2 2-2ZM8 10h8m-8 3h5',
  finding: 'M6 20V4h13l-2 4 2 4H6',
  clock: 'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0ZM12 7v5l3 2',
  keyboard: 'M4 5h16q2 0 2 2v10q0 2-2 2H4q-2 0-2-2V7q0-2 2-2ZM6 9h.2M10 9h.2M14 9h.2M18 9h.2M6 12h.2M10 12h.2M14 12h.2M18 12h.2M9 15h6',
};

// Five bars, then three sliders. The stylesheet colours each one, because the
// light and dark marks differ.
const mark = ['M2.4 9.4v4.4', 'M7.2 3v13.6', 'M12 3.8v17.6', 'M16.8 2.2v14.4', 'M21.6 9.4v4.4',
  'M6 13h2.4', 'M10.8 6.4h2.4', 'M15.6 9.7H18'];

export function icon(name, size = 18) {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('width', size);
  svg.setAttribute('height', size);
  svg.setAttribute('aria-hidden', 'true');
  if (name === 'brand') {
    svg.append(...mark.map(d => {
      const part = document.createElementNS(ns, 'path');
      part.setAttribute('d', d);
      return part;
    }));
    return svg;
  }
  const path = document.createElementNS(ns, 'path');
  path.setAttribute('d', paths[name]);
  path.setAttribute('stroke-width', name === 'logo' ? 2.6 : 1.8);
  path.setAttribute('fill', ['play', 'pause', 'stop', 'appearance'].includes(name) ? 'currentColor' : 'none');
  svg.append(path);
  return svg;
}

export function el(tag, cls, ...parts) {
  const node = document.createElement(tag);
  if (cls) node.className = cls;
  for (const part of parts) {
    if (part instanceof Node) node.append(part);
    else if (typeof part === 'string' || typeof part === 'number') node.append(String(part));
  }
  return node;
}

export function control(tag, id, label, cls) {
  const node = el(tag, cls);
  node.dataset.testid = id;
  node.setAttribute('aria-label', label);
  return node;
}

export function button(id, label, cls, action, ...parts) {
  const node = control('button', id, label, cls);
  node.type = 'button';
  node.addEventListener('click', action);
  if (parts.length) node.append(...parts);
  else node.textContent = label;
  if (cls.includes('icon-btn')) node.title = label;
  return node;
}

// Match an ordered set of elements without detaching rows that stay in place.
export function syncRows(list, rows) {
  for (let item = list.lastElementChild; item;) {
    const previous = item.previousElementSibling;
    if (!rows.has(item)) item.remove();
    item = previous;
  }
  let next = list.firstElementChild;
  for (const item of rows) {
    if (item === next) next = item.nextElementSibling;
    else list.insertBefore(item, next);
  }
}

export function select(id, label, options, change) {
  const node = control('select', id, label);
  for (const [value, text] of options) node.add(new Option(text, value));
  node.onchange = () => change(node.value);
  return node;
}

// Keep the native menu and size it to the selected label, even in
// browsers that reserve space for the longest option by default.
export function sizedSelect(node) {
  const wrap = el('span', 'picker', node, icon('down', 16));
  const size = () => { wrap.dataset.label = node.selectedOptions[0]?.text || ''; };
  node.addEventListener('input', size);
  node.addEventListener('change', size);
  size();
  return wrap;
}

// Keep the native file dialog and keyboard handling. Its label can wrap
// the complete file name even when the browser's own control truncates it.
export function fileField(label, file, removable = true) {
  const name = el('bdi', '', 'Choose file');
  const chooser = el('label', 'field', label, el('span', 'file-picker row', icon('upload', 16), name, file));
  const remove = removable && button('remove-' + file.dataset.testid, 'Remove ' + label.toLowerCase(), 'icon-btn', () => {
    file.value = '';
    file.dispatchEvent(new Event('input', {bubbles: true}));
    file.dispatchEvent(new Event('change', {bubbles: true}));
    file.focus();
  }, icon('close', 16));
  file.oninput = () => {
    name.textContent = file.files[0]?.name || 'Choose file';
    if (remove) remove.hidden = !file.files.length;
  };
  file.oninput();
  return remove ? el('div', 'attachment row', chooser, remove) : chooser;
}

export function modal(title, dismiss) {
  const dialog = el('dialog', 'dialog');
  const close = button('close-dialog', 'Close', 'icon-btn', dismissDialog, icon('close'));
  function dismissDialog() {
    if (!dialog.inert && (!dismiss || dismiss())) closeModal(dialog);
  }
  dialog.setAttribute('aria-label', title);
  dialog.append(el('header', 'row between', el('h2', '', title), close));
  dialog.oncancel = event => {
    event.preventDefault();
    dismissDialog();
  };
  dialog.onclose = () => dialog.remove();
  document.body.append(dialog);
  return dialog;
}

// Keep the native modal and its backdrop in the top layer until the
// exit has finished. A hidden tab must not hold up a completed save.
export async function closeModal(dialog) {
  dialog.inert = true;
  dialog.classList.add('leaving');
  const motion = dialog.getAnimations();
  if (motion.length) {
    let timer;
    await Promise.race([Promise.allSettled(motion.map(a => a.finished)),
      new Promise(resolve => { timer = setTimeout(resolve, 450); })]);
    clearTimeout(timer);
  }
  dialog.close();
}

let access = '';
const tabKey = 'testimony.access';

// Fragments never reach the HTTP server. Remove the launch credential
// before routing to a session, even if storage or the exchange fails.
export async function unlockTab() {
  if (!access) {
    try { access = sessionStorage.getItem(tabKey) || ''; } catch { /* Memory only. */ }
  }
  const link = /^#(access|launch)=(.*)$/.exec(location.hash);
  if (!link) return false;
  history.replaceState(null, '', location.pathname + location.search);
  let key = link[2];
  if (!/^[A-Za-z0-9_-]{32,43}$/.test(key)) throw Error('Invalid private link');
  if (link[1] === 'launch') {
    const response = await localFetch('unlock', {method: 'POST'}, key);
    if (!response.ok) throw Error('Expired launch link');
    key = (await response.json()).access;
  } else if (access && key !== access) {
    // A pasted link must not invalidate an ongoing recording. Only a
    // replacement needs a separate check, without listing any sessions.
    const response = await localFetch('speech', {method: 'HEAD'}, key);
    if (!response.ok) throw Error('Invalid private link');
  }
  if (!key) throw Error('Missing tab access');
  access = key;
  try { sessionStorage.setItem(tabKey, key); } catch { /* Memory only. */ }
  return true;
}

function localFetch(path, init, key) {
  const headers = new Headers(init?.headers);
  if (key) headers.set('Authorization', 'Bearer ' + key);
  // Firefox sends a null Origin for same-origin POSTs with no-referrer.
  // Send only the origin on private API calls. No redirects or off-site URLs.
  return fetch('/api/' + path, {...init, headers, mode: 'same-origin', redirect: 'error', referrerPolicy: 'origin'});
}

export function apiFetch(path, init) {
  return localFetch(path, init, access);
}

// Reject unusable evidence before decoding accompanying audio or uploading it.
export function checkEvidenceSize(file, label) {
  if (file?.size === 0) throw Error(label + ' is empty. Choose another file.');
  if (file?.size > 16 * 1024 * 1024) throw Error(label + ' exceeds 16 MiB. Choose a smaller file.');
}

export async function api(path, init) {
  let response;
  try {
    response = await apiFetch(path, init);
    init?.signal?.throwIfAborted();
  } catch (err) {
    if (err.name === 'AbortError') throw err;
    throw Error('Testimony is unavailable. Check that the command is still running and open its private link.');
  }
  if (!response.ok) {
    const error = Error((await response.text()).trim() || 'Could not complete this action.');
    error.status = response.status;
    throw error;
  }
  return response.json();
}

export function clock(time) {
  const seconds = Math.round(Math.abs(time));
  const pad = n => String(n).padStart(2, '0');
  return (time < 0 && seconds ? '−' : '') + pad(Math.floor(seconds / 60)) + ':' + pad(seconds % 60);
}

const dateFormats = {};
export function date(ms, full = false) {
  const value = new Date(ms);
  if (!ms || isNaN(value)) return 'Date unknown';
  const month = full ? 'long' : 'short';
  dateFormats[month] ??= new Intl.DateTimeFormat(undefined, {day: 'numeric', month, year: 'numeric'});
  return dateFormats[month].format(value);
}

let timer;
export function notice(message, error = false) {
  clearTimeout(timer);
  const toast = document.querySelector('#notice');
  toast.textContent = message;
  toast.classList.toggle('error', error);
  toast.hidden = false;
  timer = setTimeout(() => { toast.hidden = true; }, error ? 10000 : 3000);
}
