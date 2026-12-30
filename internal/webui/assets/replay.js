import {button, clock, closeModal, control, el, icon, modal} from './ui.js';

// The recording supplies pixels only. The microphone is a separate file
// with a signed offset on the session clock.
export function replay(session, links, position, entry, rate) {
  const dialog = modal(entry ? 'Replay clip' : 'Screen recording', stop);
  dialog.classList.add('replay');
  const video = control('video', 'movie', 'Recorded screen');
  video.playsInline = video.muted = true;
  const voice = session.audio ? el('audio') : null;
  const message = el('p', 'warn');
  message.setAttribute('role', 'status');
  const time = el('span', 'timing');
  const slider = control('input', 'clip-seek', 'Seek in recording');
  slider.type = 'range';
  slider.step = 'any';
  const toggle = button('clip-play', 'Play', 'play', () => video.paused ? play() : pause(), icon('play'));
  const narration = button('narration', 'Narration', 'text-btn', () => {
    setNarration(!audible);
    align();
  }, icon('mic', 16), 'Narration');
  narration.setAttribute('aria-pressed', 'true');
  const controls = el('div', 'clip-controls row', toggle, time, slider, voice && narration);
  let audible = !!voice, playing = false, closed = false, frame;
  const [from, through] = entry?.payload.window ?? [0, Infinity];
  const start = Math.max(0, from);
  let end = through;
  let videoBlocked = false, voiceBlocked = false;

  // A successful retry clears only its own prompt. Other guidance can
  // still apply, in particular for recordings without a duration.
  function guidance() {
    if (closed || video.error || !(end > start)) return;
    let hint = '';
    if (videoBlocked) hint = 'Press Play to start the video.';
    else if (voice?.error) hint = 'The microphone recording is unavailable. You can still watch the video.';
    else if (voiceBlocked) hint = 'Turn on narration to hear the microphone.';
    else if (video.controls && !Number.isFinite(end)) hint = 'The duration is unavailable. Use the video controls to play the recording.';
    if (message.textContent !== hint) message.textContent = hint;
  }

  function setNarration(enabled, blocked = false) {
    audible = enabled;
    voiceBlocked = blocked;
    narration.setAttribute('aria-pressed', String(enabled));
    guidance();
  }

  function suspend() {
    playing = false;
    cancelAnimationFrame(frame);
    voice?.pause();
  }

  function pause() {
    suspend();
    video.pause();
    toggle.replaceChildren(icon('play'));
    toggle.setAttribute('aria-label', 'Play');
  }

  function play() {
    if (closed || toggle.disabled) return;
    if (video.ended || video.currentTime < start || video.currentTime >= end) video.currentTime = start;
    video.play().catch(error => {
      if (!closed && error.name !== 'AbortError' && !video.error && video.paused) {
        pause();
        videoBlocked = true;
        guidance();
      }
    });
  }

  function align() {
    if (!voice || voice.error || !voice.readyState) return;
    const target = video.currentTime - session.offset;
    if (!audible || !playing || video.seeking || target < 0 || target >= voice.duration) {
      voice.pause();
      return;
    }
    if (!voice.seeking && (voice.paused || Math.abs(voice.currentTime - target) > 0.18)) voice.currentTime = target;
    if (voice.paused) {
      voice.play().catch(error => {
        if (closed || error.name === 'AbortError' || voice.error || !voice.paused) return;
        setNarration(false, true);
      });
    }
  }

  function update() {
    if (closed) return;
    if (video.currentTime >= end) {
      if (playing) pause();
      if (video.currentTime > end && end < video.duration) video.currentTime = end;
    }
    if (video.controls) { align(); return; }
    slider.value = video.currentTime;
    const label = clock(video.currentTime) + ' / ' + clock(end);
    if (time.textContent !== label) {
      time.textContent = label;
      slider.setAttribute('aria-valuetext', label);
    }
    align();
  }
  function tick() {
    update();
    if (playing) frame = requestAnimationFrame(tick);
  }

  function stop() {
    if (closed) return true;
    closed = true;
    pause();
    return true;
  }
  dialog.addEventListener('close', () => {
    stop();
    for (const element of [video, voice]) {
      if (!element) continue;
      element.removeAttribute('src');
      element.load();
    }
  });
  toggle.disabled = slider.disabled = true;
  slider.oninput = () => {
    voice?.pause();
    video.currentTime = Number(slider.value);
    update();
  };
  function setBounds() {
    if (closed || video.error) return false;
    end = Math.min(video.duration, through);
    if (!(end > start)) {
      pause();
      toggle.disabled = slider.disabled = true;
      message.textContent = 'This moment falls outside the screen recording.';
      return false;
    }
    if (video.controls || !Number.isFinite(end)) {
      video.controls = true;
      toggle.hidden = time.hidden = slider.hidden = true;
      controls.hidden = !voice;
      guidance();
      return false;
    }
    slider.min = start;
    slider.max = end;
    toggle.disabled = slider.disabled = false;
    guidance();
    return true;
  }
  video.onloadedmetadata = () => {
    // A streamed recording can reveal its length during playback. Repair
    // the range without repeating the initial seek or starting playback.
    video.ondurationchange = () => { if (setBounds()) update(); };
    if (!setBounds()) return;
    video.currentTime = entry || position >= end ? start : Math.max(0, position);
    update();
    play();
  };
  video.onplaying = () => {
    if (closed || video.paused) return;
    playing = true;
    videoBlocked = false;
    guidance();
    toggle.replaceChildren(icon('pause'));
    toggle.setAttribute('aria-label', 'Pause');
    cancelAnimationFrame(frame);
    tick();
  };
  video.ontimeupdate = video.onseeked = update;
  video.onwaiting = suspend;
  video.onseeking = () => voice?.pause();
  video.onpause = video.onended = () => { if (!closed && video.paused) pause(); };
  video.onerror = () => {
    if (closed) return;
    pause();
    slider.disabled = toggle.disabled = true;
    message.textContent = 'This browser cannot play the screen recording. Try another browser or open the original file.';
  };
  if (voice) {
    // The browser's own controls can change the rate during playback.
    video.onratechange = () => {
      if (!closed) voice.playbackRate = video.playbackRate;
    };
    voice.onloadedmetadata = align;
    voice.onerror = () => {
      if (closed) return;
      setNarration(false);
      narration.disabled = true;
    };
    voice.defaultPlaybackRate = voice.playbackRate = rate;
    voice.src = links.audio;
  }
  video.defaultPlaybackRate = video.playbackRate = rate;
  video.src = links.video;
  dialog.append(video, controls, message);
  if (voice) dialog.append(voice);
  if (entry) {
    const data = entry.payload;
    dialog.append(el('p', 'clip-caption', el('time', 'small', clock(entry.t)),
      data.text || data.selector || data.route || data.kind || entry.id));
  }
  dialog.showModal();
  return () => {
    if (!closed) { stop(); closeModal(dialog); }
  };
}
