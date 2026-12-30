import {button, clock, control, el, icon, notice, sizedSelect, select} from './ui.js';

const pageSize = 100;

// Place utterance spans above event ticks on the same time scale as the slider.
function draw(canvas, entries, start, end) {
  const width = canvas.clientWidth;
  // The first resize notification paints the timeline once it is mounted.
  if (!width) return;
  const ratio = window.devicePixelRatio || 1;
  canvas.width = width * ratio;
  canvas.height = 42 * ratio;
  const ctx = canvas.getContext('2d');
  ctx.scale(ratio, ratio);
  const x = t => 6 + (width - 12) * (t - start) / (end - start || 1);
  const colors = getComputedStyle(canvas);
  const speech = colors.getPropertyValue('--speech');
  const event = colors.getPropertyValue('--event');
  ctx.fillStyle = colors.getPropertyValue('--track');
  ctx.beginPath();
  ctx.roundRect(6, 12, Math.max(0, width - 12), 15, 3);
  ctx.fill();
  let lastPixel, speechStart, speechEnd;
  for (const e of entries) {
    if (e.src === 'speech') {
      const left = x(e.t);
      const span = Math.max(2, x(e.payload.t1) - left || 2);
      const from = Math.round(left * ratio);
      const to = Math.round((left + span) * ratio);
      // Keep extensions of the current mark, even for identical start times.
      if (from === speechStart && to <= speechEnd) continue;
      speechStart = from;
      speechEnd = to;
      ctx.fillStyle = speech;
      ctx.beginPath();
      ctx.roundRect(left, 12, span, 15, 3);
      ctx.fill();
    } else {
      // The timeline is ordered. One mark is enough for all events
      // sharing a device pixel, including rapid terminal output.
      const pixel = Math.round(x(e.t) * ratio);
      if (pixel === lastPixel) continue;
      lastPixel = pixel;
      ctx.fillStyle = event;
      ctx.fillRect(pixel / ratio - 1, 30, 2, 7);
    }
  }
}

function row(entry, activeFinding, jump, showSpeaker) {
  const data = entry.payload;
  const speech = entry.src === 'speech';
  const body = el('span', 'entry-body');
  const text = typeof data.text === 'string' ? data.text : '';
  const isEvidence = activeFinding?.evidence?.includes(entry.id);
  if (speech) {
    const tagged = isEvidence && activeFinding.quote;
    const pos = tagged ? text.indexOf(tagged) : -1;
    if (pos < 0) body.textContent = text || 'No speech text';
    else body.append(text.slice(0, pos), el('mark', '', tagged), text.slice(pos + tagged.length));
    if (showSpeaker && data.speaker) body.prepend(el('strong', 'speaker', data.speaker), ' ');
  } else {
    body.append(el('span', 'kind', icon('cursor', 13), data.kind || 'Event'));
    body.append(el('span', 'event-label', text || data.selector || data.route || ''));
    if (data.value) body.append(el('span', 'value', data.value));
  }
  const stamp = el('time', '', clock(entry.t));
  const label = () => stamp.textContent + ' ' + (speech ? body.textContent :
    Array.from(body.children, part => part.textContent).filter(Boolean).join(' '));
  const item = button('entry-' + entry.id, label(), 'entry ' + entry.src, () => {
    jump(entry);
    if (!speech) {
      const more = body.querySelector('.event-detail');
      if (more) more.remove();
      else body.append(el('span', 'event-detail', [entry.id, data.selector, data.route].filter(x => typeof x === 'string').join('  ·  ')));
      item.setAttribute('aria-expanded', String(!more));
      item.setAttribute('aria-label', label());
    }
  }, stamp, body);
  if (isEvidence) item.classList.add('cited');
  item.setAttribute('aria-expanded', 'false');
  item.title = [entry.id, data.speaker, data.selector, data.route].filter(x => typeof x === 'string').join(' · ');
  return item;
}

// First entry after the clock, or at the clock for the lower bound.
function boundary(rows, time, includeEqual = false) {
  let lo = 0, hi = rows.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (rows[mid].t < time || !includeEqual && rows[mid].t === time) lo = mid + 1;
    else hi = mid;
  }
  return lo;
}

