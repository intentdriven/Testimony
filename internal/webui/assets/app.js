import {api, button, closeModal, control, date, el, icon, modal, notice, select, unlockTab} from './ui.js';
import {canBuildTimeline, timeline} from './timeline.js';
import {findings} from './findings.js';

const app = document.getElementById('app');
const sidebar = el('aside', 'sidebar');
const content = el('section', 'workspace');
const library = el('nav', 'library');
const messages = el('div', 'toast');
messages.id = 'notice';
messages.setAttribute('role', 'status');
messages.hidden = true;
const narrow = matchMedia('(max-width: 56.25em)');
let sessions = new Map();
let libraryRequest = 0, appliedLibraryRequest = 0;
let speech, updateSpeechAction, selected = '', player, transcribing, opening, exporting;
const search = control('input', 'search-sessions', 'Search sessions');
search.type = 'search';
search.placeholder = 'Search sessions';
search.oninput = renderLibrary;
const refresh = button('refresh', 'Refresh library', 'icon-btn', () => reload(selected), icon('refresh', 16));
const warning = el('p', 'small warn');
const setup = button('speech-setup', 'Local speech setup', 'side-link', showSpeechSetup, icon('logo'), 'Speech setup');
setup.hidden = true;
const welcomeSetup = button('welcome-setup', 'Speech setup', 'text-btn', showSpeechSetup, icon('logo'), 'Speech setup');
const logo = () => el('span', 'brand-icon', icon('brand', 24));
const brand = () => el('span', 'brand row', logo(), 'Testimony');
const openLibrary = button('show-library', 'Open session library', 'open-library row', toggle, icon('panel', 20),
  el('span', '', 'Sessions'));
const dismiss = button('dismiss-library', 'Close session library', 'backdrop', closeDrawer, '');
dismiss.tabIndex = -1;
sidebar.id = 'session-library';
sidebar.setAttribute('aria-label', 'Session library');
library.setAttribute('aria-label', 'Sessions');
openLibrary.setAttribute('aria-controls', sidebar.id);
openLibrary.setAttribute('aria-expanded', 'false');

// A closing drawer stays visible for the transition but immediately
// leaves the tab order. The docked library never traps workspace focus.
function syncLibrary() {
  const drawer = narrow.matches || app.classList.contains('first-visit');
  const visible = drawer ? app.classList.contains('show-library') : !app.classList.contains('hide-library');
  app.classList.toggle('drawer-layout', drawer);
  sidebar.inert = !visible;
  content.inert = drawer && visible;
  dismiss.inert = !content.inert;
  openLibrary.inert = !drawer && visible;
  openLibrary.setAttribute('aria-expanded', String(visible));
}

function closeDrawer() {
  if (!app.classList.contains('show-library')) return;
  app.classList.remove('show-library');
  syncLibrary();
  openLibrary.focus();
}

function toggle() {
  if (app.classList.contains('show-library')) return closeDrawer();
  if (app.classList.contains('drawer-layout')) app.classList.add('show-library');
  else app.classList.toggle('hide-library');
  syncLibrary();
  if (sidebar.inert) openLibrary.focus();
  else search.focus();
}

const systemDark = matchMedia('(prefers-color-scheme: dark)');
const preference = 'testimony.appearance';
const theme = select('appearance', 'Appearance', [['system', 'System'], ['light', 'Light'], ['dark', 'Dark']], mode => {
  try {
    if (mode === 'system') localStorage.removeItem(preference);
    else localStorage.setItem(preference, mode);
  } catch { /* The selection still applies when browser storage is disabled. */ }
  applyTheme();
});
const appearance = el('label', 'appearance row', icon('appearance', 20), theme);
appearance.title = 'Appearance';
try {
  const saved = localStorage.getItem(preference);
  if (saved === 'light' || saved === 'dark') theme.value = saved;
} catch { /* Use the display preference. */ }

function applyTheme() {
  document.documentElement.dataset.theme = theme.value === 'system' ?
    (systemDark.matches ? 'dark' : 'light') : theme.value;
  player?.repaint();
}
applyTheme();
systemDark.onchange = applyTheme;
matchMedia('(prefers-contrast: more), (forced-colors: active)').onchange = applyTheme;

