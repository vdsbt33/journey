import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Schema } from "@tiptap/pm/model";
import { EditorState, type Plugin } from "@tiptap/pm/state";
import type { EditorView } from "@tiptap/pm/view";

const mockSetCustomWords = vi.fn<(words: string[]) => Promise<void>>(async () => undefined);
const mockCheckWords = vi.fn<
  (language: string, words: string[]) => Promise<Record<string, boolean>>
>(async () => ({ typo: false }));

vi.mock("../../lib/spellcheckClient", () => ({
  spellcheckClient: {
    setCustomWords: (words: string[]) => mockSetCustomWords(words),
    checkWords: (language: string, words: string[]) => mockCheckWords(language, words),
  },
  tokenizeWords: (text: string) => {
    const tokens: Array<{ word: string; start: number; end: number }> = [];
    const re = /[A-Za-zÀ-ÖØ-öø-ÿ]+/g;
    let m: RegExpExecArray | null;
    while ((m = re.exec(text)) !== null) {
      tokens.push({ word: m[0], start: m.index, end: m.index + m[0].length });
    }
    return tokens;
  },
}));

import { JourneySpellcheck, type SpellcheckOptions } from "./spellcheckExtension";

const testSchema = new Schema({
  nodes: {
    doc: { content: "block+" },
    paragraph: { group: "block", content: "text*" },
    text: { group: "inline" },
  },
});

function createFakeDoc(text: string) {
  return testSchema.node("doc", null, [
    testSchema.node("paragraph", null, text ? [testSchema.text(text)] : []),
  ]);
}

function createFakeView(text: string, composing = false) {
  const dispatch = vi.fn();
  const makeTr = () => {
    const metas = new Map<unknown, unknown>();
    const tr = {
      setMeta(key: unknown, value: unknown) {
        metas.set(key, value);
        return tr;
      },
      getMeta(key: unknown) {
        return metas.get(key);
      },
    };
    return tr;
  };

  const state = {
    doc: createFakeDoc(text),
    get tr() {
      return makeTr();
    },
  };

  const view = {
    isDestroyed: false,
    composing,
    state,
    dispatch,
  };

  return view as unknown as EditorView & {
    composing: boolean;
    dispatch: ReturnType<typeof vi.fn>;
  };
}

function createPlugin(options: Partial<SpellcheckOptions> = {}): Plugin {
  const ext = JourneySpellcheck.configure({
    enabled: true,
    language: "pt-BR",
    customDictionary: [],
    ...options,
  });
  const addPlugins = ext.config.addProseMirrorPlugins;
  if (!addPlugins) throw new Error("addProseMirrorPlugins missing");
  const plugins = addPlugins.call({
    name: ext.name,
    options: ext.options,
    storage: {},
    editor: {} as never,
    type: "extension",
    parent: undefined,
  } as never) as Plugin[];
  return plugins[0];
}

function createPrevState(docText: string, recheckSeq = 0): EditorState {
  return {
    doc: createFakeDoc(docText),
    // PluginKey.getState reads state[key.key]
    journeySpellcheck$: { decorations: undefined, recheckSeq },
  } as unknown as EditorState;
}

describe("JourneySpellcheck composition guard", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.stubGlobal("window", globalThis);
    mockSetCustomWords.mockClear();
    mockCheckWords.mockClear();
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it("does not dispatch decorations while view.composing is true", async () => {
    const plugin = createPlugin();
    const view = createFakeView("typo", true);

    const viewLifecycle = plugin.spec.view?.(view);
    await vi.runAllTimersAsync();
    await Promise.resolve();

    expect(view.dispatch).not.toHaveBeenCalled();
    expect(mockCheckWords).not.toHaveBeenCalled();

    viewLifecycle?.destroy?.();
  });

  it("does not dispatch when view.composing becomes true while checkWords is in flight", async () => {
    let resolveCheck!: (res: Record<string, boolean>) => void;
    mockCheckWords.mockImplementationOnce(
      () =>
        new Promise<Record<string, boolean>>((resolve) => {
          resolveCheck = resolve;
        })
    );

    const plugin = createPlugin();
    const view = createFakeView("typo", false);
    const viewLifecycle = plugin.spec.view?.(view);

    // Wait until checkWords is invoked
    await Promise.resolve();
    expect(mockCheckWords).toHaveBeenCalledTimes(1);

    // User starts composing a dead key before spellcheck responds
    view.composing = true;
    resolveCheck({ typo: false });
    await vi.runAllTimersAsync();
    await Promise.resolve();

    expect(view.dispatch).not.toHaveBeenCalled();

    viewLifecycle?.destroy?.();
  });

  it("defers pending check across compositionstart/compositionend even when view.composing is still true synchronously on compositionend", async () => {
    const plugin = createPlugin();
    const view = createFakeView("hello", false);
    const viewLifecycle = plugin.spec.view?.(view);

    // Flush initial check on mount
    await vi.runAllTimersAsync();
    expect(mockCheckWords).toHaveBeenCalledTimes(1);
    view.dispatch.mockClear();
    mockCheckWords.mockClear();

    // Document changes, scheduling a 180ms debounced check
    (view as unknown as { state: { doc: ReturnType<typeof createFakeDoc> } }).state.doc =
      createFakeDoc("typo");
    viewLifecycle?.update?.(view, createPrevState("hello"));

    // Composition starts before the 180ms timer fires
    vi.advanceTimersByTime(100);
    plugin.spec.props?.handleDOMEvents?.compositionstart?.call(
      plugin,
      view,
      new Event("compositionstart") as CompositionEvent
    );

    // Even past the original 180ms, no check should run while composing
    view.composing = true;
    vi.advanceTimersByTime(300);
    await Promise.resolve();
    expect(mockCheckWords).not.toHaveBeenCalled();
    expect(view.dispatch).not.toHaveBeenCalled();

    // compositionend fires synchronously while view.composing is still true
    plugin.spec.props?.handleDOMEvents?.compositionend?.call(
      plugin,
      view,
      new Event("compositionend") as CompositionEvent
    );
    // ProseMirror clears view.composing asynchronously shortly after
    view.composing = false;

    await vi.advanceTimersByTimeAsync(180);
    await Promise.resolve();

    expect(mockCheckWords).toHaveBeenCalledTimes(1);
    expect(view.dispatch).toHaveBeenCalledTimes(1);

    viewLifecycle?.destroy?.();
  });

  it("dispatches decorations normally when not composing", async () => {
    const plugin = createPlugin();
    const view = createFakeView("typo", false);
    const viewLifecycle = plugin.spec.view?.(view);

    await vi.runAllTimersAsync();
    await Promise.resolve();

    expect(mockCheckWords).toHaveBeenCalledTimes(1);
    expect(view.dispatch).toHaveBeenCalledTimes(1);

    viewLifecycle?.destroy?.();
  });
});
