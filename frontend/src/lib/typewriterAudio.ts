export type TypewriterProfile = "mechanical" | "vintage" | "soft";

export interface TypewriterConfig {
  enabled: boolean;
  profile: TypewriterProfile;
  volume: number; // 0..1
}

export type KeyKind = "key" | "space" | "backspace" | "enter" | "ignore";
export type PlayableKeyKind = Exclude<KeyKind, "ignore">;
export type NativeAudioPlayer = (
  kind: PlayableKeyKind,
  config: TypewriterConfig,
  keyToken?: string
) => void;

interface KeyVoice {
  strikeDelay: number;
  tapFreqScale: number;
  impactFreqScale: number;
  bodyFreqScale: number;
  combDelay: number;
  escapementDelay: number;
}

const KEY_GEOMETRY: Record<string, [number, number]> = {
  Backquote: [0, 4],
  Digit1: [0, 4], Digit2: [0, 3], Digit3: [0, 2], Digit4: [0, 1], Digit5: [0, 0],
  Digit6: [0, 0], Digit7: [0, 1], Digit8: [0, 2], Digit9: [0, 3], Digit0: [0, 4],
  Minus: [0, 4], Equal: [0, 4], IntlYen: [0, 4],
  KeyQ: [1, 4], KeyW: [1, 3], KeyE: [1, 2], KeyR: [1, 1], KeyT: [1, 0],
  KeyY: [1, 0], KeyU: [1, 1], KeyI: [1, 2], KeyO: [1, 3], KeyP: [1, 4],
  BracketLeft: [1, 4], BracketRight: [1, 4],
  KeyA: [2, 4], KeyS: [2, 3], KeyD: [2, 2], KeyF: [2, 1], KeyG: [2, 0],
  KeyH: [2, 0], KeyJ: [2, 1], KeyK: [2, 2], KeyL: [2, 3], Semicolon: [2, 4], Quote: [2, 4],
  Backslash: [2, 4],
  IntlBackslash: [3, 4],
  KeyZ: [3, 4], KeyX: [3, 3], KeyC: [3, 2], KeyV: [3, 1], KeyB: [3, 0],
  KeyN: [3, 0], KeyM: [3, 1], Comma: [3, 2], Period: [3, 3], Slash: [3, 4],
  IntlRo: [3, 4],
  Home: [0, 4],
  PageUp: [0, 4],
  End: [1, 4],
  PageDown: [1, 4],
  ArrowUp: [2, 3],
  ArrowLeft: [3, 3],
  ArrowDown: [3, 3],
  ArrowRight: [3, 4],
};

const CURSOR_NAV_KEYS = new Set([
  "ArrowUp",
  "ArrowDown",
  "ArrowLeft",
  "ArrowRight",
  "Home",
  "End",
  "PageUp",
  "PageDown",
]);

const TYPING_PUNCTUATION_CODES = new Set([
  "Backquote",
  "Minus",
  "Equal",
  "BracketLeft",
  "BracketRight",
  "Backslash",
  "Semicolon",
  "Quote",
  "Comma",
  "Period",
  "Slash",
  "IntlBackslash",
  "IntlRo",
  "IntlYen",
  "NumpadDecimal",
  "NumpadAdd",
  "NumpadSubtract",
  "NumpadMultiply",
  "NumpadDivide",
]);

const COMPOSITION_DEDUP_MS = 40;

function isTypingKeyCode(code?: string): boolean {
  if (!code) return false;
  return (
    code.startsWith("Key") ||
    code.startsWith("Digit") ||
    /^Numpad[0-9]$/.test(code) ||
    TYPING_PUNCTUATION_CODES.has(code)
  );
}

function fnv1a32(str: string): number {
  let h = 0x811c9dc5;
  for (let i = 0; i < str.length; i++) {
    h ^= str.charCodeAt(i);
    h = Math.imul(h, 0x01000193);
  }
  return h >>> 0;
}

function hashFloat(variant: number, salt: number): number {
  let x = (Math.imul(variant >>> 0, 0x9e3779b1) + Math.imul(salt >>> 0, 0x85ebca77) + 0x27d4eb2f) >>> 0;
  x ^= x >>> 16;
  x = Math.imul(x, 0x7feb352d) >>> 0;
  x ^= x >>> 15;
  x = Math.imul(x, 0x846ca68b) >>> 0;
  x ^= x >>> 16;
  return (x & 0xffff) / 32767.5 - 1.0;
}