const dialogOpen = () => document.querySelector('dialog[open]');
const start = (record, where = '') => button(where + (record ? 'record-session' : 'import-session'),
  record ? 'Record audio' : 'Import files', record ? 'btn primary' : 'btn', async () => {
    closeDrawer();
    player?.pause();
    try {
      const {capture} = await import('./capture.js');
      if (dialogOpen()) return;
      player?.pause();
      capture(record, created);
    } catch (e) { notice(e.message, true); }
  }, icon(record ? 'mic' : 'upload'), record ? 'Record' : 'Import');
let creatingSample = false;

function sampleBusy(busy) {
  creatingSample = busy;
  const preview = content.querySelector('.sample-link');
  if (preview) preview.disabled = busy;
}

async function createSample(event) {
  const trigger = event.currentTarget;
  const focused = document.activeElement === trigger;
  // Navigation can supersede the write as well as the subsequent list request.
  const ticket = beginOpening({});
  sampleBusy(true);
  try {
    const result = await api('sample', {method: 'POST'});
    await created(result, ticket);
  } catch (e) {
    notice(e.message, true);
  } finally {
    if (opening === ticket) opening = null;
    trigger.disabled = false;
    sampleBusy(false);
    if (focused && document.activeElement === document.body) trigger.focus();
  }
}

const total = el('span', 'count');
sidebar.append(
  el('div', 'row between sidebar-head', brand(), button('collapse-sidebar', 'Close session library', 'icon-btn', toggle, icon('panel', 20))),
  el('div', 'actions row', start(false), start(true)),
  el('label', 'search row', icon('search', 17), search),
  el('div', 'row library-title', el('h2', '', 'Sessions'), total, el('span', 'spacer'), refresh), warning, library,
  el('footer', '', setup)
);
// A locked tab cannot save a recording. Mount the drawer and its
// capture controls only after a successful library response.
app.replaceChildren(content);
document.body.append(messages);
narrow.onchange = () => {
  closeDrawer();
  app.classList.remove('hide-library');
  syncLibrary();
};

function nameOf(s) {
  return s.app?.trim() || s.id;
}

// A library refresh supplies new summaries. Opening a session or typing
// in search should keep the same buttons, focus and formatted dates.
function loadLibrary(summaries) {
  const updated = new Map();
  for (const s of summaries) {
    const row = sessions.get(s.id);
    if (row && row.summary.app === s.app && row.summary.participant === s.participant &&
        row.summary.t0_epoch_ms === s.t0_epoch_ms) {
      updated.set(s.id, row);
      continue;
    }
    const name = nameOf(s);
    const subtitle = [s.participant, date(s.t0_epoch_ms)].filter(Boolean).join('  ·  ');
    const item = button('open-' + s.id, name + ' · ' + subtitle, 'session', () => openSession(s.id, true),
      el('span', 'session-name', name), el('span', 'small', subtitle));
    item.title = s.id;
    if (selected === s.id) item.setAttribute('aria-current', 'page');
    updated.set(s.id, {item, summary: s, text: [s.app, s.participant, s.id].join(' ').toLowerCase()});
  }
  sessions = updated;
  renderLibrary();
}

function renderLibrary() {
  const term = search.value.toLowerCase().trim();
  const matches = new Set();
  for (const {item, text} of sessions.values()) {
    if (text.includes(term)) matches.add(item);
  }
  total.textContent = matches.size;
  // Keep matching buttons connected while typing. A refresh can also
  // remove, replace, or reorder sessions after the reviewer tabs in.
  const active = document.activeElement;
  const focused = library.contains(active) ? active.title : '';
  for (let item = library.lastElementChild; item;) {
    const previous = item.previousElementSibling;
    if (!matches.has(item)) item.remove();
    item = previous;
  }
  let next = library.firstElementChild;
  for (const item of matches) {
    if (item === next) next = item.nextElementSibling;
    else library.insertBefore(item, next);
  }
  if (!matches.size) library.append(el('p', 'small none', term ? 'No matching sessions' : 'Your saved sessions appear here.'));
  if (focused && document.activeElement !== active) sessions.get(focused)?.item.focus();
}

