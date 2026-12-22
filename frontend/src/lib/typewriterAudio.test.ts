import { afterEach, describe, it, expect, vi } from "vitest";
import {
  classifyKeyEvent,
  encodeKeyToken,
  typewriterAudio,
  type PlayableKeyKind,
  type TypewriterConfig,
  type TypewriterProfile,
} from "./typewriterAudio";

function createMockAudioContext() {
  const noopParam = () => ({
    setValueAtTime: vi.fn(),
    linearRampToValueAtTime: vi.fn(),
    exponentialRampToValueAtTime: vi.fn(),
  });
  return {
    sampleRate: 44100,
    currentTime: 0,
    state: "running",
    destination: {},
    resume: vi.fn().mockResolvedValue(undefined),
    createBuffer: vi.fn((_channels: number, length: number) => ({
      getChannelData: () => new Float32Array(length),
    })),
    createBufferSource: vi.fn(() => ({
      buffer: null,
      connect: vi.fn(),
      start: vi.fn(),
    })),
    createBiquadFilter: vi.fn(() => ({
      type: "bandpass",
      frequency: noopParam(),
      Q: noopParam(),
      connect: vi.fn(),
    })),
    createGain: vi.fn(() => ({
      gain: noopParam(),
      connect: vi.fn(),
    })),
    createOscillator: vi.fn(() => ({
      type: "sine",
      frequency: noopParam(),
      connect: vi.fn(),
      start: vi.fn(),
      stop: vi.fn(),
    })),
  };
}

