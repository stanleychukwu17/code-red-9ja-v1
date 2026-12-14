export type ExtractedMediaMetadata = {
  captured_at?: string;
  device_model?: string;
  make?: string;
  model?: string;
  software?: string;
  mime_type?: string;
  file_name?: string;
  size_bytes?: number;
  width?: number;
  height?: number;
  duration_seconds?: number;
  latitude?: number;
  longitude?: number;
  file_last_modified?: string;
  date_time_original?: string;
  offset_time_original?: string;
};

// Combines phone brand and model into one clean name (like "Samsung Galaxy S23")
function buildDeviceModel(make?: string, model?: string): string | undefined {
  const mk = make?.trim() || "";
  const md = model?.trim() || "";
  if (mk && md) {
    return md.toLowerCase().startsWith(mk.toLowerCase()) ? md.slice(0, 150) : `${mk} ${md}`.slice(0, 150);
  }
  return (md || mk || undefined)?.slice(0, 150);
}

// Turns an EXIF date string like "2027:02:25 14:30:00" into a standard ISO timestamp
function parseExifTimestamp(raw?: string, offset?: string): string | undefined {
  if (!raw) return undefined;
  const trimmed = raw.trim();
  const match = /^(\d{4}):(\d{2}):(\d{2})[ T](\d{2}):(\d{2}):(\d{2})$/.exec(trimmed);
  if (!match) return undefined;
  const [, y, m, d, hh, mm, ss] = match;
  const tz = offset && /^[+-]\d{2}:\d{2}$/.test(offset.trim()) ? offset.trim() : "+01:00";
  const parsed = new Date(`${y}-${m}-${d}T${hh}:${mm}:${ss}${tz}`);
  return Number.isNaN(parsed.getTime()) ? undefined : parsed.toISOString();
}

// Reads plain text bytes from a binary buffer
function readAscii(view: DataView, start: number, len: number): string {
  let out = "";
  const end = Math.min(view.byteLength, start + len);
  for (let i = start; i < end; i++) {
    const code = view.getUint8(i);
    if (code === 0) break;
    if (code >= 0x20 && code < 0x7f) out += String.fromCharCode(code);
  }
  return out.trim();
}

// Reads a text tag (like phone brand or date) from an EXIF entry
function readExifAscii(view: DataView, tiffStart: number, type: number, count: number, valueOffsetBytes: number, entryOffset: number): string | undefined {
  if (type !== 2 || count === 0 || count > 512) return undefined;
  const start = count <= 4 ? entryOffset + 8 : tiffStart + valueOffsetBytes;
  if (start < tiffStart || start + count > view.byteLength) return undefined;
  const str = readAscii(view, start, count);
  return str || undefined;
}

// Reads 3 fraction numbers (degrees, minutes, seconds) used for GPS coordinates
function readExifRationals(view: DataView, tiffStart: number, type: number, count: number, valueOffsetBytes: number, littleEndian: boolean): number[] | undefined {
  if ((type !== 5 && type !== 10) || count !== 3) return undefined;
  const off = tiffStart + valueOffsetBytes;
  if (off < tiffStart || off + 24 > view.byteLength) return undefined;
  const vals: number[] = [];
  for (let i = 0; i < 3; i++) {
    const num = view.getUint32(off + i * 8, littleEndian);
    const den = view.getUint32(off + i * 8 + 4, littleEndian);
    if (den === 0) return undefined;
    vals.push(num / den);
  }
  return vals;
}

// Converts GPS degrees/minutes/seconds into a normal decimal number (e.g. 9.0765)
function dmsToDecimal(dms?: number[], ref?: string): number | undefined {
  if (!dms || dms.length !== 3) return undefined;
  let dec = dms[0] + dms[1] / 60 + dms[2] / 3600;
  if (!Number.isFinite(dec)) return undefined;
  const r = ref?.trim().toUpperCase();
  if (r === "S" || r === "W") dec = -dec;
  return Math.round(dec * 1e6) / 1e6;
}

