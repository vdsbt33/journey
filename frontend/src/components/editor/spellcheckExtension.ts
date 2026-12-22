import { Extension, type Editor } from "@tiptap/core";
import { Plugin, PluginKey } from "@tiptap/pm/state";
import { Decoration, DecorationSet, type EditorView } from "@tiptap/pm/view";
import { spellcheckClient, tokenizeWords } from "../../lib/spellcheckClient";
import type { Locale } from "../../lib/translations";

export interface SpellcheckOptions {
  enabled: boolean;
  language: Locale;
  customDictionary: string[];
}

interface SpellcheckPluginState {
  decorations: DecorationSet;
  recheckSeq: number;
}

interface SpellcheckPluginMeta {
  decorations?: DecorationSet;
  recheck?: boolean;
}

const spellcheckPluginKey = new PluginKey<SpellcheckPluginState>("journeySpellcheck");

interface CollectedWord {
  word: string;
  from: number;
  to: number;
}

function collectDocumentWords(doc: EditorView["state"]["doc"]): CollectedWord[] {
  const items: CollectedWord[] = [];
  doc.descendants((node, pos) => {
    if (node.type.name === "codeBlock") return false;
    if (!node.isText || !node.text) return;
    if (node.marks.some((m) => m.type.name === "code")) return;

    const tokens = tokenizeWords(node.text);
    for (const token of tokens) {
      items.push({
        word: token.word,
        from: pos + token.start,
        to: pos + token.end,
      });
    }
  });
  return items;
}

