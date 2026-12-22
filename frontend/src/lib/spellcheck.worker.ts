import { decodeTrie, type ITrie } from "cspell-trie-lib";
import type { Locale } from "./translations";

type WorkerRequest =
  | { id: number; type: "load"; locale: Locale; customWords?: string[] }
  | { id: number; type: "setCustomWords"; customWords: string[] }
  | { id: number; type: "addWord"; word: string }
  | { id: number; type: "ignoreWord"; word: string }
  | { id: number; type: "check"; locale: Locale; words: string[] }
  | { id: number; type: "suggest"; locale: Locale; word: string; limit?: number };

const tries = new Map<Locale, ITrie>();
const loadingPromises = new Map<Locale, Promise<ITrie>>();
const customWords = new Set<string>();
const ignoredWords = new Set<string>();

async function ensureLoaded(locale: Locale): Promise<ITrie> {
  const existing = tries.get(locale);
  if (existing) return existing;

  const inflight = loadingPromises.get(locale);
  if (inflight) return inflight;

  const promise = (async () => {
    const res = await fetch(`/dictionaries/${locale}.trie.gz`);
    if (!res.ok || !res.body) {
      throw new Error(
        `Failed to load spellcheck dictionary for ${locale}: ${res.status}`
      );
    }
    const decompressed = res.body.pipeThrough(new DecompressionStream("gzip"));
    const buffer = await new Response(decompressed).arrayBuffer();
    const trie = decodeTrie(new Uint8Array(buffer));
    tries.set(locale, trie);
    return trie;
  })().finally(() => {
    loadingPromises.delete(locale);
  });

  loadingPromises.set(locale, promise);
  return promise;
}

function checkSingleToken(trie: ITrie, word: string): boolean {
  const lower = word.toLowerCase();
  if (customWords.has(lower) || ignoredWords.has(lower)) return true;

  // Check exact case first (preserves proper nouns & acronyms)
  if (trie.hasWord(word, true)) return true;

  // Accept sentence-initial capitalization when lowercase form is valid
  if (word !== lower) {
    if (word[0] === word[0].toUpperCase() && word.slice(1) === word.slice(1).toLowerCase()) {
      if (trie.hasWord(lower, true)) return true;
    }
    // Check case-insensitive fallback for ALL-CAPS headings or mixed case
    if (word === word.toUpperCase() && trie.hasWord(lower, false)) {
      return true;
    }
  }
  return false;
}

function isWordCorrect(trie: ITrie, word: string): boolean {
  if (checkSingleToken(trie, word)) return true;

  // Handle hyphenated words (e.g., "guarda-chuva", "bem-estar") when parts are valid
  if (word.includes("-")) {
    const parts = word.split("-").filter((p) => p.length > 0);
    if (parts.length > 1 && parts.every((part) => checkSingleToken(trie, part))) {
      return true;
    }
  }

  return false;
}

self.onmessage = async (event: MessageEvent<WorkerRequest>) => {
  const msg = event.data;
  try {
    if (msg.type === "load") {
      if (msg.customWords) {
        customWords.clear();
        for (const w of msg.customWords) {
          const clean = w.trim().toLowerCase();
          if (clean) customWords.add(clean);
        }
      }
      await ensureLoaded(msg.locale);
      self.postMessage({ id: msg.id, ok: true });
      return;
    }

    if (msg.type === "setCustomWords") {
      customWords.clear();
      for (const w of msg.customWords) {
        const clean = w.trim().toLowerCase();
        if (clean) customWords.add(clean);
      }
      self.postMessage({ id: msg.id, ok: true });
      return;
    }

    if (msg.type === "addWord") {
      const clean = msg.word.trim().toLowerCase();
      if (clean) customWords.add(clean);
      self.postMessage({ id: msg.id, ok: true });
      return;
    }

    if (msg.type === "ignoreWord") {
      const clean = msg.word.trim().toLowerCase();
      if (clean) ignoredWords.add(clean);
      self.postMessage({ id: msg.id, ok: true });
      return;
    }

    if (msg.type === "check") {
      const trie = await ensureLoaded(msg.locale);
      const results: Record<string, boolean> = {};
      for (const word of msg.words) {
        results[word] = isWordCorrect(trie, word);
      }
      self.postMessage({ id: msg.id, ok: true, results });
      return;
    }

    if (msg.type === "suggest") {
      const trie = await ensureLoaded(msg.locale);
      const limit = msg.limit ?? 5;
      const raw = trie.suggest(msg.word, {
        numSuggestions: limit * 2,
        ignoreCase: false,
        compoundMethod: 0,
      });
      const seen = new Set<string>();
      const suggestions: string[] = [];
      for (const item of raw) {
        if (!item || seen.has(item)) continue;
        seen.add(item);
        suggestions.push(item);
        if (suggestions.length >= limit) break;
      }
      self.postMessage({ id: msg.id, ok: true, suggestions });
    }
  } catch (err) {
    self.postMessage({
      id: msg.id,
      ok: false,
      error: err instanceof Error ? err.message : String(err),
    });
  }
};
