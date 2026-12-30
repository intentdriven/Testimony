import {api, checkEvidenceSize, closeModal, button, clock, control, el, fileField, icon, modal} from './ui.js';
import {maxVideo, recordingName, screenFormat, shareWindow, startVideo} from './screen.js';

const rate = 16000;
const maxSamples = rate * 2 * 3600;
const maxFile = 256 * 1024 * 1024;

// Match the server's PCM format even if the server has stopped. The
// browser checks compare the recovery file with the saved WAV byte for byte.
function wavHeader(size) {
  const bytes = new Uint8Array(44);
  const header = new DataView(bytes.buffer);
  const text = new TextEncoder();
  bytes.set(text.encode('RIFF'));
  header.setUint32(4, size + 36, true);
  bytes.set(text.encode('WAVEfmt '), 8);
  header.setUint32(16, 16, true);
  header.setUint16(20, 1, true);
  header.setUint16(22, 1, true);
  header.setUint32(24, rate, true);
  header.setUint32(28, rate * 2, true);
  header.setUint16(32, 2, true);
  header.setUint16(34, 16, true);
  bytes.set(text.encode('data'), 36);
  header.setUint32(40, size, true);
  return bytes;
}

// A WAV saved by Testimony already has the right format. Recognize only
// the fixed 44-byte PCM header. Leave other chunk layouts to the browser.
async function canonicalPCM(file) {
  const size = file.size - 44;
  if (size <= 0 || size % 2) return null;
  const header = new Uint8Array(await file.slice(0, 44).arrayBuffer());
  if (!wavHeader(size).every((value, i) => value === header[i])) return null;
  if (size > maxSamples * 2) throw Error('Choose an audio clip of two hours or less.');
  return file.slice(44);
}

// Let the browser decode supported containers at the canonical sample rate.
// Fold stereo into mono in short blocks so the conversion can yield to the UI.
async function decode(file) {
  if (!file.size || file.size > maxFile) throw Error('Select a nonempty audio file up to 256 MiB.');
  const pcm = await canonicalPCM(file);
  if (pcm) return pcm;
  const context = new OfflineAudioContext(1, 1, rate);
  let audio;
  try {
    audio = await context.decodeAudioData(await file.arrayBuffer());
  } catch {
    throw Error('This browser could not decode the file. Try a WAV file or import the transcript instead.');
  }
  if (audio.length > maxSamples) throw Error('Choose an audio clip of two hours or less.');
  const channels = Array.from({length: audio.numberOfChannels}, (_, i) => audio.getChannelData(i));
  const chunks = [];
  for (let at = 0; at < audio.length;) {
    const frames = Math.min(rate * 10, audio.length - at);
    const view = new DataView(new ArrayBuffer(frames * 2));
    for (let i = 0; i < frames; i++, at++) {
      let sum = 0;
      for (const data of channels) sum += data[at];
      const value = Math.round(sum * 32768 / channels.length);
      view.setInt16(i * 2, Math.max(-32768, Math.min(32767, value)), true);
    }
    chunks.push(view.buffer);
    if (at % (rate * 60) === 0) await new Promise(resolve => setTimeout(resolve, 0));
  }
  return new Blob(chunks);
}

function input(id, name, placeholder) {
  const field = control('input', id, name);
  field.placeholder = placeholder;
  field.maxLength = 160;
  return field;
}

function picker(id, label, accept) {
  const file = control('input', id, label);
  file.type = 'file';
  file.accept = accept;
  return file;
}

function field(label, node) {
  return el('label', 'field', label, node);
}