function makeKeyVoice(row: number, edge: number, variant: number): KeyVoice {
  const r = Math.max(0, Math.min(3, row));
  const e = Math.max(0, Math.min(4, edge));
  const v = Math.max(0, Math.min(31, variant));
  const h1 = hashFloat(v, 1);
  const h2 = hashFloat(v, 2);
  const h3 = hashFloat(v, 3);
  const h4 = hashFloat(v, 4);
  const h6 = hashFloat(v, 6);
  return {
    strikeDelay: 0.0025 + e * 0.0004 + (3 - r) * 0.00018,
    tapFreqScale: 1.0 + 0.14 * h1 + (r - 1) * 0.035,
    impactFreqScale: 1.0 + 0.13 * h2 + (e - 2) * 0.025,
    bodyFreqScale: 1.0 + 0.12 * h3 - (e - 2) * 0.02,
    combDelay: 0.0004 + (h4 * 0.5 + 0.5) * 0.00038 + e * 0.000025,
    escapementDelay: 0.012 + e * 0.0005 + (h6 * 0.5 + 0.5) * 0.0035,
  };
}

export function encodeKeyToken(event: { key: string; code?: string }): string {
  const geom = event.code ? KEY_GEOMETRY[event.code] : undefined;
  const row = geom ? geom[0] : 2;
  const edge = geom ? geom[1] : 2;
  const seed = event.code || event.key.toLowerCase();
  const variant = fnv1a32(seed) % 32;
  return `${row}.${edge}.${variant}`;
}

function deriveKeyVoice(keyToken?: string): KeyVoice {
  if (keyToken) {
    const parts = keyToken.split(".");
    if (parts.length === 3) {
      const row = Number(parts[0]);
      const edge = Number(parts[1]);
      const variant = Number(parts[2]);
      if (
        Number.isInteger(row) &&
        Number.isInteger(edge) &&
        Number.isInteger(variant) &&
        row >= 0 && row <= 3 &&
        edge >= 0 && edge <= 4 &&
        variant >= 0 && variant <= 31
      ) {
        return makeKeyVoice(row, edge, variant);
      }
    }
  }
  return makeKeyVoice(
    Math.floor(Math.random() * 4),
    Math.floor(Math.random() * 5),
    Math.floor(Math.random() * 32)
  );
}

export function classifyKeyEvent(event: {
  key: string;
  code?: string;
  keyCode?: number;
  ctrlKey?: boolean;
  metaKey?: boolean;
  altKey?: boolean;
  getModifierState?: (key: string) => boolean;
}): KeyKind {
  if (
    event.key === "Backspace" ||
    event.key === "Delete" ||
    event.code === "Backspace" ||
    event.code === "Delete"
  ) {
    return "backspace";
  }

  if (
    CURSOR_NAV_KEYS.has(event.key) ||
    (event.code ? CURSOR_NAV_KEYS.has(event.code) : false)
  ) {
    return event.altKey ? "ignore" : "key";
  }

  const isAltGraph =
    typeof event.getModifierState === "function" && event.getModifierState("AltGraph");

  if (event.key === "Dead") {
    if (event.metaKey || (event.ctrlKey && !isAltGraph)) {
      return "ignore";
    }
    return "key";
  }

  if (event.metaKey || (!isAltGraph && (event.ctrlKey || event.altKey))) {
    return "ignore";
  }

  if (event.key === "Enter") return "enter";
  if (event.key === " ") return "space";
  if (event.key.length === 1) return "key";

  if (event.key === "Process" || event.key === "Unidentified" || event.keyCode === 229) {
    if (event.code === "Enter" || event.code === "NumpadEnter") return "enter";
    if (event.code === "Space") return "space";
    if (isTypingKeyCode(event.code)) return "key";
    if (!event.code && (event.key === "Process" || event.keyCode === 229)) return "key";
    return "ignore";
  }

  return "ignore";
}

class TypewriterAudioEngine {
  private ctx: AudioContext | null = null;
  private noiseBuffer: AudioBuffer | null = null;
  private lastKeyAt = 0;
  private lastKeyEventAt = -Infinity;
  private lastCompositionData = "";
  private nativePlayer: NativeAudioPlayer | null = null;
  private config: TypewriterConfig = {
    enabled: true,
    profile: "vintage",
    volume: 0.55,
  };

  setNativePlayer(player: NativeAudioPlayer | null): void {
    this.nativePlayer = player;
  }

  setConfig(next: Partial<TypewriterConfig>): void {
    this.config = { ...this.config, ...next };
  }

  getConfig(): TypewriterConfig {
    return { ...this.config };
  }