export const JourneySpellcheck = Extension.create<SpellcheckOptions>({
  name: "journeySpellcheck",

  addOptions() {
    return {
      enabled: true,
      language: "en" as Locale,
      customDictionary: [] as string[],
    };
  },

  addProseMirrorPlugins() {
    const extension = this;
    let timer: number | undefined;
    let generation = 0;
    let pendingAfterComposition = false;

    const clearTimer = () => {
      if (timer !== undefined) {
        window.clearTimeout(timer);
        timer = undefined;
      }
    };

    const clearDecorations = (view: EditorView) => {
      if (view.isDestroyed) return;
      if (view.composing) {
        pendingAfterComposition = true;
        return;
      }
      const tr = view.state.tr.setMeta(spellcheckPluginKey, {
        decorations: DecorationSet.empty,
      } satisfies SpellcheckPluginMeta);
      tr.setMeta("addToHistory", false);
      view.dispatch(tr);
    };

    const runCheck = async (view: EditorView, gen: number) => {
      if (view.isDestroyed) return;
      if (view.composing) {
        pendingAfterComposition = true;
        return;
      }
      const { enabled, language, customDictionary } = extension.options;
      if (!enabled) {
        clearDecorations(view);
        return;
      }

      const words = collectDocumentWords(view.state.doc);
      if (words.length === 0) {
        if (gen === generation) clearDecorations(view);
        return;
      }

      await spellcheckClient.setCustomWords(customDictionary);
      const unique = Array.from(new Set(words.map((w) => w.word)));
      const results = await spellcheckClient.checkWords(language, unique);

      if (gen !== generation || view.isDestroyed || !extension.options.enabled) {
        return;
      }
      if (view.composing) {
        pendingAfterComposition = true;
        return;
      }

      const decos: Decoration[] = [];
      for (const item of words) {
        if (results[item.word] === false) {
          decos.push(
            Decoration.inline(item.from, item.to, {
              class: "journey-spell-error",
              "data-spell-word": item.word,
              "data-spell-from": String(item.from),
              "data-spell-to": String(item.to),
            })
          );
        }
      }

      const nextSet = DecorationSet.create(view.state.doc, decos);
      const tr = view.state.tr.setMeta(spellcheckPluginKey, {
        decorations: nextSet,
      } satisfies SpellcheckPluginMeta);
      tr.setMeta("addToHistory", false);
      view.dispatch(tr);
    };

    const scheduleCheck = (view: EditorView, delayMs: number) => {
      clearTimer();
      const gen = ++generation;
      if (view.composing) {
        pendingAfterComposition = true;
        return;
      }
      if (!extension.options.enabled) {
        clearDecorations(view);
        return;
      }
      if (delayMs <= 0) {
        void runCheck(view, gen);
        return;
      }
      timer = window.setTimeout(() => {
        timer = undefined;
        void runCheck(view, gen);
      }, delayMs);
    };

    return [
      new Plugin<SpellcheckPluginState>({
        key: spellcheckPluginKey,
        state: {
          init: () => ({ decorations: DecorationSet.empty, recheckSeq: 0 }),
          apply(tr, value) {
            const meta = tr.getMeta(spellcheckPluginKey) as
              | SpellcheckPluginMeta
              | undefined;
            if (meta?.decorations) {
              return { decorations: meta.decorations, recheckSeq: value.recheckSeq };
            }
            if (meta?.recheck) {
              return { decorations: value.decorations, recheckSeq: value.recheckSeq + 1 };
            }
            if (tr.docChanged) {
              return {
                decorations: value.decorations.map(tr.mapping, tr.doc),
                recheckSeq: value.recheckSeq,
              };
            }
            return value;
          },
        },
        props: {
          decorations(state) {
            return (
              spellcheckPluginKey.getState(state)?.decorations ??
              DecorationSet.empty
            );
          },
          handleDOMEvents: {
            compositionstart() {
              if (timer !== undefined) {
                clearTimer();
                pendingAfterComposition = true;
              }
              return false;
            },
            compositionend(view) {
              if (pendingAfterComposition && !view.isDestroyed) {
                pendingAfterComposition = false;
                clearTimer();
                const gen = ++generation;
                timer = window.setTimeout(() => {
                  timer = undefined;
                  void runCheck(view, gen);
                }, 180);
              }
              return false;
            },
          },
        },
        view(editorView) {
          scheduleCheck(editorView, 0);
          return {
            update(view, prevState) {
              const prevSeq =
                spellcheckPluginKey.getState(prevState)?.recheckSeq ?? 0;
              const nextSeq =
                spellcheckPluginKey.getState(view.state)?.recheckSeq ?? 0;
              if (nextSeq !== prevSeq) {
                scheduleCheck(view, 0);
                return;
              }
              if (!view.state.doc.eq(prevState.doc)) {
                scheduleCheck(view, 180);
              }
            },
            destroy() {
              generation += 1;
              clearTimer();
              pendingAfterComposition = false;
            },
          };
        },
      }),
    ];
  },
});

export function updateSpellcheckConfig(
  editor: Editor | null,
  next: SpellcheckOptions
): void {
  if (!editor) return;
  const ext = editor.extensionManager.extensions.find(
    (e) => e.name === "journeySpellcheck"
  );
  if (!ext) return;

  const opts = ext.options as SpellcheckOptions;
  const prevDict = opts.customDictionary.join("\0");
  const nextDict = next.customDictionary.join("\0");
  const changed =
    opts.enabled !== next.enabled ||
    opts.language !== next.language ||
    prevDict !== nextDict;

  opts.enabled = next.enabled;
  opts.language = next.language;
  opts.customDictionary = [...next.customDictionary];

  if (!changed) return;
  recheckSpellcheck(editor);
}

export function recheckSpellcheck(editor: Editor | null): void {
  if (!editor || editor.isDestroyed) return;
  const tr = editor.state.tr.setMeta(spellcheckPluginKey, {
    recheck: true,
  } satisfies SpellcheckPluginMeta);
  tr.setMeta("addToHistory", false);
  editor.view.dispatch(tr);
}

export function replaceSpellRange(
  editor: Editor | null,
  from: number,
  to: number,
  replacement: string
): void {
  if (!editor || editor.isDestroyed) return;
  editor
    .chain()
    .focus()
    .insertContentAt({ from, to }, replacement)
    .run();
}