// Reads hidden camera, date, and GPS info from the header of a JPEG photo
function parseJpegExifFromBuffer(buffer: ArrayBuffer, meta: ExtractedMediaMetadata): void {
  const view = new DataView(buffer);
  // Check if file starts with JPEG magic bytes (0xFFD8)
  if (view.byteLength < 4 || view.getUint16(0, false) !== 0xffd8) return;

  let offset = 2;
  while (offset + 4 <= view.byteLength) {
    if (view.getUint8(offset) !== 0xff) break;
    while (offset < view.byteLength && view.getUint8(offset) === 0xff) offset++;
    if (offset >= view.byteLength) break;

    const marker = view.getUint8(offset);
    offset++;
    if (marker === 0xda || marker === 0xd9) break;
    if (offset + 2 > view.byteLength) break;

    const segLen = view.getUint16(offset, false);
    if (segLen < 2 || offset + segLen > view.byteLength) break;

    // Look for the APP1 "Exif" section
    if (marker === 0xe1 && segLen >= 8 && readAscii(view, offset + 2, 4) === "Exif") {
      const tiffStart = offset + 8;
      if (tiffStart + 8 > view.byteLength) return;

      // Check byte order ("II" = little-endian, "MM" = big-endian)
      const endianTag = readAscii(view, tiffStart, 2);
      const littleEndian = endianTag === "II";
      if (!littleEndian && endianTag !== "MM") return;
      if (view.getUint16(tiffStart + 2, littleEndian) !== 42) return;

      const ifd0Offset = view.getUint32(tiffStart + 4, littleEndian);
      let exifIfdOffset = 0;
      let gpsIfdOffset = 0;
      let fallbackDate: string | undefined;

      // Helper to loop over all tag entries in one EXIF table
      const walkIfd = (
        relOffset: number,
        cb: (tag: number, type: number, count: number, valOrOff: number, entryOff: number) => void,
      ) => {
        const abs = tiffStart + relOffset;
        if (relOffset <= 0 || abs + 2 > view.byteLength) return;
        const count = view.getUint16(abs, littleEndian);
        for (let i = 0; i < count; i++) {
          const entryOff = abs + 2 + i * 12;
          if (entryOff + 12 > view.byteLength) break;
          cb(
            view.getUint16(entryOff, littleEndian),
            view.getUint16(entryOff + 2, littleEndian),
            view.getUint32(entryOff + 4, littleEndian),
            view.getUint32(entryOff + 8, littleEndian),
            entryOff,
          );
        }
      };

      // Read basic phone info (brand, model, software) and pointers to date/GPS tables
      walkIfd(ifd0Offset, (tag, type, count, valOrOff, entryOff) => {
        if (tag === 0x010f) meta.make = readExifAscii(view, tiffStart, type, count, valOrOff, entryOff);
        else if (tag === 0x0110) meta.model = readExifAscii(view, tiffStart, type, count, valOrOff, entryOff);
        else if (tag === 0x0131) meta.software = readExifAscii(view, tiffStart, type, count, valOrOff, entryOff);
        else if (tag === 0x0132) fallbackDate = readExifAscii(view, tiffStart, type, count, valOrOff, entryOff);
        else if (tag === 0x8769) exifIfdOffset = valOrOff;
        else if (tag === 0x8825) gpsIfdOffset = valOrOff;
      });

      // Read the exact time the photo was taken
      if (exifIfdOffset > 0) {
        let digitized: string | undefined;
        walkIfd(exifIfdOffset, (tag, type, count, valOrOff, entryOff) => {
          if (tag === 0x9003) meta.date_time_original = readExifAscii(view, tiffStart, type, count, valOrOff, entryOff);
          else if (tag === 0x9004) digitized = readExifAscii(view, tiffStart, type, count, valOrOff, entryOff);
          else if (tag === 0x9011) meta.offset_time_original = readExifAscii(view, tiffStart, type, count, valOrOff, entryOff);
        });
        if (!meta.date_time_original && digitized) meta.date_time_original = digitized;
      }
      if (!meta.date_time_original && fallbackDate) meta.date_time_original = fallbackDate;

      // Read GPS latitude and longitude if the camera saved them
      if (gpsIfdOffset > 0) {
        let latRef: string | undefined;
        let lonRef: string | undefined;
        let latVals: number[] | undefined;
        let lonVals: number[] | undefined;
        walkIfd(gpsIfdOffset, (tag, type, count, valOrOff, entryOff) => {
          if (tag === 0x0001) latRef = readExifAscii(view, tiffStart, type, count, valOrOff, entryOff);
          else if (tag === 0x0002) latVals = readExifRationals(view, tiffStart, type, count, valOrOff, littleEndian);
          else if (tag === 0x0003) lonRef = readExifAscii(view, tiffStart, type, count, valOrOff, entryOff);
          else if (tag === 0x0004) lonVals = readExifRationals(view, tiffStart, type, count, valOrOff, littleEndian);
        });
        meta.latitude = dmsToDecimal(latVals, latRef);
        meta.longitude = dmsToDecimal(lonVals, lonRef);
      }

      meta.device_model = buildDeviceModel(meta.make, meta.model);
      meta.captured_at = parseExifTimestamp(meta.date_time_original, meta.offset_time_original);
      return;
    }

    offset += segLen;
  }
}