  private ensureContext(): AudioContext | null {
    if (typeof window === "undefined") return null;
    const AudioCtx =
      window.AudioContext ||
      (window as unknown as { webkitAudioContext?: typeof AudioContext })
        .webkitAudioContext;
    if (!AudioCtx) return null;

    if (!this.ctx) {
      this.ctx = new AudioCtx();
    }
    if (this.ctx.state === "suspended") {
      void this.ctx.resume();
    }
    if (!this.noiseBuffer && this.ctx) {
      const len = Math.floor(this.ctx.sampleRate * 0.26);
      const buf = this.ctx.createBuffer(1, len, this.ctx.sampleRate);
      const data = buf.getChannelData(0);
      for (let i = 0; i < len; i++) {
        data[i] = Math.random() * 2 - 1;
      }
      this.noiseBuffer = buf;
    }
    return this.ctx;
  }

  private jitter(spread = 0.07): number {
    return 1 + (Math.random() * 2 - 1) * spread;
  }

  private playNoiseBurst(
    ctx: AudioContext,
    start: number,
    duration: number,
    freq: number,
    q: number,
    gainPeak: number,
    attack = 0.0025
  ): void {
    if (!this.noiseBuffer) return;
    const src = ctx.createBufferSource();
    src.buffer = this.noiseBuffer;

    const filter = ctx.createBiquadFilter();
    filter.type = "bandpass";
    filter.frequency.setValueAtTime(Math.max(40, freq), start);
    filter.Q.setValueAtTime(q, start);

    const gain = ctx.createGain();
    gain.gain.setValueAtTime(0.0001, start);
    gain.gain.linearRampToValueAtTime(Math.max(0.0001, gainPeak), start + attack);
    gain.gain.exponentialRampToValueAtTime(0.0001, start + duration);

    src.connect(filter);
    filter.connect(gain);
    gain.connect(ctx.destination);

    src.start(start, Math.random() * 0.03, duration + 0.01);
  }

  private playNoiseSweep(
    ctx: AudioContext,
    start: number,
    duration: number,
    attack: number,
    freqStart: number,
    freqEnd: number,
    q: number,
    gainPeak: number,
    modHz = 0,
    modDepth = 0
  ): void {
    if (!this.noiseBuffer) return;
    const src = ctx.createBufferSource();
    src.buffer = this.noiseBuffer;

    const filter = ctx.createBiquadFilter();
    filter.type = "bandpass";
    filter.frequency.setValueAtTime(Math.max(40, freqStart), start);
    filter.frequency.exponentialRampToValueAtTime(Math.max(40, freqEnd), start + duration);
    filter.Q.setValueAtTime(q, start);

    const gain = ctx.createGain();
    gain.gain.setValueAtTime(0.0001, start);
    gain.gain.linearRampToValueAtTime(Math.max(0.0001, gainPeak), start + attack);
    gain.gain.exponentialRampToValueAtTime(0.0001, start + duration);

    src.connect(filter);
    filter.connect(gain);

    if (modHz > 0 && modDepth > 0) {
      const modGain = ctx.createGain();
      modGain.gain.setValueAtTime(1 - modDepth * 0.5, start);

      const lfo = ctx.createOscillator();
      lfo.type = "sine";
      lfo.frequency.setValueAtTime(modHz, start);

      const lfoDepth = ctx.createGain();
      lfoDepth.gain.setValueAtTime(modDepth * 0.5, start);

      lfo.connect(lfoDepth);
      lfoDepth.connect(modGain.gain);
      gain.connect(modGain);
      modGain.connect(ctx.destination);

      lfo.start(start);
      lfo.stop(start + duration + 0.02);
    } else {
      gain.connect(ctx.destination);
    }

    src.start(start, Math.random() * 0.03, duration + 0.01);
  }

  private playTone(
    ctx: AudioContext,
    type: OscillatorType,
    start: number,
    duration: number,
    freqStart: number,
    freqEnd: number,
    gainPeak: number
  ): void {
    const osc = ctx.createOscillator();
    osc.type = type;
    osc.frequency.setValueAtTime(freqStart, start);
    osc.frequency.exponentialRampToValueAtTime(Math.max(40, freqEnd), start + duration);

    const gain = ctx.createGain();
    gain.gain.setValueAtTime(0.0001, start);
    gain.gain.linearRampToValueAtTime(gainPeak, start + 0.002);
    gain.gain.exponentialRampToValueAtTime(0.0001, start + duration);

    osc.connect(gain);
    gain.connect(ctx.destination);

    osc.start(start);
    osc.stop(start + duration + 0.01);
  }

  private clampFreq(freq: number, sr: number): number {
    if (freq < 20) return 20;
    const maxFreq = sr * 0.45;
    return freq > maxFreq ? maxFreq : freq;
  }

  private pcmEnvelope(t: number, attack: number, dur: number, gainPeak: number): number {
    const floor = 0.0001;
    if (t < 0 || t >= dur) return 0;
    if (attack > 0 && t < attack) {
      return floor + (gainPeak - floor) * (t / attack);
    }
    const decayDur = dur - attack;
    if (decayDur <= 0) return gainPeak;
    const frac = Math.max(0, Math.min(1, (t - attack) / decayDur));
    if (gainPeak <= floor) return floor;
    return gainPeak * Math.pow(floor / gainPeak, frac);
  }