function setSpeech(state, tiny = speech?.tiny) {
  speech = tiny && state.engineReady && state.tinyReady ?
    {...state, ready: true, tiny: true, model: 'Tiny English'} : state;
  setup.hidden = false;
  setup.lastChild.textContent = speech.ready ? 'Local transcription' : 'Speech setup';
  welcomeSetup.lastChild.textContent = speech.ready ? 'Speech is ready' : 'Speech setup';
  welcomeSetup.setAttribute('aria-label', welcomeSetup.lastChild.textContent);
}

function focusSpeechAction() {
  content.querySelector('[data-testid="transcribe"], [data-testid="setup"]')?.focus();
}

async function showSpeechSetup(event) {
  const trigger = event.currentTarget;
  try {
    const {guide} = await import('./setup.js');
    if (!trigger.isConnected || dialogOpen()) return;
    guide(speech, !!updateSpeechAction, (state, tiny) => {
      setSpeech(state, tiny);
      updateSpeechAction?.();
      if (!trigger.isConnected && !content.inert) focusSpeechAction();
    });
  } catch (e) { notice(e.message, true); }
}

let detailsDialog;
function showDetails(s) {
  if (opening) return;
  const d = modal('Session details');
  detailsDialog = d;
  d.addEventListener('close', () => { if (detailsDialog === d) detailsDialog = null; });
  const m = s.manifest;
  const rows = [['Folder', s.id], ['Application', m.app], ['Participant', m.participant],
    ['Date', date(m.t0_epoch_ms, true)], ['Build', m.commit], ['Tasks', m.tasks?.join('\n')], ['Notes', m.notes]];
  for (const [key, value] of rows) {
    if (value) d.append(el('div', 'detail', el('strong', '', key), el('span', '', value)));
  }
  d.showModal();
}

function welcomeBar() {
  return el('header', 'topbar row', brand(), el('span', 'spacer'), speech && openLibrary, appearance);
}

function welcome() {
  // The artwork illustrates the sample, independent of the recording.
  const waves = el('span', 'waves');
  const levels = [5, 9, 17, 12, 26, 38, 21, 12, 32, 55, 44, 22, 14, 21, 28, 16, 10, 19,
    36, 62, 89, 71, 58, 97, 80, 51, 38, 26, 13, 17, 31, 55, 74, 45, 32, 21, 11, 16,
    33, 53, 41, 23, 34, 21, 14, 20, 11, 8, 5];
  for (const [i, height] of levels.entries()) {
    const line = el('i');
    line.style.height = height + '%';
    line.style.backgroundPositionX = i / (levels.length - 1) * 100 + '%';
    waves.append(line);
  }
  waves.setAttribute('aria-hidden', 'true');
  const time = el('time', 'sample-time', '00:22');
  const quote = el('span', 'sample-quote', '“I clicked save and nothing happened.”');
  const summary = el('span', 'small', '5 findings · Narrated replay');
  time.id = 'preview-time';
  quote.id = 'preview-quote';
  summary.id = 'preview-summary';
  const action = 'Explore a sample session';
  const demo = button('explore-sample', action, 'sample-link', createSample,
    el('span', 'sample-art', waves, time), quote,
    el('span', 'sample-footer row between',
      el('span', '', el('strong', '', action), summary),
      el('span', 'sample-go', icon('arrow', 21))));
  demo.disabled = creatingSample;
  demo.setAttribute('aria-describedby', [time.id, quote.id, summary.id].join(' '));
  content.replaceChildren(welcomeBar(), el('section', 'welcome', el('div', 'intro',
      el('h1', '', sessions.size ? 'Start a session' : 'Start your first session'),
      el('p', '', 'Record a participant or import files to see their words alongside their actions.'),
      el('div', 'row actions', start(false, 'welcome-'), start(true, 'welcome-')),
      el('div', 'privacy row', icon('lock', 15), 'Recordings stay on this computer.'),
      welcomeSetup), demo));
  return demo;
}