function actionLink(event, jump) {
  const {kind, text, route, selector} = event.payload;
  const terminal = kind === 'terminal_output';
  const title = terminal ? 'Terminal' : kind || 'Action';
  const parts = [text, selector, route].filter(s => typeof s === 'string' && s);
  const target = parts.shift() || event.id;
  const stamp = clock(event.t);
  const label = [stamp, title, target, ...parts].join(' · ');
  const link = button('jump-' + event.id, 'Jump to ' + label, 'nearby-action', () => jump(event),
    el('time', '', stamp), el('span', 'action-target', el('strong', '', title + ' '),
      el(terminal ? 'code' : 'span', '', target), parts.length ? el('span', 'small', parts.join(' · ')) : null),
    icon('arrow', 16));
  link.title = 'Jump to event';
  return link;
}

export function canBuildTimeline(session) {
  return !session.merged && (session.interactions || session.transcript);
}

export function timeline(session, strip, section) {
  const entries = session.timeline;
  const showSpeaker = entries.some(e => e.src === 'speech' && e.payload.speaker &&
    e.payload.speaker !== session.manifest.participant);
  const audio = session.audio ? new Audio() : null;
  const hasAudio = () => !!audio && !audio.error;
  const offset = session.offset;
  const start = Math.min(0, entries[0]?.t || 0, offset);
  let end = entries.reduce((t, e) => Math.max(t, e.t, e.src === 'speech' && Number.isFinite(e.payload.t1) ? e.payload.t1 : 0), 0);
  let now = start, frame, previous, active = -1, playing = false, destroyed = false;
  let recordingEnd, replayRequested = false;
  let filter = 'all', rows = entries, finding, selected, page = 0;
  let lastFilter, lastTerm = '';
  let events, nearby, closeReplay;
  const visible = [];
  const list = el('div', 'entries');
  const query = control('input', 'search-timeline', 'Search timeline');
  query.type = 'search';
  query.placeholder = 'Search timeline';
  query.oninput = applyFilters;
  const searchBar = el('label', 'search row', icon('search', 16), query);
  searchBar.hidden = true;
  const search = button('find-text', 'Search timeline', 'icon-btn', () => {
    searchBar.hidden = !searchBar.hidden;
    if (!searchBar.hidden) query.focus();
    else { query.value = ''; applyFilters(); }
  }, icon('search'));
  const tabs = el('div', 'segmented');
  for (const [value, label] of [['all', 'All'], ['speech', 'Speech'], ['event', 'Events']]) {
    const tab = button('filter-' + value, label, '', () => {
      filter = value;
      applyFilters();
    });
    tab.value = value;
    tabs.append(tab);
  }
  section.append(el('div', 'section-head row', el('h2', '', 'Timeline'), tabs, search), searchBar, list);

  // Keep a bounded index only for rows visited during a search.
  const searchable = new Map();
  let remaining = 2 * 1024 * 1024;
  function searchText(e) {
    const cached = searchable.get(e);
    if (cached !== undefined) return cached;
    const text = [e.id, e.payload.text, e.payload.kind, e.payload.route, e.payload.selector, e.payload.value, e.payload.speaker]
      .filter(x => typeof x === 'string').join(' ').toLowerCase();
    if (text.length + 32 <= remaining) {
      remaining -= text.length + 32;
      searchable.set(e, text);
    }
    return text;
  }

  function applyFilters() {
    const term = query.value.trim().toLowerCase();
    for (const tab of tabs.children) tab.setAttribute('aria-pressed', String(filter === tab.value));
    // Adding characters can only narrow this filter's results. Keep the
    // existing page and expanded event details if every row still matches.
    const narrower = term && filter === lastFilter && term.startsWith(lastTerm);
    const source = narrower ? rows : entries;
    lastTerm = term;
    lastFilter = filter;
    rows = filter === 'all' && !term ? entries : source.filter(e =>
      (filter === 'all' || e.src === filter) && (!term || searchText(e).includes(term)));
    if (narrower && rows.length === source.length) return;
    render();
  }

  function browse(index) {
    const focused = list.contains(document.activeElement);
    render(index);
    if (focused) list.querySelector('.entry').focus();
  }

  function render(index) {
    // A filter can move or temporarily hide the chosen row. Keep its
    // identity until playback or a new seek takes over the clock.
    const chosen = selected ? rows.indexOf(selected) : -1;
    page = index ?? (chosen < 0 ? 0 : Math.floor(chosen / pageSize));
    active = -1;
    nearby = null;
    visible.length = 0;
    list.replaceChildren();
    if (!rows.length) {
      let hint = 'No matching entries.';
      if (!entries.length) {
        if (canBuildTimeline(session)) hint = 'Choose Build timeline to see the saved evidence.';
        else if (session.canTranscribe) hint = 'Transcribe this recording to see timed speech here.';
        else hint = 'No timeline entries yet.';
      }
      list.append(el('p', 'none', hint));
      return;
    }
    if (page > 0) list.append(button('earlier', 'Earlier entries', 'text-btn', () => browse(page - 1)));
    for (let i = page * pageSize; i < Math.min(rows.length, (page + 1) * pageSize); i++) {
      const item = row(rows[i], finding, entry => {
        const collapse = nearby?.previousElementSibling === item;
        clearNearby();
        seek(entry.t, i);
        if (!collapse && entry.src === 'speech') showNearby(entry, item);
      }, showSpeaker);
      visible.push(item);
      list.append(item);
    }
    if ((page + 1) * pageSize < rows.length) list.append(button('later', 'Later entries', 'text-btn', () => browse(page + 1)));
    list.scrollTop = 0;
    if (chosen < 0) highlight();
    else highlight(index === undefined ? 'seek' : undefined, chosen);
  }

  function clearNearby() {
    if (!nearby) return;
    nearby.previousElementSibling.setAttribute('aria-expanded', 'false');
    nearby.remove();
    nearby = null;
  }

  function jump(event) {
    // Follow the chosen action even when another entry shares its timestamp.
    if (playing) pause();
    const index = entries.indexOf(event);
    selected = event;
    filter = 'all';
    query.value = '';
    applyFilters();
    seek(event.t, index);
    visible[index % pageSize].focus({preventScroll: true});
  }

  async function watch(entry) {
    pause();
    try {
      const {replay} = await import('./replay.js');
      if (!destroyed && !document.querySelector('dialog[open]')) {
        // Play can restart while the first replay module is loading.
        if (playing) pause();
        closeReplay = replay({audio: hasAudio(), offset}, session.links, now, entry, Number(speed.value));
      }
    } catch { notice('Could not open the recording. Check that Testimony is still running.', true); }
  }

  function showNearby(entry, item) {
    // Build one ordered event list lazily. Even a long overlapping
    // utterance only creates buttons for the first few visible actions.
    events ??= entries.filter(e => e.src === 'event');
    const [lo, hi] = entry.payload.window;
    let at = boundary(events, lo, true);
    const limit = boundary(events, hi);
    const heading = el('strong', '', 'Nearby actions');
    const group = control('section', 'nearby', 'Actions near ' + clock(entry.t), 'nearby');
    const header = el('div', 'row', heading, el('span', 'count', limit - at));
    if (session.video) {
      header.append(button('replay-' + entry.id, 'Replay clip', 'text-btn', () => watch(entry), icon('play', 16), 'Replay clip'));
    }
    group.append(header);
    if (at === limit) group.append(el('p', 'small', 'No actions recorded near these words.'));
    function more(focus) {
      const stop = Math.min(at + 5, limit);
      const first = at;
      for (; at < stop; at++) {
        const event = events[at];
        const link = actionLink(event, jump);
        if (session.video) {
          const replay = button('replay-' + event.id, 'Replay action at ' + clock(event.t), 'icon-btn',
            () => watch(event), icon('play', 16));
          group.append(el('div', 'row action-clip', link, replay));
        } else group.append(link);
        if (focus && at === first) link.focus();
      }
      if (at < limit) {
        const next = button('more-actions', 'More actions', 'text-btn', () => {
          next.remove();
          more(true);
        });
        group.append(next);
      }
    }
    more(false);
    item.setAttribute('aria-expanded', 'true');
    item.after(group);
    nearby = group;
    const area = list.getBoundingClientRect();
    const top = item.getBoundingClientRect().top;
    const overflow = group.getBoundingClientRect().bottom - area.bottom;
    if (overflow > 0 && top > area.top) list.scrollTop += Math.min(overflow + 8, top - area.top);
  }

  // An explicit selection identifies one row, even when multiple rows
  // share a timestamp at a page boundary. Playback follows the clock.
  function highlight(mode, index = boundary(rows, now) - 1) {
    // While a row is playing, let the reviewer scroll and browse other
    // pages. Only move the viewport on a new row or an explicit seek.
    if (index === active && mode !== 'seek') return;
    if (mode && index >= 0 && page !== Math.floor(index / pageSize)) render(Math.floor(index / pageSize));
    if (index !== active) {
      const old = list.querySelector('.current');
      old?.classList.remove('current');
      old?.removeAttribute('aria-current');
    }
    active = index;
    if (index < 0 || Math.floor(index / pageSize) !== page) return;
    const target = visible[index % pageSize];
    target.classList.add('current');
    target.setAttribute('aria-current', 'true');
    if (mode) {
      const box = target.getBoundingClientRect(), area = list.getBoundingClientRect();
      if (box.top < area.top || box.bottom > area.bottom) list.scrollTop += box.top - area.top - area.height / 3;
    }
  }

  const seekBar = control('input', 'seek', 'Seek through session');
  seekBar.type = 'range';
  seekBar.min = start;
  seekBar.max = end;
  seekBar.step = 'any';
  seekBar.value = now;
  seekBar.oninput = () => {
    clearNearby();
    seek(Number(seekBar.value));
  };
  const canvas = el('canvas');
  canvas.setAttribute('aria-hidden', 'true');
  const scrub = el('div', 'scrub', canvas, seekBar);
  const time = el('span', 'elapsed');
  const duration = el('span', 'duration');
  const play = button('play', audio ? 'Play recording' : 'Play timeline', 'play', toggle, icon('play', 21));
  const speed = select('speed', 'Playback speed', [['1', '1×'], ['1.25', '1.25×'], ['1.5', '1.5×'], ['2', '2×'], ['0.75', '0.75×']],
    v => { if (audio) audio.playbackRate = Number(v); });
  const status = el('span', 'row playback-media');
  status.id = status.dataset.testid = 'playback-media';
  play.setAttribute('aria-describedby', status.id);
  function mediaIcon(name, glyph, available) {
    const track = el('span', 'row', icon(available ? glyph : glyph + 'Off', 16));
    track.title = available ? name : 'No ' + name.toLowerCase();
    track.setAttribute('role', 'img');
    track.setAttribute('aria-label', track.title);
    return track;
  }
  function describeMedia() {
    const sound = hasAudio();
    const label = sound ? (session.video ? 'Audio and video' : 'Audio only') : 'Silent replay';
    status.replaceChildren(mediaIcon('Audio', 'sound', sound), mediaIcon('Video', 'video', session.video), label);
  }
  describeMedia();
  const legend = el('div', 'legend row', status);
  if (entries.length) {
    legend.append(el('span', 'row keys', el('span', 'key speech-color', 'Speech'), el('span', 'key event-color', 'Events')));
  }
  if (session.video) {
    legend.append(button('watch-screen', 'Watch screen recording from playhead', 'text-btn',
      () => watch(), icon('screen', 16), 'Watch screen'));
  }
  strip.append(el('div', 'transport row', play, el('div', 'timing', time, duration), scrub, sizedSelect(speed)), legend);
  const repaint = () => draw(canvas, entries, start, end);
  let resized, painted = false;
  const observer = new ResizeObserver(() => {
    // The canvas scales with its container throughout a sidebar slide.
    // Paint immediately on first mount and at full resolution once settled.
    clearTimeout(resized);
    if (!painted && canvas.clientWidth) { repaint(); painted = true; }
    else resized = setTimeout(repaint, 75);
  });
  observer.observe(canvas);

  function updateDuration() {
    play.disabled = seekBar.disabled = end <= start;
    seekBar.max = end;
    duration.textContent = ' / ' + clock(end);
    repaint();
  }

  function indicate() {
    const label = playing ? 'Pause' : hasAudio() ? 'Play recording' : 'Play silent timeline';
    play.setAttribute('aria-label', label);
    play.title = label + ' (Space)';
    play.replaceChildren(icon(playing ? 'pause' : 'play', 21));
  }

  function position(t, mode, index) {
    now = Math.max(start, Math.min(t, end));
    seekBar.value = now;
    const formatted = clock(now);
    if (time.textContent !== formatted) {
      time.textContent = formatted;
      seekBar.setAttribute('aria-valuetext', formatted);
    }
    highlight(mode, index);
  }

  function seek(t, index) {
    selected = rows[index];
    position(t, 'seek', index);
    alignRecording();
  }

  function beforeRecordingEnd() {
    // A signed offset and duration can round in opposite directions.
    // Bound just their addition error, well below one audio sample.
    return recordingEnd !== undefined &&
      recordingEnd - now > Number.EPSILON * (Math.abs(offset) + audio.duration);
  }

  function alignRecording(startPlaying = false) {
    // The last event is only a provisional end until loadedmetadata.
    // A seek while waiting supersedes an earlier request to replay.
    if (hasAudio() && recordingEnd === undefined) {
      replayRequested = startPlaying && now >= end;
      return;
    }
    if (playing && now >= end) {
      if (!startPlaying) { pause(); return; }
      selected = null;
      position(start, 'seek');
    }
    previous = performance.now();
    if (beforeRecordingEnd()) {
      const at = Math.max(0, now - offset);
      if (at !== audio.currentTime) audio.currentTime = at;
    }
    if (playing) {
      syncAudio();
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(tick);
    }
  }

  function pause() {
    playing = false;
    cancelAnimationFrame(frame);
    audio?.pause();
    indicate();
  }

  function syncAudio() {
    if (recordingEnd === undefined) return;
    if (now < offset || !beforeRecordingEnd()) { audio.pause(); return; }
    if (audio.paused) {
      const at = now - offset;
      if (at !== audio.currentTime) audio.currentTime = at;
      audio.play().catch(e => {
        if (!destroyed && playing && e.name !== 'AbortError') {
          pause();
          notice('The recording could not be played.', true);
        }
      });
    }
  }

  function advance(next) {
    selected = null;
    position(next, 'playback');
    if (now >= end) pause();
  }

  function tick(ts) {
    if (!playing) return;
    const delta = Math.max(0, ts - previous) / 1000 * Number(speed.value);
    if (delta < 0.04) { frame = requestAnimationFrame(tick); return; }
    previous = ts;
    let next = now + delta;
    // A late frame crossing the silent lead-in must still start at
    // the first sample, even if the entire clip fits in that frame.
    if (hasAudio() && now < offset) next = Math.min(next, offset);
    else if (audio && !audio.paused) next = audio.currentTime + offset;
    else if (audio?.ended && beforeRecordingEnd()) next = recordingEnd;
    advance(next);
    if (!playing) return;
    syncAudio();
    frame = requestAnimationFrame(tick);
  }

  function toggle() {
    if (playing) { pause(); return; }
    if (play.disabled) return;
    playing = true;
    alignRecording(true);
    indicate();
  }

  if (audio) {
    // Browsers can pause animation frames while a recording keeps
    // playing. Follow the media clock only within the recorded span.
    audio.ontimeupdate = audio.onended = () => {
      if (!playing || audio.seeking || (audio.paused && !audio.ended)) return;
      if (now < offset || !beforeRecordingEnd()) return;
      const next = audio.ended ? recordingEnd : offset + audio.currentTime;
      if (next <= now) return;
      previous = performance.now();
      advance(next);
    };
    audio.onloadedmetadata = () => {
      if (!Number.isFinite(audio.duration)) return;
      recordingEnd = offset + audio.duration;
      end = Math.max(end, recordingEnd);
      updateDuration();
      alignRecording(replayRequested);
    };
    audio.onerror = () => {
      if (destroyed) return;
      recordingEnd = undefined;
      pause();
      describeMedia();
      notice('Unable to play audio.wav. Check the recording.', true);
    };
    audio.preload = 'metadata';
    audio.src = session.links.audio;
  }
  applyFilters();
  updateDuration();
  indicate();
  position(now);
  return {
    toggle,
    pause,
    repaint,
    show(f) {
      pause();
      finding = f;
      filter = 'all';
      query.value = '';
      // The finding's time may refer to a different event, pages away
      // from the utterance a reviewer needs to hear. Select it before
      // resetting the filters so only its own page needs rendering.
      const cited = new Set(f.evidence);
      // Only a cited utt-* line validates a quote. An earlier imported
      // line can repeat it. Keep that fallback for older findings.
      let index = -1;
      for (let i = 0; f.quote && i < entries.length; i++) {
        const e = entries[i];
        if (e.src !== 'speech' || !cited.has(e.id) ||
            typeof e.payload.text !== 'string' || !e.payload.text.includes(f.quote)) continue;
        if (e.id.startsWith('utt-')) { index = i; break; }
        if (index < 0) index = i;
      }
      selected = entries[index];
      applyFilters();
      if (index >= 0) {
        seek(rows[index].t, index);
        showNearby(rows[index], visible[index % pageSize]);
      } else seek(f.t);
    },
    destroy() {
      destroyed = true;
      closeReplay?.();
      pause();
      observer.disconnect();
      clearTimeout(resized);
      if (audio) {
        audio.removeAttribute('src');
        audio.load();
      }
    }
  };
}