// Gets the photo's width and height in pixels
async function readImageDimensions(file: File): Promise<{ width?: number; height?: number }> {
  if (typeof window === "undefined") return {};
  try {
    if (typeof createImageBitmap === "function") {
      const bitmap = await createImageBitmap(file);
      const dims = { width: bitmap.width, height: bitmap.height };
      bitmap.close();
      return dims;
    }
  } catch {
    // Fall back to HTMLImageElement below
  }
  return new Promise((resolve) => {
    const url = URL.createObjectURL(file);
    const img = new Image();
    img.onload = () => {
      URL.revokeObjectURL(url);
      resolve({ width: img.naturalWidth, height: img.naturalHeight });
    };
    img.onerror = () => {
      URL.revokeObjectURL(url);
      resolve({});
    };
    img.src = url;
  });
}

// Splits a video GPS string like "+09.0765+007.3986/" into latitude and longitude
function parseIso6709Coordinates(raw: string): { latitude?: number; longitude?: number } {
  const match = /^([+-]\d+(?:\.\d+)?)([+-]\d+(?:\.\d+)?)/.exec(raw.trim());
  if (!match) return {};
  const lat = Number(match[1]);
  const lon = Number(match[2]);
  if (!Number.isFinite(lat) || !Number.isFinite(lon)) return {};
  return {
    latitude: Math.round(lat * 1e6) / 1e6,
    longitude: Math.round(lon * 1e6) / 1e6,
  };
}

// Reads creation time, GPS, and phone info from MP4/MOV video header bytes
function parseMp4Atoms(buffer: ArrayBuffer, meta: ExtractedMediaMetadata): void {
  const bytes = new Uint8Array(buffer);
  const view = new DataView(buffer);

  // Searches the video bytes for a 4-letter atom tag like "mvhd"
  const findTagBytes = (tag: string, startFrom = 0): number => {
    const target = [tag.charCodeAt(0), tag.charCodeAt(1), tag.charCodeAt(2), tag.charCodeAt(3)];
    outer: for (let i = startFrom; i <= bytes.length - 4; i++) {
      for (let j = 0; j < 4; j++) {
        if (bytes[i + j] !== target[j]) continue outer;
      }
      return i;
    }
    return -1;
  };

  // Get the video recording time (stored in seconds since 1904)
  const mvhdTagIdx = findTagBytes("mvhd");
  if (mvhdTagIdx >= 4 && mvhdTagIdx + 16 <= view.byteLength) {
    const version = view.getUint8(mvhdTagIdx + 4);
    let macSeconds = 0;
    if (version === 0 && mvhdTagIdx + 12 <= view.byteLength) {
      macSeconds = view.getUint32(mvhdTagIdx + 8, false);
    } else if (version === 1 && mvhdTagIdx + 16 <= view.byteLength) {
      macSeconds = Number(view.getBigUint64(mvhdTagIdx + 8, false));
    }
    const MAC_TO_UNIX_EPOCH_SEC = 2082844800;
    const unixSec = macSeconds - MAC_TO_UNIX_EPOCH_SEC;
    if (unixSec > 946684800 && unixSec < 4102444800) {
      meta.captured_at = new Date(unixSec * 1000).toISOString();
    }
  }

  // Look for the GPS location tag (©xyz)
  for (let i = 0; i <= bytes.length - 16; i++) {
    if (bytes[i] === 0xa9 && bytes[i + 1] === 0x78 && bytes[i + 2] === 0x79 && bytes[i + 3] === 0x7a) {
      const strLen = view.getUint16(i + 4, false);
      if (strLen > 4 && strLen < 64 && i + 8 + strLen <= bytes.length) {
        const coords = parseIso6709Coordinates(readAscii(view, i + 8, strLen));
        if (coords.latitude !== undefined) meta.latitude = coords.latitude;
        if (coords.longitude !== undefined) meta.longitude = coords.longitude;
      }
      break;
    }
  }

  // Look for phone brand, model, and software tags (©mak, ©mod, ©swr)
  const readQtAtomString = (c1: number, c2: number, c3: number): string | undefined => {
    for (let i = 0; i <= bytes.length - 16; i++) {
      if (bytes[i] === 0xa9 && bytes[i + 1] === c1 && bytes[i + 2] === c2 && bytes[i + 3] === c3) {
        // Handle both QuickTime text atom and iTunes 'data' sub-atom
        const nextFour = readAscii(view, i + 8, 4);
        if (nextFour === "data" && i + 20 <= bytes.length) {
          const dataAtomLen = view.getUint32(i + 4, false);
          const payloadLen = Math.min(256, Math.max(0, dataAtomLen - 16));
          const val = readAscii(view, i + 20, payloadLen);
          if (val) return val;
        } else {
          const strLen = view.getUint16(i + 4, false);
          if (strLen > 0 && strLen < 256 && i + 8 + strLen <= bytes.length) {
            const val = readAscii(view, i + 8, strLen);
            if (val) return val;
          }
        }
      }
    }
    return undefined;
  };

  meta.make = meta.make || readQtAtomString(0x6d, 0x61, 0x6b);
  meta.model = meta.model || readQtAtomString(0x6d, 0x6f, 0x64);
  meta.software = meta.software || readQtAtomString(0x73, 0x77, 0x72);
  meta.device_model = buildDeviceModel(meta.make, meta.model);
}