async function created({id}, ticket) {
  if ((!ticket || ticket === opening) && search.value) {
    search.value = '';
    renderLibrary();
  }
  await reload(id, true, ticket);
}

function idFromHash() {
  try { return decodeURIComponent(location.hash.slice(1)); }
  catch { return ''; }
}

function libraryStatus(error, savedID) {
  const card = el('section', 'welcome library-status', el('span', 'mini-art', icon('library', 22)),
    el('h2', '', error ? 'Could not open the library' : 'Opening your session library…'));
  card.setAttribute('role', error ? 'alert' : 'status');
  if (error) {
    card.append(el('p', '', error),
      button('retry-library', 'Try again', 'btn', () => reload(savedID || idFromHash(), !!savedID), icon('refresh'), 'Try again'));
  }
  app.classList.add('first-visit');
  syncLibrary();
  content.replaceChildren(welcomeBar(), card);
}

async function reload(id, push = false, existingTicket) {
  if (!speech) libraryStatus();
  const ticket = existingTicket || beginOpening(push ? {} : {controller: new AbortController()});
  const request = ++libraryRequest;
  const previousSpeech = speech;
  try {
    const data = await api('sessions', {signal: ticket.controller?.signal});
    if (ticket !== opening && !push) return;
    // A completed save still needs to show up after navigation. Apply
    // summaries in request order without changing a later selection.
    if (request > appliedLibraryRequest) {
      appliedLibraryRequest = request;
      loadLibrary(data.sessions);
      warning.textContent = data.unreadable ? data.unreadable + ' session(s) could not be read.' : '';
    }
    if (ticket !== opening) return;
    if (!sidebar.isConnected) app.prepend(sidebar, dismiss);
    // A manual setup check can finish while the library is loading.
    if (speech === previousSpeech) setSpeech(data.speech);
    await openSession(push || sessions.has(id) ? id : sessions.keys().next().value || '', push, push);
  } catch (e) {
    if (ticket !== opening) return;
    if (push) {
      // A completed save has its own ID. The list can be unavailable even
      // when reading that session directly still works.
      if (await openSession(id, true, true)) notice('Session saved. Use Refresh library to update the list.');
    } else if (!speech) libraryStatus(e.message);
    else notice(e.message, true);
  } finally {
    if (opening === ticket) opening = null;
  }
}

function beginOpening(ticket) {
  // Writes and the library refresh after a save still need to finish.
  // Manual scans, session details and download checks are disposable.
  opening?.controller?.abort();
  exporting?.abort();
  exporting = null;
  if (detailsDialog?.open && !detailsDialog.inert) closeModal(detailsDialog);
  opening = ticket;
  return ticket;
}

async function openSession(id, push = false, saved = false) {
  const ticket = beginOpening({id, push, controller: new AbortController()});
  closeDrawer();
  try {
    const session = id ? await api('sessions/' + encodeURIComponent(id), {signal: ticket.controller.signal}) : null;
    if (ticket !== opening) return;
    const focus = document.activeElement;
    const restore = content.contains(focus) || (focus === document.body && (push || !!player));
    player?.destroy();
    player = null;
    updateSpeechAction = null;
    if (id !== idFromHash()) {
      history[push ? 'pushState' : 'replaceState'](null, '', id ? '#' + encodeURIComponent(id) : '/');
    }
    sessions.get(selected)?.item.removeAttribute('aria-current');
    selected = id;
    sessions.get(id)?.item.setAttribute('aria-current', 'page');
    app.classList.toggle('first-visit', !session);
    syncLibrary();
    const target = session ? workspace(session) : welcome();
    if (restore && document.activeElement === document.body) {
      if (focus === openLibrary && !openLibrary.inert) openLibrary.focus();
      else target.focus();
    }
    return true;
  } catch (e) {
    if (ticket !== opening) return;
    const message = saved ? 'Session saved. Could not open it. Refresh the library to try again.' : e.message;
    if (!player) libraryStatus(message, saved ? id : '');
    else if (idFromHash() !== selected) history.replaceState(null, '', '#' + encodeURIComponent(selected));
    notice(message, true);
  } finally {
    if (opening === ticket) opening = null;
  }
}