describe("typewriterAudio", () => {
  afterEach(() => {
    typewriterAudio.setNativePlayer(null);
    typewriterAudio.resetInputState();
    typewriterAudio.setConfig({
      enabled: true,
      profile: "vintage",
      volume: 0.55,
    });
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("classifies typing keys accurately", () => {
    expect(classifyKeyEvent({ key: "a" })).toBe("key");
    expect(classifyKeyEvent({ key: " " })).toBe("space");
    expect(classifyKeyEvent({ key: "Backspace" })).toBe("backspace");
    expect(classifyKeyEvent({ key: "Backspace", ctrlKey: true })).toBe("backspace");
    expect(classifyKeyEvent({ key: "Backspace", altKey: true })).toBe("backspace");
    expect(classifyKeyEvent({ key: "Backspace", metaKey: true })).toBe("backspace");
    expect(classifyKeyEvent({ key: "Delete", ctrlKey: true })).toBe("backspace");
    expect(classifyKeyEvent({ key: "Enter" })).toBe("enter");
    expect(classifyKeyEvent({ key: "Enter", ctrlKey: true })).toBe("ignore");
    expect(classifyKeyEvent({ key: "Shift" })).toBe("ignore");
    expect(classifyKeyEvent({ key: "k", ctrlKey: true })).toBe("ignore");
    expect(classifyKeyEvent({ key: "s", metaKey: true })).toBe("ignore");
  });

  it("updates and exposes config", () => {
    typewriterAudio.setConfig({ profile: "mechanical", volume: 0.72 });
    const cfg = typewriterAudio.getConfig();
    expect(cfg.profile).toBe("mechanical");
    expect(cfg.volume).toBe(0.72);
  });

  it("classifies cursor navigation keys as key sounds except Alt+Arrow day shortcuts", () => {
    for (const k of [
      "ArrowUp",
      "ArrowDown",
      "ArrowLeft",
      "ArrowRight",
      "Home",
      "End",
      "PageUp",
      "PageDown",
    ]) {
      expect(classifyKeyEvent({ key: k, code: k })).toBe("key");
    }
    expect(classifyKeyEvent({ key: "ArrowLeft", code: "ArrowLeft", ctrlKey: true })).toBe("key");
    expect(classifyKeyEvent({ key: "Home", code: "Home", ctrlKey: true })).toBe("key");
    expect(classifyKeyEvent({ key: "ArrowRight", code: "ArrowRight", shiftKey: true } as KeyboardEvent)).toBe("key");
    expect(classifyKeyEvent({ key: "ArrowRight", code: "ArrowRight", metaKey: true })).toBe("key");
    expect(classifyKeyEvent({ key: "ArrowLeft", code: "ArrowLeft", altKey: true })).toBe("ignore");
    expect(classifyKeyEvent({ key: "ArrowRight", code: "ArrowRight", altKey: true })).toBe("ignore");
  });

  it("routes playback to native player without creating AudioContext", () => {
    const audioCtxSpy = vi.fn();
    vi.stubGlobal("window", { AudioContext: audioCtxSpy });

    const calls: Array<{ kind: PlayableKeyKind; cfg: TypewriterConfig }> = [];
    typewriterAudio.setNativePlayer((kind, cfg) => {
      calls.push({ kind, cfg });
    });

    typewriterAudio.setConfig({
      enabled: true,
      profile: "soft",
      volume: 0.4,
    });
    typewriterAudio.playKind("enter", true);

    expect(calls).toHaveLength(1);
    expect(calls[0]).toEqual({
      kind: "enter",
      cfg: {
        enabled: true,
        profile: "soft",
        volume: 0.4,
      },
    });
    expect(audioCtxSpy).not.toHaveBeenCalled();
  });

  it("respects enabled, volume, ignore, and force flags with native player", () => {
    const calls: PlayableKeyKind[] = [];
    typewriterAudio.setNativePlayer((kind) => {
      calls.push(kind);
    });

    typewriterAudio.setConfig({ enabled: false, volume: 0.6 });
    typewriterAudio.playKind("key");
    typewriterAudio.playKind("ignore", true);
    expect(calls).toHaveLength(0);

    typewriterAudio.playKind("key", true);
    expect(calls).toEqual(["key"]);

    typewriterAudio.setConfig({ enabled: true, volume: 0 });
    typewriterAudio.playKind("enter", true);
    expect(calls).toEqual(["key"]);
  });

  it("encodes deterministic privacy-preserving key tokens", () => {
    const g1 = encodeKeyToken({ key: "g", code: "KeyG" });
    const g2 = encodeKeyToken({ key: "G", code: "KeyG" });
    const q = encodeKeyToken({ key: "q", code: "KeyQ" });
    const m = encodeKeyToken({ key: "m", code: "KeyM" });

    expect(g1).toBe(g2);
    expect(g1).toMatch(/^[0-3]\.[0-4]\.\d+$/);
    expect(q).toMatch(/^[0-3]\.[0-4]\.\d+$/);
    expect(m).toMatch(/^[0-3]\.[0-4]\.\d+$/);
    expect(g1).not.toBe(q);
    expect(g1).not.toBe(m);
    expect(q).not.toBe(m);
    expect(q).not.toContain("q");
    expect(q).not.toContain("Q");
  });

  it("forwards keyToken only for character key events", () => {
    const calls: Array<{ kind: PlayableKeyKind; keyToken?: string }> = [];
    typewriterAudio.setNativePlayer((kind, _cfg, keyToken) => {
      calls.push({ kind, keyToken });
    });

    const base = performance.now() + 1000;
    const nowSpy = vi.spyOn(performance, "now");
    nowSpy.mockReturnValue(base);
    typewriterAudio.playKeyEvent({ key: "a", code: "KeyA" } as KeyboardEvent);
    nowSpy.mockReturnValue(base + 100);
    typewriterAudio.playKeyEvent({ key: " ", code: "Space" } as KeyboardEvent);
    nowSpy.mockReturnValue(base + 200);
    typewriterAudio.playKeyEvent({ key: "Enter", code: "Enter" } as KeyboardEvent);
    nowSpy.mockReturnValue(base + 300);
    typewriterAudio.playKeyEvent({
      key: "Backspace",
      code: "Backspace",
      ctrlKey: true,
    } as KeyboardEvent);
    nowSpy.mockReturnValue(base + 400);
    typewriterAudio.playKeyEvent({
      key: "ArrowRight",
      code: "ArrowRight",
    } as KeyboardEvent);
    nowSpy.mockRestore();

    expect(calls).toHaveLength(5);
    expect(calls[0].kind).toBe("key");
    expect(calls[0].keyToken).toBe(encodeKeyToken({ key: "a", code: "KeyA" }));
    expect(calls[1]).toEqual({ kind: "space", keyToken: undefined });
    expect(calls[2]).toEqual({ kind: "enter", keyToken: undefined });
    expect(calls[3]).toEqual({ kind: "backspace", keyToken: undefined });
    expect(calls[4]).toEqual({
      kind: "key",
      keyToken: encodeKeyToken({ key: "ArrowRight", code: "ArrowRight" }),
    });
  });

  it("synthesizes enter and keys via Web Audio fallback across all profiles", () => {
    const mockCtx = createMockAudioContext();
    vi.stubGlobal("window", {
      AudioContext: vi.fn(function () {
        return mockCtx;
      }),
    });

    const profiles: TypewriterProfile[] = ["vintage", "mechanical", "soft"];
    for (const profile of profiles) {
      typewriterAudio.setConfig({
        enabled: true,
        profile,
        volume: 0.6,
      });
      expect(() => typewriterAudio.playKind("enter", true)).not.toThrow();
      expect(() => typewriterAudio.playKind("key", true, "2.0.5")).not.toThrow();
      expect(() => typewriterAudio.playKind("space", true)).not.toThrow();
      expect(() => typewriterAudio.playKind("backspace", true)).not.toThrow();
    }

    expect(mockCtx.createBuffer).toHaveBeenCalled();
    expect(mockCtx.createBufferSource).toHaveBeenCalled();
    expect(mockCtx.createBiquadFilter).toHaveBeenCalled();
    expect(mockCtx.createOscillator).toHaveBeenCalled();
  });

  it("classifies dead keys, AltGraph, and Linux IME composition events", () => {
    expect(classifyKeyEvent({ key: "Dead", code: "BracketLeft" })).toBe("key");
    expect(classifyKeyEvent({ key: "Dead", code: "KeyE", altKey: true })).toBe("key");
    expect(classifyKeyEvent({ key: "Dead", code: "KeyE", ctrlKey: true })).toBe("ignore");

    expect(
      classifyKeyEvent({
        key: "°",
        ctrlKey: true,
        altKey: true,
        getModifierState: (k) => k === "AltGraph",
      })
    ).toBe("key");

    expect(classifyKeyEvent({ key: "Process", keyCode: 229, code: "BracketLeft" })).toBe("key");
    expect(classifyKeyEvent({ key: "Process", keyCode: 229, code: "KeyE" })).toBe("key");
    expect(classifyKeyEvent({ key: "Process", keyCode: 229, code: "" })).toBe("key");
    expect(classifyKeyEvent({ key: "Process", keyCode: 229, code: "Space" })).toBe("space");
    expect(classifyKeyEvent({ key: "Process", keyCode: 229, code: "Enter" })).toBe("enter");
    expect(classifyKeyEvent({ key: "Process", keyCode: 229, code: "Backspace" })).toBe("backspace");
    expect(classifyKeyEvent({ key: "Process", keyCode: 229, code: "ShiftLeft" })).toBe("ignore");
    expect(classifyKeyEvent({ key: "Process", keyCode: 229, code: "ControlLeft" })).toBe("ignore");
    expect(classifyKeyEvent({ key: "Process", keyCode: 229, code: "Escape" })).toBe("ignore");
    expect(classifyKeyEvent({ key: "Process", keyCode: 229, code: "ArrowLeft" })).toBe("key");
  });

  it("deduplicates keydown followed by composition and beforeinput events", () => {
    const calls: Array<{ kind: PlayableKeyKind; keyToken?: string }> = [];
    typewriterAudio.setNativePlayer((kind, _cfg, keyToken) => {
      calls.push({ kind, keyToken });
    });

    const base = 2000;
    const nowSpy = vi.spyOn(performance, "now");

    nowSpy.mockReturnValue(base);
    typewriterAudio.playKeyEvent({
      key: "Process",
      keyCode: 229,
      code: "BracketLeft",
    } as KeyboardEvent);
    nowSpy.mockReturnValue(base + 1);
    typewriterAudio.handleCompositionUpdate({ data: "´" });

    nowSpy.mockReturnValue(base + 100);
    typewriterAudio.playKeyEvent({
      key: "Process",
      keyCode: 229,
      code: "KeyE",
    } as KeyboardEvent);
    nowSpy.mockReturnValue(base + 101);
    typewriterAudio.handleCompositionUpdate({ data: "é" });
    typewriterAudio.handleCompositionEnd({ data: "é" });
    typewriterAudio.handleBeforeInput({ inputType: "insertText", data: "é" });

    expect(calls).toHaveLength(2);
    expect(calls[0]).toEqual({
      kind: "key",
      keyToken: encodeKeyToken({ key: "Process", code: "BracketLeft" }),
    });
    expect(calls[1]).toEqual({
      kind: "key",
      keyToken: encodeKeyToken({ key: "Process", code: "KeyE" }),
    });
  });

  it("plays fallback audio when IME suppresses keydown events", () => {
    const calls: Array<{ kind: PlayableKeyKind; keyToken?: string }> = [];
    typewriterAudio.setNativePlayer((kind, _cfg, keyToken) => {
      calls.push({ kind, keyToken });
    });

    const base = 3000;
    const nowSpy = vi.spyOn(performance, "now");

    nowSpy.mockReturnValue(base);
    typewriterAudio.handleCompositionStart();
    typewriterAudio.handleCompositionUpdate({ data: "´" });
    nowSpy.mockReturnValue(base + 100);
    typewriterAudio.handleCompositionEnd({ data: "é" });

    expect(calls).toHaveLength(2);
    expect(calls[0].kind).toBe("key");
    expect(calls[1].kind).toBe("key");

    // Cancel composition (Escape) or blur commit with identical data must not play extra sound.
    nowSpy.mockReturnValue(base + 200);
    typewriterAudio.handleCompositionStart();
    typewriterAudio.handleCompositionEnd({ data: "" });
    nowSpy.mockReturnValue(base + 300);
    typewriterAudio.handleCompositionStart();
    typewriterAudio.handleCompositionUpdate({ data: "´" });
    nowSpy.mockReturnValue(base + 400);
    typewriterAudio.handleCompositionEnd({ data: "´" });
    expect(calls).toHaveLength(3);

    // beforeinput insertText fallback plays; insertFromPaste does not.
    nowSpy.mockReturnValue(base + 500);
    typewriterAudio.handleBeforeInput({ inputType: "insertText", data: "é" });
    nowSpy.mockReturnValue(base + 600);
    typewriterAudio.handleBeforeInput({ inputType: "insertFromPaste", data: "é" });
    expect(calls).toHaveLength(4);
  });
});