  private mixPcmBandpass(
    dst: Float32Array,
    sr: number,
    startSec: number,
    durSec: number,
    attackSec: number,
    freq: number,
    q: number,
    gainPeak: number
  ): void {
    if (durSec <= 0 || gainPeak <= 0 || q <= 0) return;
    const startIdx = Math.max(0, Math.round(startSec * sr));
    const endIdx = Math.min(dst.length, startIdx + Math.ceil((durSec + 0.01) * sr));
    if (startIdx >= dst.length) return;

    const f = this.clampFreq(freq, sr);
    const w0 = (2 * Math.PI * f) / sr;
    const alpha = Math.sin(w0) / (2 * q);
    const invA0 = 1 / (1 + alpha);
    const b0 = alpha * invA0;
    const b2 = -alpha * invA0;
    const a1 = -2 * Math.cos(w0) * invA0;
    const a2 = (1 - alpha) * invA0;

    let x1 = 0, x2 = 0, y1 = 0, y2 = 0;
    for (let i = startIdx; i < endIdx; i++) {
      const t = (i - startIdx) / sr;
      const x0 = Math.random() * 2 - 1;
      const y0 = b0 * x0 + b2 * x2 - a1 * y1 - a2 * y2;
      x2 = x1; x1 = x0; y2 = y1; y1 = y0;
      dst[i] += y0 * this.pcmEnvelope(t, attackSec, durSec, gainPeak);
    }
  }

  private mixPcmHighpass(
    dst: Float32Array,
    sr: number,
    startSec: number,
    durSec: number,
    attackSec: number,
    freq: number,
    q: number,
    gainPeak: number
  ): void {
    if (durSec <= 0 || gainPeak <= 0 || q <= 0) return;
    const startIdx = Math.max(0, Math.round(startSec * sr));
    const endIdx = Math.min(dst.length, startIdx + Math.ceil((durSec + 0.01) * sr));
    if (startIdx >= dst.length) return;

    const f = this.clampFreq(freq, sr);
    const w0 = (2 * Math.PI * f) / sr;
    const cosW = Math.cos(w0);
    const alpha = Math.sin(w0) / (2 * q);
    const invA0 = 1 / (1 + alpha);
    const b0 = (1 + cosW) * 0.5 * invA0;
    const b1 = -(1 + cosW) * invA0;
    const b2 = b0;
    const a1 = -2 * cosW * invA0;
    const a2 = (1 - alpha) * invA0;

    let x1 = 0, x2 = 0, y1 = 0, y2 = 0;
    for (let i = startIdx; i < endIdx; i++) {
      const t = (i - startIdx) / sr;
      const x0 = Math.random() * 2 - 1;
      const y0 = b0 * x0 + b1 * x1 + b2 * x2 - a1 * y1 - a2 * y2;
      x2 = x1; x1 = x0; y2 = y1; y1 = y0;
      dst[i] += y0 * this.pcmEnvelope(t, attackSec, durSec, gainPeak);
    }
  }

  private mixPcmCombSnap(
    dst: Float32Array,
    sr: number,
    startSec: number,
    durSec: number,
    attackSec: number,
    freq: number,
    q: number,
    gainPeak: number,
    delaySec: number,
    feedback: number,
    lpFreq: number
  ): void {
    if (durSec <= 0 || gainPeak <= 0 || q <= 0) return;
    const startIdx = Math.max(0, Math.round(startSec * sr));
    const endIdx = Math.min(dst.length, startIdx + Math.ceil((durSec + 0.015) * sr));
    if (startIdx >= dst.length) return;

    const f = this.clampFreq(freq, sr);
    const w0 = (2 * Math.PI * f) / sr;
    const cosW = Math.cos(w0);
    const alpha = Math.sin(w0) / (2 * q);
    const invA0 = 1 / (1 + alpha);
    const b0 = (1 + cosW) * 0.5 * invA0;
    const b1 = -(1 + cosW) * invA0;
    const b2 = b0;
    const a1 = -2 * cosW * invA0;
    const a2 = (1 - alpha) * invA0;

    const delaySamples = Math.max(4, Math.round(delaySec * sr));
    const delayLine = new Float64Array(delaySamples);
    const lpAlpha = 1 - Math.exp((-2 * Math.PI * this.clampFreq(lpFreq, sr)) / sr);

    let x1 = 0, x2 = 0, y1 = 0, y2 = 0, lpState = 0, pos = 0;
    for (let i = startIdx; i < endIdx; i++) {
      const t = (i - startIdx) / sr;
      const x0 = Math.random() * 2 - 1;
      const y0 = b0 * x0 + b1 * x1 + b2 * x2 - a1 * y1 - a2 * y2;
      x2 = x1; x1 = x0; y2 = y1; y1 = y0;

      const input = y0 * this.pcmEnvelope(t, attackSec, durSec, gainPeak);
      const delayed = delayLine[pos];
      lpState += lpAlpha * (delayed - lpState);
      const out = input + feedback * lpState;
      delayLine[pos] = out;
      pos = (pos + 1) % delaySamples;
      dst[i] += out;
    }
  }