// A detail request started before a write can still carry the old state.
// Supersede it without undoing navigation to another session.
function sessionChanged(id, refresh) {
  if (opening?.id === id) return openSession(id, opening.push);
  if (refresh && selected === id && !opening) return openSession(id);
}

// A merge or transcription may finish just as its follow-up read fails.
// The only operation left to retry is opening the saved session.
function reloadAction(trigger, id, focused) {
  if (!trigger.isConnected) return;
  const retry = button('reload-session', 'Reload session', 'btn', async () => {
    retry.disabled = true;
    await openSession(id);
    if (retry.isConnected) {
      retry.disabled = false;
      if (document.activeElement === document.body) retry.focus();
    }
  }, icon('refresh'), 'Reload session');
  trigger.replaceWith(retry);
  if (focused && document.activeElement === document.body) retry.focus();
}

function workspace(s) {
  const m = s.manifest;
  const path = 'sessions/' + encodeURIComponent(s.id);
  const actions = el('div', 'session-actions row');
  const title = el('h1', '', nameOf({...m, id: s.id}));
  const details = button('session-details', 'Session details', 'icon-btn', () => showDetails(s), icon('info', 18));
  const byline = el('div', 'byline row',
    el('span', 'row', icon('user', 15), m.participant || 'Participant'),
    el('span', 'row', icon('calendar', 15), date(m.t0_epoch_ms, true)),
    el('span', 'badge local-status', icon('lock', 14), 'On this computer'));
  const heading = el('div', 'heading', el('div', 'row title', title, details), byline);
  const main = el('div', 'evidence');
  const left = el('section', 'transcript');
  const right = el('aside', 'findings');
  const strip = el('div', 'player');
  player = timeline(s, strip, left);
  const showTimeline = button('mobile-timeline', 'Timeline', '', () => switchPane(false));
  const findingCount = el('span', 'count', s.findings.length);
  const showFindings = button('mobile-findings', 'Findings', '', () => switchPane(true), 'Findings', findingCount);
  const switcher = el('div', 'pane-switch segmented', showTimeline, showFindings);
  function switchPane(review) {
    main.classList.toggle('review-pane', review);
    showTimeline.setAttribute('aria-pressed', String(!review));
    showFindings.setAttribute('aria-pressed', String(review));
  }
  switchPane(false);
  const current = player;
  findings(s, path, right, item => {
    switchPane(false);
    current.show(item);
    if (switcher.offsetWidth) showFindings.focus({preventScroll: true});
  }, n => { findingCount.textContent = n; }, () => sessionChanged(s.id, player !== current));
  main.append(left, right);
  const bar = el('header', 'session-bar row', openLibrary, heading, actions, appearance);
  if (s.canTranscribe) {
    const slot = el('div', 'row speech-actions');
    actions.append(slot);
    updateSpeechAction = () => {
      slot.replaceChildren();
      transcription(s, path, slot);
    };
    updateSpeechAction();
  }
  if (canBuildTimeline(s)) {
    const merge = button('merge', 'Build timeline', 'btn', async () => {
      const focused = document.activeElement === merge;
      merge.disabled = true;
      try {
        await api(path + '/merge', {method: 'POST'});
        await sessionChanged(s.id, true);
        reloadAction(merge, s.id, focused);
      } catch (e) {
        notice(e.message, true);
        merge.disabled = false;
        if (focused && document.activeElement === document.body) merge.focus();
      }
    });
    actions.append(merge);
  }
  if (s.audioError) heading.append(el('p', 'small warn', s.audioError));
  if (s.merged || s.audio || s.video || s.audioError) {
    const trigger = button('export-report', 'Export', 'btn export', async () => {
      if (opening || dialogOpen()) return;
      exporting?.abort();
      const task = new AbortController();
      exporting = task;
      try {
        const {showExport} = await import('./export.js');
        if (task.signal.aborted || !trigger.isConnected || dialogOpen()) return;
        showExport(path, nameOf({...m, id: s.id}), s, task);
      } catch (e) { notice(e.message, true); }
    }, icon('download', 18), el('span', '', 'Export'));
    trigger.title = 'Export';
    trigger.setAttribute('aria-haspopup', 'dialog');
    actions.append(trigger);
  }
  content.replaceChildren(bar, strip, switcher, main);
  return details;
}

