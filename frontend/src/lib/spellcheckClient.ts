import type { Locale } from "./translations";

export interface WordToken {
  word: string;
  start: number;
  end: number;
}

const SKIP_SPAN_REGEX = /(?:https?:\/\/|www\.)\S+|[^\s@]+@[^\s@]+\.[^\s@]+/giu;
const WORD_REGEX = /\p{L}+(?:['’\-]\p{L}+)*/gu;

/**
 * Extracts checkable words from text while keeping Portuguese diacritics,
 * contractions (don't, d'água), and hyphenated words (guarda-chuva), and
 * skipping URLs, email addresses, single-letter tokens, and numeric tokens.
 */
export function tokenizeWords(text: string): WordToken[] {
  if (!text) return [];

  const skipRanges: Array<[number, number]> = [];
  SKIP_SPAN_REGEX.lastIndex = 0;
  let skipMatch: RegExpExecArray | null;
  while ((skipMatch = SKIP_SPAN_REGEX.exec(text)) !== null) {
    skipRanges.push([skipMatch.index, skipMatch.index + skipMatch[0].length]);
  }

  const tokens: WordToken[] = [];
  WORD_REGEX.lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = WORD_REGEX.exec(text)) !== null) {
    const start = match.index;
    const end = start + match[0].length;
    const word = match[0];

    if (word.length < 2) continue;

    // Ignore tokens glued directly to digits (e.g., "v2", "12px", "foo3")
    const prevChar = start > 0 ? text[start - 1] : "";
    const nextChar = end < text.length ? text[end] : "";
    if (/\d/.test(prevChar) || /\d/.test(nextChar)) continue;

    // Ignore URLs and email addresses
    if (skipRanges.some(([rs, re]) => start < re && end > rs)) continue;

    tokens.push({ word, start, end });
  }
  return tokens;
}

interface WorkerResponse {
  id: number;
  ok: boolean;
  results?: Record<string, boolean>;
  suggestions?: string[];
  error?: string;
}

class SpellcheckClient {
  private worker: Worker | null = null;
  private nextId = 1;
  private pending = new Map<
    number,
    { resolve: (res: WorkerResponse) => void; reject: (err: Error) => void }
  >();
  private cache = new Map<string, boolean>();
  private customSignature = "";

  private ensureWorker(): Worker | null {
    if (typeof Worker === "undefined") return null;
    if (!this.worker) {
      this.worker = new Worker(
        new URL("./spellcheck.worker.ts", import.meta.url),
        { type: "module" }
      );
      this.worker.onmessage = (event: MessageEvent<WorkerResponse>) => {
        const res = event.data;
        const entry = this.pending.get(res.id);
        if (!entry) return;
        this.pending.delete(res.id);
        if (res.ok) {
          entry.resolve(res);
        } else {
          entry.reject(new Error(res.error || "Spellcheck worker error"));
        }
      };
      this.worker.onerror = (err) => {
        const error = new Error(err.message || "Spellcheck worker failed");
        for (const entry of this.pending.values()) {
          entry.reject(error);
        }
        this.pending.clear();
      };
    }
    return this.worker;
  }

  private send(payload: Record<string, unknown>): Promise<WorkerResponse> {
    const worker = this.ensureWorker();
    if (!worker) {
      return Promise.resolve({ id: 0, ok: true, results: {}, suggestions: [] });
    }
    const id = this.nextId++;
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      worker.postMessage({ ...payload, id });
    });
  }

  private cacheKey(locale: Locale, word: string): string {
    return `${locale}:${word}`;
  }

  async preload(locale: Locale, customWords: string[] = []): Promise<void> {
    const sig = [...customWords].sort().join("\0");
    if (sig !== this.customSignature) {
      this.customSignature = sig;
      this.cache.clear();
    }
    try {
      await this.send({ type: "load", locale, customWords });
    } catch {
      // Fail gracefully if dictionary cannot be loaded
    }
  }

  async setCustomWords(customWords: string[]): Promise<void> {
    const sig = [...customWords].sort().join("\0");
    if (sig === this.customSignature) return;
    this.customSignature = sig;
    this.cache.clear();
    try {
      await this.send({ type: "setCustomWords", customWords });
    } catch {
      // Ignore worker error
    }
  }

  async addWord(word: string): Promise<void> {
    const clean = word.trim();
    if (!clean) return;
    this.cache.clear();
    try {
      await this.send({ type: "addWord", word: clean });
    } catch {
      // Ignore worker error
    }
  }

  async ignoreWord(word: string): Promise<void> {
    const clean = word.trim();
    if (!clean) return;
    this.cache.clear();
    try {
      await this.send({ type: "ignoreWord", word: clean });
    } catch {
      // Ignore worker error
    }
  }

  async checkWords(
    locale: Locale,
    words: string[]
  ): Promise<Record<string, boolean>> {
    const results: Record<string, boolean> = {};
    const missing: string[] = [];

    for (const word of words) {
      const key = this.cacheKey(locale, word);
      if (this.cache.has(key)) {
        results[word] = this.cache.get(key)!;
      } else {
        missing.push(word);
      }
    }

    if (missing.length === 0) return results;

    try {
      const res = await this.send({ type: "check", locale, words: missing });
      if (res.results) {
        for (const [word, ok] of Object.entries(res.results)) {
          this.cache.set(this.cacheKey(locale, word), ok);
          results[word] = ok;
        }
      }
    } catch {
      for (const word of missing) {
        results[word] = true;
      }
    }
    return results;
  }

  async suggest(
    locale: Locale,
    word: string,
    limit = 5
  ): Promise<string[]> {
    if (!word.trim()) return [];
    try {
      const res = await this.send({ type: "suggest", locale, word, limit });
      return res.suggestions ?? [];
    } catch {
      return [];
    }
  }
}

export const spellcheckClient = new SpellcheckClient();
