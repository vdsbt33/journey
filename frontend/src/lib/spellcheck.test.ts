import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { gunzipSync } from "node:zlib";
import { describe, it, expect } from "vitest";
import { decodeTrie } from "cspell-trie-lib";
import { tokenizeWords } from "./spellcheckClient";

const __dirname = path.dirname(fileURLToPath(import.meta.url));

function loadTrie(relPath: string) {
  const fullPath = path.resolve(__dirname, "../../node_modules", relPath);
  const raw = gunzipSync(readFileSync(fullPath));
  return decodeTrie(new Uint8Array(raw));
}

describe("tokenizeWords", () => {
  it("keeps English contractions, Portuguese diacritics, and hyphenated words", () => {
    const text = "I don't mind açúcar, coração e guarda-chuva não.";
    const words = tokenizeWords(text).map((t) => t.word);
    expect(words).toEqual([
      "don't",
      "mind",
      "açúcar",
      "coração",
      "guarda-chuva",
      "não",
    ]);
  });

  it("skips URLs, emails, single letters, and tokens attached to digits", () => {
    const text =
      "Visit https://example.com/test or email foo@bar.com on v2 with 12px and a pen.";
    const words = tokenizeWords(text).map((t) => t.word);
    expect(words).toEqual(["Visit", "or", "email", "on", "with", "and", "pen"]);
  });
});

describe("bundled cspell-trie-lib dictionaries", () => {
  it("validates and suggests English words offline", () => {
    const en = loadTrie("@cspell/dict-en_us/en_US.trie.gz");
    expect(en.hasWord("journal", true)).toBe(true);
    expect(en.hasWord("jurnal", true)).toBe(false);
    expect(
      en.suggest("jurnal", { numSuggestions: 5, ignoreCase: false, compoundMethod: 0 })
    ).toContain("journal");
  });

  it("validates and suggests Brazilian Portuguese words offline", () => {
    const pt = loadTrie("@cspell/dict-pt-br/pt_BR.trie.gz");
    expect(pt.hasWord("açúcar", true)).toBe(true);
    expect(pt.hasWord("coração", true)).toBe(true);
    expect(pt.hasWord("não", true)).toBe(true);
    expect(pt.hasWord("asucar", true)).toBe(false);
    expect(
      pt.suggest("asucar", { numSuggestions: 5, ignoreCase: false, compoundMethod: 0 })
    ).toContain("açúcar");
    expect(
      pt.suggest("coracao", { numSuggestions: 5, ignoreCase: false, compoundMethod: 0 })[0]
    ).toBe("coração");
    expect(
      pt.suggest("exelente", { numSuggestions: 5, ignoreCase: false, compoundMethod: 0 })[0]
    ).toBe("excelente");
  });
});