export function capture(record, created) {
  let busy = false, stream, context, recorder, audio, started, display, video, savingMedia = false;
  const downloads = new Map();
  const timestamp = control('code', 'rescue-start', 'Session start in epoch milliseconds');
  const recovery = el('p', 'small recovery', 'Keep this start time for action logs (epoch ms) ', timestamp);
  const dialog = modal(record ? 'Record a session' : 'Import files', () => {
    if (busy || recorder || savingMedia) return false;
    return !(audio || downloads.size) || confirm('Discard this unsaved recording?');
  });
  const app = input('session-name', 'Application', 'e.g. Settings');
  const participant = input('participant', 'Participant ID', 'P1');
  participant.value = 'P1';
  const tasks = control('textarea', 'tasks', 'Tasks');
  tasks.rows = 2;
  tasks.placeholder = 'One task per line (optional)';
  tasks.maxLength = 3000;
  const message = el('p', 'form-error');
  message.setAttribute('role', 'alert');
  const media = el('div', 'media');
  const audioFile = picker('audio-file', 'Audio file', 'audio/*,.mov,.mp4');
  const videoFile = picker('video-file', 'Screen recording', 'video/webm,video/mp4,.webm,.mp4');
  const transcript = picker('transcript-file', 'Transcript', '.jsonl');
  const interactions = picker('interaction-file', 'Interactions', '.jsonl');
  const offset = input('audio-offset', 'Audio offset in seconds', '0');
  offset.type = 'number';
  offset.step = 'any';
  const offsetGroup = el('div', '', field('Audio offset in seconds', offset),
    el('p', 'small', 'Use 5 if audio starts five seconds after the session, or −5 for five seconds earlier.'));
  offsetGroup.hidden = true;
  audioFile.onchange = () => { offsetGroup.hidden = !audioFile.files.length; };
  const epoch = input('start-ms', 'Session start in epoch milliseconds', 't0_epoch_ms from manifest.json');
  epoch.inputMode = 'numeric';
  const startTime = field('Session start in epoch milliseconds', epoch);
  startTime.hidden = true;
  interactions.onchange = () => { startTime.hidden = !interactions.files.length; };
  const save = button('save-session', record ? 'Save session' : 'Import session', 'btn primary', submit);
  const controls = el('div', 'form-actions row');
  const instructions = 'Get permission to record. When the timer starts, say “session start” aloud. Keep this tab open until you save.';
  const hint = el('p', 'small', instructions);
  const format = record && screenFormat();
  const share = control('input', 'record-screen', 'Record a tab or window');
  share.type = 'checkbox';
  const screenOption = format ? el('label', 'screen-option', el('span', 'row between', 'Record a tab or window',
    el('span', 'switch', share, el('span'))),
    el('p', 'small', 'Only share with permission. Everything visible is saved locally, up to 512 MiB. No system audio.')) :
    el('p', 'small', 'This browser supports audio only. Use a browser with screen sharing to record a tab or window.');
  if (record) {
    media.append(hint, screenOption);
    controls.append(button('start-recording', 'Start recording', 'btn record', begin, icon('mic'), 'Start recording'));
  } else {
    const advanced = el('details', 'optional', el('summary', '', 'Transcript, interactions and screen recording'),
      el('p', 'small', 'Use Testimony JSONL files with or without audio. Speech times are relative to the session start.'),
      fileField('Transcript', transcript), fileField('Interactions', interactions), startTime,
      fileField('Screen recording', videoFile),
      el('p', 'small', 'Choose a WebM or MP4 from the session start, up to 512 MiB. Include the microphone audio above.'), offsetGroup);
    advanced.firstChild.dataset.testid = 'add-evidence';
    media.append(fileField('Audio file', audioFile), el('p', 'small', 'Choose a file your browser can play, up to 256 MiB and two hours.'), advanced);
    controls.append(save);
  }
  dialog.append(el('div', 'form-pair', field('Application', app), field('Participant ID', participant)),
    field('Tasks', tasks), media, el('div', 'form-footer', message, controls));
  dialog.showModal();
  const guard = e => {
    if (busy || recorder || savingMedia || audio || downloads.size) { e.preventDefault(); e.returnValue = ''; }
  };
  window.addEventListener('beforeunload', guard);
  dialog.addEventListener('close', () => {
    window.removeEventListener('beforeunload', guard);
    clearDownloads();
    release();
  });

  function clearDownloads() {
    for (const url of downloads.values()) URL.revokeObjectURL(url);
    downloads.clear();
    recovery.remove();
  }

  function offerDownload(id, label, file, name) {
    if (downloads.has(id)) return;
    if (!downloads.size) {
      timestamp.textContent = String(started);
      message.after(recovery);
    }
    const link = control('a', id, label, 'text-btn');
    link.download = name;
    link.href = URL.createObjectURL(file);
    link.textContent = label;
    downloads.set(id, link.href);
    controls.prepend(link);
  }

  function release() {
    recorder?.disconnect();
    recorder = null;
    stream?.getTracks().forEach(track => track.stop());
    display?.getTracks().forEach(track => track.stop());
    context?.close();
    display = stream = context = null;
  }

  async function begin(event) {
    const trigger = event.currentTarget;
    if (downloads.size) {
      if (!confirm('Discard this unsaved video and start again? Download it first if you need a copy.')) return;
      clearDownloads();
      controls.replaceChildren(trigger);
    }
    trigger.disabled = share.disabled = true;
    message.textContent = '';
    let failure = 'Could not start the microphone. Check browser permissions or import a recording instead.';
    try {
      if (!navigator.mediaDevices?.getUserMedia || !window.AudioWorkletNode) throw Error();
      context = new AudioContext();
      if (format && share.checked) {
        const micFailure = failure;
        failure = 'Could not share the screen. Choose one tab or window in a supported browser or turn off sharing to record audio only.';
        display = await shareWindow();
        if (!dialog.open || dialog.inert) { release(); return; }
        failure = micFailure;
      }
      await context.resume();
      await context.audioWorklet.addModule('/mic.js');
      if (!dialog.open || dialog.inert) return;
      const tracks = await navigator.mediaDevices.getUserMedia({audio: {channelCount: 1}});
      if (!dialog.open || dialog.inert) { tracks.getTracks().forEach(t => t.stop()); return; }
      stream = tracks;
      // A resumed context can remain at time zero while the device starts.
      // Wait for an advancing clock before starting the session and video.
      hint.textContent = 'Preparing the microphone…';
      const initial = context.currentTime;
      const limit = performance.now() + 3000;
      while (context.currentTime <= initial) {
        if (performance.now() >= limit) throw Error();
        await new Promise(resolve => setTimeout(resolve, 12));
        if (!dialog.open || dialog.inert) { release(); return; }
      }
      if (stream.getAudioTracks()[0]?.readyState !== 'live') throw Error();
      const source = context.createMediaStreamSource(stream);
      recorder = new AudioWorkletNode(context, 'testimony-recorder', {channelCount: 1, channelCountMode: 'explicit'});
      const timer = el('strong', 'timer', '00:00');
      const level = el('meter');
      level.setAttribute('aria-label', 'Microphone level');
      const progress = el('div', 'record-status row', el('span', 'live'), timer, level);
      media.prepend(progress);
      const stopButton = button('stop-recording', 'Stop recording', 'btn record', () => stop(), icon('stop'), 'Stop recording');
      controls.replaceChildren(stopButton);
      const chunks = [];
      let bytes = 0;
      let done;
      const flushed = new Promise(resolve => { done = resolve; });
      recorder.port.onmessage = ({data: block}) => {
        if (bytes + block.data.byteLength <= maxSamples * 2) {
          chunks.push(block.data);
          bytes += block.data.byteLength;
        }
        timer.textContent = clock(bytes / rate / 2);
        level.value = Math.sqrt(block.peak);
        if (block.done) done(true);
        else if (bytes >= maxSamples * 2) stop('The two-hour recording limit was reached.');
      };
      stream.getAudioTracks()[0].onended = () => stop('Microphone disconnected.');
      recorder.onprocessorerror = () => stop('Audio processing stopped unexpectedly.');
      context.onstatechange = () => {
        if (context && context.state !== 'running') stop('The recording was interrupted.');
      };
      source.connect(recorder).connect(context.destination);
      failure = 'Could not record the screen. Choose a tab or window again or record audio only.';
      const endVideo = display && startVideo(display, format, stop);
      started = Date.now();
      hint.textContent = display ? 'Recording the shared view and microphone. Stopping either ends both recordings.' :
        'Recording your microphone. Keep this tab open until you save.';
      screenOption.hidden = true;
      stopButton.focus();

      async function stop(reason) {
        if (stopButton.disabled) return;
        stopButton.disabled = savingMedia = true;
        const movie = endVideo?.();
        stopButton.textContent = 'Finishing…';
        const timeout = setTimeout(() => done(false), 1000);
        recorder.port.postMessage('stop');
        const complete = await flushed;
        clearTimeout(timeout);
        recorder.port.onmessage = null;
        if (!complete) reason = 'The microphone stopped responding. The end of the recording may be incomplete.';
        release();
        progress.firstChild.remove();
        level.remove();
        audio = bytes ? new Blob(chunks) : null;
        const result = await movie;
        savingMedia = false;
        video = result?.video;
        message.textContent = audio ? reason || '' : 'No audio was captured. Check your microphone and try again.';
        if (audio) {
          controls.replaceChildren(save);
          const advanced = el('details', 'optional', el('summary', '', 'Add recorded actions'),
            el('p', 'small', 'Choose a Testimony interaction log from the same session to show clicks alongside speech. Video alone does not identify clicks.'),
            fileField('Interactions', interactions));
          advanced.firstChild.dataset.testid = 'add-recorded-actions';
          media.append(advanced);
        } else {
          trigger.disabled = share.disabled = screenOption.hidden = false;
          controls.replaceChildren(trigger);
          progress.remove();
        }
        if (result && (!audio || !video.size || result.failed || video.size > maxVideo)) {
          if (video.size) offerDownload('rescue-video', 'Download video', video, recordingName(video));
          if (audio) {
            save.textContent = 'Save without video';
            save.setAttribute('aria-label', save.textContent);
          }
          video = null;
        }
        if (audio && result && !video) {
          hint.textContent = result.video.size ?
            'Download the video before saving. It may be incomplete and will not be saved with the audio.' :
            'Audio is ready. No video was captured.';
        } else {
          hint.textContent = audio ? (video ? 'Video and audio are ready.' : 'Audio is ready.') + ' Save to your local library.' : instructions;
        }
        controls.firstChild.focus();
      }
    } catch {
      release();
      if (!dialog.open || dialog.inert) return;
      controls.replaceChildren(trigger);
      media.querySelector('.record-status')?.remove();
      message.textContent = failure;
      hint.textContent = instructions;
      trigger.disabled = share.disabled = false;
      trigger.focus();
    }
  }

  async function submit() {
    if (busy) return;
    if (!video && downloads.has('rescue-video') &&
      !confirm('Save without video and discard the unsaved clip? Download the video first if you need a copy.')) return;
    message.textContent = '';
    busy = save.disabled = true;
    // Edits made after this snapshot would disappear when the dialog closes.
    const fields = dialog.querySelectorAll('input, textarea, .attachment button');
    for (const field of fields) field.disabled = true;
    const label = save.textContent;
    save.textContent = 'Saving…';
    try {
      checkEvidenceSize(interactions.files[0], 'The interaction log');
      if (!record) checkEvidenceSize(transcript.files[0], 'The transcript');
      const files = new FormData();
      const meta = {app: app.value, participant: participant.value,
        tasks: tasks.value.split('\n').map(t => t.trim()).filter(Boolean), t0_epoch_ms: started};
      if (record) {
        files.append('audio', audio, 'speech.pcm');
        if (video) files.append('video', video, recordingName(video));
        if (interactions.files.length) files.append('interactions', interactions.files[0]);
      } else {
        if (videoFile.files.length) {
          if (!audioFile.files.length) throw Error('Include the microphone audio with the screen recording.');
          const file = videoFile.files[0];
          if (!file.size || file.size > maxVideo) throw Error('Choose a nonempty screen recording up to 512 MiB.');
          files.append('video', file);
        }
        if (!audioFile.files.length && !transcript.files.length && !interactions.files.length) {
          throw Error('Choose audio, a transcript or an interaction log.');
        }
        if (interactions.files.length) {
          meta.t0_epoch_ms = Number(epoch.value);
          if (!Number.isSafeInteger(meta.t0_epoch_ms) || meta.t0_epoch_ms < 1 || meta.t0_epoch_ms > 253402300799999) {
            throw Error('Enter the original start time from manifest.json to align the interactions.');
          }
          files.append('interactions', interactions.files[0]);
        }
        if (transcript.files.length) files.append('transcript', transcript.files[0]);
        if (audioFile.files.length) {
          if (!offset.validity.valid || Math.abs(offset.valueAsNumber) > 1e9) {
            throw Error('Enter an audio offset in seconds, between −1,000,000,000 and 1,000,000,000.');
          }
          if (offset.value) meta.offset_seconds = offset.valueAsNumber;
          save.textContent = 'Decoding…';
          files.append('audio', await decode(audioFile.files[0]), 'speech.pcm');
          save.textContent = 'Saving…';
        }
      }
      files.append('meta', JSON.stringify(meta));
      const result = await api('sessions', {method: 'POST', body: files});
      audio = video = null;
      await closeModal(dialog);
      await created(result);
    } catch (error) {
      message.textContent = error.message;
      if (record && audio) {
        message.textContent += ' Download a copy before leaving this tab.';
        if (video) offerDownload('rescue-video', 'Download video', video, recordingName(video));
        if (!downloads.has('rescue-recording')) {
          const backup = new Blob([wavHeader(audio.size), audio], {type: 'audio/wav'});
          offerDownload('rescue-recording', 'Download WAV', backup, 'recording.wav');
        }
      }
    } finally {
      for (const field of fields) field.disabled = field === share;
      busy = save.disabled = false;
      save.textContent = label;
      if (dialog.open) {
        controls.firstChild.focus();
        if (downloads.size) controls.scrollIntoView({block: 'end'});
        else message.scrollIntoView({block: 'nearest'});
      }
    }
  }
}