  private mixPcmNoiseSweep(
    dst: Float32Array,
    sr: number,
    startSec: number,
    durSec: number,
    attackSec: number,
    freqStart: number,
    freqEnd: number,
    q: number,
    gainPeak: number,
    modHz: number,
    modDepth: number
  ): void {
    if (durSec <= 0 || gainPeak <= 0 || q <= 0) return;
    const startIdx = Math.max(0, Math.round(startSec * sr));
    const endIdx = Math.min(dst.length, startIdx + Math.ceil((durSec + 0.01) * sr));
    if (startIdx >= dst.length) return;

    const f0 = this.clampFreq(freqStart, sr);
    const f1 = this.clampFreq(freqEnd, sr);
    const ratio = f1 / f0;

    let x1 = 0, x2 = 0, y1 = 0, y2 = 0;
    let b0 = 0, b2 = 0, a1 = 0, a2 = 0;
    for (let i = startIdx; i < endIdx; i++) {
      const idx = i - startIdx;
      const t = idx / sr;
      if (idx % 8 === 0) {
        const frac = Math.min(1, t / durSec);
        const f = this.clampFreq(f0 * Math.pow(ratio, frac), sr);
        const w0 = (2 * Math.PI * f) / sr;
        const alpha = Math.sin(w0) / (2 * q);
        const invA0 = 1 / (1 + alpha);
        b0 = alpha * invA0;
        b2 = -alpha * invA0;
        a1 = -2 * Math.cos(w0) * invA0;
        a2 = (1 - alpha) * invA0;
      }
      const x0 = Math.random() * 2 - 1;
      const y0 = b0 * x0 + b2 * x2 - a1 * y1 - a2 * y2;
      x2 = x1; x1 = x0; y2 = y1; y1 = y0;

      let env = this.pcmEnvelope(t, attackSec, durSec, gainPeak);
      if (modHz > 0 && modDepth > 0) {
        env *= 1 - modDepth * 0.5 * (1 - Math.cos(2 * Math.PI * modHz * t));
      }
      dst[i] += y0 * env;
    }
  }

  private applyPcmDeskAir(buf: Float32Array, sr: number): void {
    const soft = new Float32Array(buf.length);
    const alpha = 1 - Math.exp((-2 * Math.PI * 4200) / sr);
    let lp = 0;
    for (let i = 0; i < buf.length; i++) {
      lp += alpha * (buf[i] - lp);
      soft[i] = lp;
    }
    const d1 = Math.round(0.0055 * sr);
    const d2 = Math.round(0.0125 * sr);
    for (let i = d1; i < buf.length; i++) buf[i] += soft[i - d1] * 0.15;
    for (let i = d2; i < buf.length; i++) buf[i] += soft[i - d2] * 0.075;
  }

  private applyPcmHighpass(buf: Float32Array, sr: number, cutoffHz: number): void {
    const f = this.clampFreq(cutoffHz, sr);
    const w0 = (2 * Math.PI * f) / sr;
    const cosW = Math.cos(w0);
    const alpha = Math.sin(w0) / (2 * 0.7071);
    const invA0 = 1 / (1 + alpha);
    const b0 = (1 + cosW) * 0.5 * invA0;
    const b1 = -(1 + cosW) * invA0;
    const b2 = b0;
    const a1 = -2 * cosW * invA0;
    const a2 = (1 - alpha) * invA0;

    let x1 = 0, x2 = 0, y1 = 0, y2 = 0;
    for (let i = 0; i < buf.length; i++) {
      const x0 = buf[i];
      const y0 = b0 * x0 + b1 * x1 + b2 * x2 - a1 * y1 - a2 * y2;
      x2 = x1; x1 = x0; y2 = y1; y1 = y0;
      buf[i] = y0;
    }
  }