function transcription(s, path, actions) {
  // A setup change applies to the next job. Keep Cancel on the live one.
  if (transcribing?.id === s.id) {
    actions.append(transcribing.progress, transcribing.cancel);
    return;
  }
  if (!speech.ready) {
    actions.append(button('setup', 'Set up transcription', 'btn', showSpeechSetup, icon('logo'), 'Set up transcription'));
    return;
  }
  const run = button('transcribe', 'Transcribe', 'btn primary', async () => {
    const controller = new AbortController();
    const progress = el('span', 'progress', 'Transcribing locally…');
    const cancel = button('cancel-transcription', 'Cancel', 'btn', () => controller.abort());
    transcribing = {id: s.id, progress, cancel};
    const focused = document.activeElement === run;
    run.replaceWith(progress, cancel);
    if (focused) cancel.focus();
    let finished = false, setupFailed = false;
    const requested = speech;
    try {
      const route = requested.tiny ? '/transcribe?model=tiny.en' : '/transcribe';
      const done = await api(path + route, {method: 'POST', signal: controller.signal});
      finished = true;
      notice(done.utterances === 1 ? 'Transcribed 1 speech segment.' : 'Transcribed ' + done.utterances + ' speech segments.');
    } catch (e) {
      // A missing engine or model can make the last setup check stale.
      // Keep a later choice made while the recording was being processed.
      setupFailed = e.status === 503;
      if (setupFailed && speech === requested) {
        try {
          const state = await api('speech', {signal: controller.signal});
          if (speech === requested) {
            setSpeech(state);
            if (!cancel.isConnected) updateSpeechAction?.();
          }
        } catch { /* Keep the original transcription error. */ }
      }
      notice(e.name === 'AbortError' ? 'Transcription canceled. Your recording is saved.' : e.message, true);
    } finally {
      // Settle the controls even if refreshing the session fails. Reopening
      // this session while the job ran may have moved them to a new panel.
      progress.remove();
      const wasFocused = document.activeElement === cancel;
      transcribing = null;
      if (finished) {
        cancel.disabled = true;
        // Only a read remains, even if setup changes before that read succeeds.
        if (cancel.isConnected) updateSpeechAction = null;
      } else if (cancel.isConnected) {
        updateSpeechAction();
        if (wasFocused) focusSpeechAction();
      }
      const available = content.querySelector('[data-testid="transcribe"]');
      if (available) available.disabled = false;
      // A missing engine or model stops before touching the session.
      // Keep the review position and any open export in that case.
      if (!setupFailed) await sessionChanged(s.id, true);
      if (finished) reloadAction(cancel, s.id, wasFocused);
    }
  }, icon('logo'), 'Transcribe');
  run.disabled = !!transcribing;
  actions.append(run);
}

async function openAddress(initial = false) {
  try {
    if (await unlockTab() || initial || !speech) return reload(idFromHash());
    return openSession(idFromHash());
  } catch {
    const message = 'Open the full private link from the terminal running Testimony.';
    if (!speech) return libraryStatus(message);
    if (selected) history.replaceState(null, '', '#' + encodeURIComponent(selected));
    notice(message, true);
  }
}

window.addEventListener('popstate', () => openAddress());
window.addEventListener('keydown', e => {
  if (dialogOpen() || e.metaKey || e.altKey || e.ctrlKey) return;
  if (e.key === 'Escape') return closeDrawer();
  if (e.target.closest('input,select,button,textarea,a')) return;
  if (e.code === 'Space' && player && !e.repeat) {
    e.preventDefault();
    player.toggle();
  }
});
openAddress(true);
