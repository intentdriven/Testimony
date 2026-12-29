// A live MediaRecorder stream may have neither duration nor a seek index.
// Only handle its single-track, millisecond WebM layout. Existing recordings,
// imports and frame payloads are never rewritten.
const segment = 0x18538067;
const info = 0x1549a966;
const cluster = 0x1f43b675;

// Read one EBML variable-length integer. Element IDs keep the marker bit.
// All ones in a size field denotes an open-ended segment or cluster.
function vint(bytes, id) {
  const first = bytes.data[bytes.i++];
  const length = Math.clz32(first) - 23;
  if (length > (id ? 4 : 8)) throw Error();
  const mask = 0xff >> length;
  let n = id ? first : first & mask;
  let unknown = !id && n === mask;
  for (let i = 1; i < length; i++) {
    const b = bytes.data[bytes.i++];
    n = n * 256 + b;
    unknown = unknown && b === 255;
  }
  return unknown ? Infinity : n;
}

function uint(bytes, size) {
  if (size < 1 || size > 8) throw Error();
  let n = 0;
  for (let i = 0; i < size; i++) n = n * 256 + bytes.data[bytes.i++];
  if (!Number.isSafeInteger(n)) throw Error();
  return n;
}

function seekTable(points, base) {
  // Use fixed-width offsets so the inserted table's length is known up front.
  const table = new Uint8Array(8 + points.length * 19);
  const view = new DataView(table.buffer);
  view.setUint32(0, 0x1c53bb6b); // Cues
  view.setUint32(4, 0x10000000 + table.length - 8);
  for (const [i, point] of points.entries()) {
    const at = 8 + i * 19;
    table.set([0xbb, 0x91, 0xb3, 0x84], at); // CuePoint, CueTime
    view.setUint32(at + 4, point.time);
    table.set([0xb7, 0x89, 0xf7, 0x81, 1, 0xf1, 0x84], at + 8); // Track 1, CueClusterPosition
    view.setUint32(at + 15, point.at - base + table.length);
  }
  return table;
}

export async function indexRecording(blob, elapsed) {
  // Skip blocks by length. Bound both the read window and the index, even
  // for a two-hour recording. A different muxer layout keeps the raw blob.
  const bytes = {data: new Uint8Array()};
  const points = [];
  let base, metadata, duration, first, group, block;
  let start = 0, at = 0, count = 0;
  try {
    while (at < blob.size) {
      if (++count > 500000 || points.length > 65535) return blob;
      if (at + 20 > start + bytes.data.length) {
        start = at;
        bytes.data = new Uint8Array(await blob.slice(at, at + 256 * 1024).arrayBuffer());
      }
      bytes.i = at - start;
      const id = vint(bytes, true);
      const size = vint(bytes, false);
      const data = start + bytes.i;
      const end = data + size;
      if (data > blob.size || !(size >= 0) || (block && end > block.end)) return blob;
      if (id === segment && !base && size === Infinity) {
        base = data;
        at = data;
        continue;
      }
      if (id === cluster && metadata && metadata.end <= at) {
        first ??= at;
        group = {at};
        at = data;
        continue;
      }
      if (end > blob.size) return blob;
      if (id === info && base && !metadata && size <= 65536) {
        metadata = {at, data, end};
        at = data;
        continue;
      }
      if (metadata && at < metadata.end) {
        if (end > metadata.end) return blob;
        if (id === 0x2ad7b1 && uint(bytes, size) !== 1000000) return blob;
        if (id === 0x4489) {
          if (size !== 8 || uint(bytes, size) !== 0) return blob;
          duration = data;
        }
      } else if (id === 0xe7 && group) {
        group.time = uint(bytes, size);
      } else if (id === 0xa0 && group && !group.started && !block && size) {
        // BlockGroup can carry an alpha channel alongside its encoded frame.
        // The absence of ReferenceBlock marks a keyframe in this format.
        block = {end};
        at = data;
        continue;
      } else if (block && id === 0xfb) {
        block.reference = true;
      } else if (group && !group.started && id === (block ? 0xa1 : 0xa3)) {
        if (size < 4 || uint(bytes, 1) !== 0x81 || group.time === undefined) return blob;
        group.started = true;
        const relative = uint(bytes, 2);
        if (relative >= 0x8000 || group.time + relative > 0xffffffff) return blob;
        const point = {at: group.at, time: group.time + relative};
        if (block) block.point = point;
        else if (uint(bytes, 1) & 0x80) points.push(point);
      } else if (id === 0x1c53bb6b || (id === 0x114d9b74 && size) || id === 0xbf) {
        return blob; // Already indexed, uses absolute offsets, or includes a checksum.
      }
      if (block && end === block.end) {
        if (!block.point) return blob;
        if (!block.reference) points.push(block.point);
        block = null;
      }
      at = end;
    }
    if (!points.length || points[0].at !== first) return blob;
    const value = new DataView(new ArrayBuffer(8));
    value.setFloat64(0, Math.max(elapsed, points.at(-1).time + 1));
    const parts = [];
    if (duration) {
      parts.push(blob.slice(0, duration), value, blob.slice(duration + 8, first));
    } else {
      const {at, data, end} = metadata;
      const header = new DataView(new ArrayBuffer(8));
      header.setUint32(0, info);
      header.setUint32(4, 0x10000000 + end - data + 11);
      parts.push(blob.slice(0, at), header, blob.slice(data, end), new Uint8Array([0x44, 0x89, 0x88]), value, blob.slice(end, first));
      base -= 8 + 11 - (data - at);
    }
    return new Blob([...parts, seekTable(points, base), blob.slice(first)], {type: blob.type});
  } catch {
    return blob;
  }
}