  private applyPcmLowpass(buf: Float32Array, sr: number, cutoffHz: number): void {
    const f = this.clampFreq(cutoffHz, sr);
    const w0 = (2 * Math.PI * f) / sr;
    const cosW = Math.cos(w0);
    const alpha = Math.sin(w0) / (2 * 0.7071);
    const invA0 = 1 / (1 + alpha);
    const b0 = (1 - cosW) * 0.5 * invA0;
    const b1 = (1 - cosW) * invA0;
    const b2 = b0;
    const a1 = -2 * cosW * invA0;
    const a2 = (1 - alpha) * invA0;

    let x1 = 0, x2 = 0, y1 = 0, y2 = 0;
    for (let i = 0; i < buf.length; i++) {
      const x0 = buf[i];
      const y0 = b0 * x0 + b1 * x1 + b2 * x2 - a1 * y1 - a2 * y2;
      x2 = x1; x1 = x0; y2 = y1; y1 = y0;
      buf[i] = y0;
    }
  }

  private playPcmBuffer(ctx: AudioContext, start: number, samples: Float32Array): void {
    const audioBuf = ctx.createBuffer(1, samples.length, ctx.sampleRate);
    audioBuf.getChannelData(0).set(samples);
    const src = ctx.createBufferSource();
    src.buffer = audioBuf;
    src.connect(ctx.destination);
    src.start(start);
  }