// Uses a hidden <video> tag to read video width, height, and length in seconds
function readVideoElementInfo(file: File): Promise<{ width?: number; height?: number; duration_seconds?: number }> {
  if (typeof document === "undefined") return Promise.resolve({});
  return new Promise((resolve) => {
    const url = URL.createObjectURL(file);
    const video = document.createElement("video");
    video.preload = "metadata";

    // Stop waiting if the browser takes more than 3 seconds
    const timer = window.setTimeout(() => {
      URL.revokeObjectURL(url);
      resolve({});
    }, 3000);

    video.onloadedmetadata = () => {
      window.clearTimeout(timer);
      URL.revokeObjectURL(url);
      resolve({
        width: video.videoWidth || undefined,
        height: video.videoHeight || undefined,
        duration_seconds: Number.isFinite(video.duration) ? Math.round(video.duration * 100) / 100 : undefined,
      });
    };
    video.onerror = () => {
      window.clearTimeout(timer);
      URL.revokeObjectURL(url);
      resolve({});
    };
    video.src = url;
  });
}

/**
 * Extracts EXIF, GPS, dimensions, and file timestamps from the raw image File before WebP compression strips EXIF.
 */
export async function extractImageMetadata(file: File): Promise<ExtractedMediaMetadata> {
  const meta: ExtractedMediaMetadata = {
    file_name: file.name,
    mime_type: file.type || undefined,
    size_bytes: file.size,
    file_last_modified: file.lastModified ? new Date(file.lastModified).toISOString() : undefined,
  };

  try {
    const headerBuf = await file.slice(0, 262144).arrayBuffer();
    parseJpegExifFromBuffer(headerBuf, meta);
  } catch {
    // Keep base file metadata if EXIF parsing fails
  }

  try {
    const dims = await readImageDimensions(file);
    if (dims.width) meta.width = dims.width;
    if (dims.height) meta.height = dims.height;
  } catch {
    // Ignore dimension decode error
  }

  return meta;
}

/**
 * Extracts duration, resolution, and MP4/QuickTime creation/device/GPS atoms from the raw video File.
 */
export async function extractVideoMetadata(file: File): Promise<ExtractedMediaMetadata> {
  const meta: ExtractedMediaMetadata = {
    file_name: file.name,
    mime_type: file.type || undefined,
    size_bytes: file.size,
    file_last_modified: file.lastModified ? new Date(file.lastModified).toISOString() : undefined,
  };

  const CHUNK_SIZE = 524288;
  try {
    const headBuf = await file.slice(0, Math.min(file.size, CHUNK_SIZE)).arrayBuffer();
    parseMp4Atoms(headBuf, meta);

    // Camera MP4/MOV recordings frequently place the moov atom at the end of the file.
    if ((!meta.captured_at || !meta.device_model) && file.size > CHUNK_SIZE) {
      const tailStart = Math.max(0, file.size - CHUNK_SIZE);
      const tailBuf = await file.slice(tailStart, file.size).arrayBuffer();
      parseMp4Atoms(tailBuf, meta);
    }
  } catch {
    // Keep base file metadata if container parsing fails
  }

  try {
    const videoInfo = await readVideoElementInfo(file);
    if (videoInfo.width) meta.width = videoInfo.width;
    if (videoInfo.height) meta.height = videoInfo.height;
    if (videoInfo.duration_seconds !== undefined) meta.duration_seconds = videoInfo.duration_seconds;
  } catch {
    // Ignore video metadata load failure
  }

  return meta;
}
