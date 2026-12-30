// Downmixing happens in the audio graph. Integrate native-rate samples over
// each 16 kHz output period, carrying fractional frames across render blocks.
class Recorder extends AudioWorkletProcessor {
  constructor() {
    super();
    this.ratio = sampleRate / 16000;
    this.remaining = this.ratio;
    this.sum = 0;
    this.peak = 0;
    this.buffer = new DataView(new ArrayBuffer(3200));
    this.used = 0;
    this.port.onmessage = () => {
      this.stopped = true;
      this.flush(true);
    };
  }

  flush(done = false) {
    const data = this.buffer.buffer.slice(0, this.used);
    this.port.postMessage({data, peak: this.peak, done}, [data]);
    this.used = this.peak = 0;
  }

  process(inputs) {
    if (this.stopped) return false;
    const frames = inputs[0][0];
    if (!frames) return true;
    for (const frame of frames) {
      this.peak = Math.max(this.peak, Math.abs(frame));
      let width = 1;
      while (width >= this.remaining) {
        this.sum += this.remaining * frame;
        width -= this.remaining;
        const value = Math.round(this.sum * 32768 / this.ratio);
        this.buffer.setInt16(this.used, Math.max(-32768, Math.min(32767, value)), true);
        this.used += 2;
        if (this.used === this.buffer.byteLength) this.flush();
        this.remaining = this.ratio;
        this.sum = 0;
      }
      this.sum += width * frame;
      this.remaining -= width;
    }
    return true;
  }
}

registerProcessor('testimony-recorder', Recorder);