  playKind(kind: KeyKind, force = false, keyToken?: string): void {
    if (kind === "ignore") return;
    if (!force && !this.config.enabled) return;
    const vol = Math.max(0, Math.min(1, this.config.volume));
    if (vol <= 0.001) return;

    const nowMs = performance.now();
    if (!force && kind !== "enter" && nowMs - this.lastKeyAt < 34) {
      return;
    }
    this.lastKeyAt = nowMs;

    if (this.nativePlayer) {
      this.nativePlayer(kind, { ...this.config, volume: vol }, keyToken);
      return;
    }

    const ctx = this.ensureContext();
    if (!ctx) return;

    const t = ctx.currentTime;
    const p = this.config.profile;
    const j = this.jitter(0.07);
    const g = vol * this.jitter(0.09);

    if (kind === "enter") {
      // 3-stage mechanical carriage return: lever + platen ratchet -> rail zip -> margin stop clunk.
      if (p === "mechanical") {
        this.playTone(ctx, "triangle", t, 0.02, 230 * j, 105, 0.15 * g);
        this.playNoiseBurst(ctx, t + 0.0, 0.009, 2900 * j, 2.8, 0.18 * g, 0.0006);
        this.playNoiseBurst(ctx, t + 0.011, 0.009, 3300 * j, 2.8, 0.22 * g, 0.0006);
        this.playNoiseBurst(ctx, t + 0.022, 0.009, 3050 * j, 2.8, 0.17 * g, 0.0006);

        this.playNoiseSweep(ctx, t + 0.02, 0.112, 0.018, 1800 * j, 3200 * j, 2.2, 0.18 * g, 82 * j, 0.28);

        this.playTone(ctx, "triangle", t + 0.128, 0.046, 195 * j, 64, 0.24 * g);
        this.playNoiseBurst(ctx, t + 0.128, 0.036, 1250 * j, 1.6, 0.24 * g, 0.0008);
        this.playNoiseBurst(ctx, t + 0.144, 0.014, 2600 * j, 2.3, 0.14 * g, 0.0007);
      } else if (p === "soft") {
        this.playTone(ctx, "sine", t, 0.024, 155 * j, 72, 0.1 * g);
        this.playNoiseBurst(ctx, t + 0.0, 0.011, 1200 * j, 1.8, 0.1 * g, 0.0012);
        this.playNoiseBurst(ctx, t + 0.013, 0.011, 1380 * j, 1.8, 0.12 * g, 0.0012);
        this.playNoiseBurst(ctx, t + 0.026, 0.011, 1280 * j, 1.8, 0.09 * g, 0.0012);

        this.playNoiseSweep(ctx, t + 0.024, 0.114, 0.024, 850 * j, 1450 * j, 1.4, 0.1 * g, 62 * j, 0.2);

        this.playTone(ctx, "sine", t + 0.134, 0.048, 135 * j, 48, 0.15 * g);
        this.playNoiseBurst(ctx, t + 0.134, 0.036, 560 * j, 1.1, 0.14 * g, 0.0015);
        this.playNoiseBurst(ctx, t + 0.15, 0.015, 1050 * j, 1.5, 0.07 * g, 0.0012);
      } else {
        // vintage (pure acoustic foley — zero oscillators)
        const sr = ctx.sampleRate;
        const buf = new Float32Array(Math.ceil(0.215 * sr));
        this.mixPcmCombSnap(buf, sr, 0, 0.0075, 0.00028, 2150 * j, 0.85, 0.25 * g, 0.00062, 0.28, 3800);
        this.mixPcmBandpass(buf, sr, 0, 0.012, 0.00035, 760 * j, 1.2, 0.27 * g);
        this.mixPcmBandpass(buf, sr, 0.008, 0.006, 0.0003, 2100 * j, 2.0, 0.17 * g);
        this.mixPcmBandpass(buf, sr, 0.017, 0.006, 0.0003, 2450 * j, 2.0, 0.2 * g);
        this.mixPcmBandpass(buf, sr, 0.026, 0.006, 0.0003, 2250 * j, 2.0, 0.16 * g);

        this.mixPcmNoiseSweep(buf, sr, 0.02, 0.105, 0.016, 1450 * j, 2750 * j, 1.6, 0.19 * g, 85 * j, 0.3);

        this.mixPcmBandpass(buf, sr, 0.125, 0.02, 0.0004, 540 * j, 1.15, 0.42 * g);
        this.mixPcmCombSnap(buf, sr, 0.125, 0.009, 0.0003, 1700 * j, 0.85, 0.26 * g, 0.00072, 0.3, 3500);
        this.mixPcmBandpass(buf, sr, 0.139, 0.008, 0.00035, 2300 * j, 1.8, 0.14 * g);

        this.applyPcmDeskAir(buf, sr);
        this.applyPcmHighpass(buf, sr, 190);
        this.applyPcmLowpass(buf, sr, 4400);
        this.playPcmBuffer(ctx, t, buf);
      }
      return;
    }

    if (kind === "space") {
      if (p === "soft") {
        this.playNoiseBurst(ctx, t, 0.032, 680 * j, 1.1, 0.12 * g);
        this.playTone(ctx, "sine", t, 0.038, 130 * j, 62, 0.16 * g);
      } else if (p === "mechanical") {
        this.playNoiseBurst(ctx, t, 0.034, 1500 * j, 1.9, 0.22 * g);
        this.playTone(ctx, "triangle", t, 0.04, 185 * j, 75, 0.22 * g);
      } else {
        // vintage (pure acoustic foley — zero oscillators)
        const sr = ctx.sampleRate;
        const buf = new Float32Array(Math.ceil(0.076 * sr));
        this.mixPcmCombSnap(buf, sr, 0, 0.0075, 0.00028, 1850 * j, 0.85, 0.23 * g, 0.00075, 0.28, 3400);
        this.mixPcmBandpass(buf, sr, 0.001, 0.018, 0.00035, 520 * j, 1.15, 0.42 * g);
        this.mixPcmBandpass(buf, sr, 0.001, 0.011, 0.0003, 1100 * j, 1.3, 0.24 * g);
        this.mixPcmBandpass(buf, sr, 0.01, 0.006, 0.0003, 2450 * j, 1.8, 0.12 * g);
        this.mixPcmBandpass(buf, sr, 0.028, 0.009, 0.0005, 860 * j, 1.3, 0.14 * g);
        this.applyPcmDeskAir(buf, sr);
        this.applyPcmHighpass(buf, sr, 190);
        this.applyPcmLowpass(buf, sr, 3800);
        this.playPcmBuffer(ctx, t, buf);
      }
      return;
    }

    if (kind === "backspace") {
      if (p === "soft") {
        this.playNoiseBurst(ctx, t, 0.02, 1200 * j, 1.5, 0.09 * g);
        this.playTone(ctx, "sine", t, 0.022, 180 * j, 95, 0.1 * g);
      } else if (p === "mechanical") {
        this.playNoiseBurst(ctx, t, 0.022, 2700 * j, 2.2, 0.16 * g);
        this.playTone(ctx, "triangle", t, 0.02, 240 * j, 110, 0.14 * g);
      } else {
        // vintage (pure acoustic foley — zero oscillators)
        const sr = ctx.sampleRate;
        const buf = new Float32Array(Math.ceil(0.064 * sr));
        this.mixPcmCombSnap(buf, sr, 0, 0.006, 0.00028, 2400 * j, 0.85, 0.24 * g, 0.00052, 0.28, 3800);
        this.mixPcmBandpass(buf, sr, 0.005, 0.012, 0.0003, 940 * j, 1.25, 0.33 * g);
        this.mixPcmBandpass(buf, sr, 0.015, 0.006, 0.0003, 2550 * j, 1.9, 0.13 * g);
        this.applyPcmDeskAir(buf, sr);
        this.applyPcmHighpass(buf, sr, 240);
        this.applyPcmLowpass(buf, sr, 4200);
        this.playPcmBuffer(ctx, t, buf);
      }
      return;
    }

    // Standard character keystroke
    const voice = deriveKeyVoice(keyToken);
    if (p === "soft") {
      const impactScale = 1.0 + 0.4 * (voice.impactFreqScale - 1.0);
      const bodyScale = 1.0 + 0.4 * (voice.bodyFreqScale - 1.0);
      this.playNoiseBurst(ctx, t, 0.024, 1450 * impactScale * j, 1.3, 0.1 * g);
      this.playTone(ctx, "sine", t, 0.026, 200 * bodyScale * j, 95, 0.11 * g);
    } else if (p === "mechanical") {
      const impactScale = 1.0 + 0.4 * (voice.impactFreqScale - 1.0);
      const bodyScale = 1.0 + 0.4 * (voice.bodyFreqScale - 1.0);
      this.playNoiseBurst(ctx, t, 0.022, 3400 * impactScale * j, 2.6, 0.24 * g);
      this.playTone(ctx, "triangle", t, 0.02, 310 * bodyScale * j, 125, 0.18 * g);
    } else {
      // Vintage (pure acoustic foley — zero oscillators, per-key comb & timbre)
      const sr = ctx.sampleRate;
      const hj = this.jitter(0.04);
      const hg = vol * this.jitter(0.08);
      const buf = new Float32Array(Math.ceil(0.062 * sr));

      // 1. Pre-strike keycap contact
      this.mixPcmHighpass(buf, sr, 0, 0.0035, 0.00025, 2900 * voice.tapFreqScale * hj, 0.75, 0.1 * hg);

      // 2. Main platen strike
      const ts = voice.strikeDelay;
      this.mixPcmCombSnap(
        buf,
        sr,
        ts,
        0.007,
        0.00028,
        2100 * voice.impactFreqScale * hj,
        0.85,
        0.29 * hg,
        voice.combDelay,
        0.3,
        3800
      );
      this.mixPcmBandpass(buf, sr, ts, 0.011, 0.0003, 940 * voice.bodyFreqScale * hj, 1.2, 0.35 * hg);
      this.mixPcmHighpass(buf, sr, ts, 0.0032, 0.00025, 6200 * voice.tapFreqScale * hj, 0.75, 0.06 * hg);

      // 3. Dry escapement gear tick
      this.mixPcmBandpass(buf, sr, voice.escapementDelay, 0.006, 0.0003, 2650 * voice.tapFreqScale * hj, 1.9, 0.12 * hg);

      this.applyPcmDeskAir(buf, sr);
      this.applyPcmHighpass(buf, sr, 300);
      this.applyPcmLowpass(buf, sr, 4600);
      this.playPcmBuffer(ctx, t, buf);
    }
  }

