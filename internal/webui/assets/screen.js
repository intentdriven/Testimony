import {indexRecording} from './webm.js';

export const maxVideo = 512 * 1024 * 1024;

export function screenFormat() {
  if (navigator.mediaDevices?.getDisplayMedia && window.MediaRecorder?.isTypeSupported) {
    return ['video/webm;codecs=vp8', 'video/webm', 'video/mp4'].find(type => MediaRecorder.isTypeSupported(type));
  }
}

export function recordingName(video) {
  return video.type.startsWith('video/mp4') ? 'screen.mp4' : 'screen.webm';
}

// Called directly from Start, while the user's activation is still live.
// The browser's picker hints are optional. Check what it actually returned.
export async function shareWindow() {
  const stream = await navigator.mediaDevices.getDisplayMedia({
    audio: false, video: {frameRate: {max: 30}, width: {max: 1920}},
    monitorTypeSurfaces: 'exclude', selfBrowserSurface: 'exclude', surfaceSwitching: 'exclude',
  });
  const track = stream.getVideoTracks()[0];
  if (!['browser', 'window'].includes(track?.getSettings().displaySurface) || stream.getTracks().length !== 1) {
    stream.getTracks().forEach(t => t.stop());
    throw Error('Choose one tab or window. If your browser cannot identify it, record audio only.');
  }
  return stream;
}

// Keep microphone PCM separate so the speech engine never needs a video decoder.
export function startVideo(stream, mimeType, stop) {
  const track = stream.getVideoTracks()[0];
  if (track.readyState !== 'live') throw Error();
  const recorder = new MediaRecorder(stream, {mimeType, videoBitsPerSecond: 2000000});
  const chunks = [];
  let bytes = 0, finished, failed = false;
  const stopped = new Promise(resolve => { finished = resolve; });
  recorder.ondataavailable = ({data}) => {
    if (!data.size) return;
    chunks.push(data);
    bytes += data.size;
    // Reserve space for the final chunk and WebM index.
    if (bytes >= maxVideo - 4 * 1024 * 1024) stop('The screen recording reached the size limit.');
  };
  track.onended = () => stop('Screen sharing ended.');
  recorder.onerror = () => {
    failed = true;
    stop('Screen recording was interrupted.');
  };
  recorder.onstop = () => {
    finished();
    stop('Screen recording ended.');
  };
  const start = performance.now();
  recorder.start(1000);
  return async () => {
    const elapsed = performance.now() - start;
    try {
      if (recorder.state !== 'inactive') recorder.stop();
    } catch {
      // Keep available chunks for recovery without blocking the microphone.
      failed = true;
      finished();
    } finally {
      track.stop();
    }
    const timeout = setTimeout(() => { failed = true; finished(); }, 3000);
    await stopped;
    clearTimeout(timeout);
    recorder.ondataavailable = recorder.onerror = recorder.onstop = track.onended = null;
    let video = new Blob(chunks, {type: mimeType.split(';')[0]});
    chunks.length = 0;
    if (video.type === 'video/webm' && !failed) video = await indexRecording(video, elapsed);
    return {video, failed};
  };
}