  resetInputState(): void {
    this.lastKeyAt = 0;
    this.lastKeyEventAt = -Infinity;
    this.lastCompositionData = "";
  }

  playKeyEvent(event: KeyboardEvent): void {
    const kind = classifyKeyEvent(event);
    if (kind === "ignore") return;
    this.lastKeyEventAt = performance.now();
    if (kind === "key") {
      this.playKind("key", false, encodeKeyToken(event));
      return;
    }
    this.playKind(kind);
  }

  handleCompositionStart(): void {
    this.lastCompositionData = "";
  }

  handleCompositionUpdate(event: Pick<CompositionEvent, "data">): void {
    const data = event.data ?? "";
    if (!data || data === this.lastCompositionData) return;
    this.lastCompositionData = data;
    if (performance.now() - this.lastKeyEventAt < COMPOSITION_DEDUP_MS) return;
    this.playKind("key", false, encodeKeyToken({ key: data.slice(-1) }));
  }

  handleCompositionEnd(event: Pick<CompositionEvent, "data">): void {
    const data = event.data ?? "";
    const prev = this.lastCompositionData;
    this.lastCompositionData = "";
    if (!data || data === prev) return;
    if (performance.now() - this.lastKeyEventAt < COMPOSITION_DEDUP_MS) return;
    this.playKind("key", false, encodeKeyToken({ key: data.slice(-1) }));
  }

  handleBeforeInput(event: Pick<InputEvent, "inputType" | "data">): void {
    if (event.inputType !== "insertText") return;
    const data = event.data ?? "";
    if (!data || data.length > 2) return;
    if (performance.now() - this.lastKeyEventAt < COMPOSITION_DEDUP_MS) return;
    if (data === " ") {
      this.playKind("space");
      return;
    }
    this.playKind("key", false, encodeKeyToken({ key: data.slice(-1) }));
  }

  playSample(): void {
    this.playKind("key", true, "2.0.5");
    window.setTimeout(() => this.playKind("key", true, "1.4.19"), 110);
    window.setTimeout(() => this.playKind("key", true, "2.2.11"), 215);
    window.setTimeout(() => this.playKind("key", true, "3.1.24"), 320);
    window.setTimeout(() => this.playKind("space", true), 445);
    window.setTimeout(() => this.playKind("key", true, "1.1.8"), 555);
    window.setTimeout(() => this.playKind("key", true, "2.3.29"), 670);
    window.setTimeout(() => this.playKind("enter", true), 830);
  }
}

export const typewriterAudio = new TypewriterAudioEngine();
