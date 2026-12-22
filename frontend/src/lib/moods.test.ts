import { describe, it, expect } from "vitest";
import { MOODS, getMood, getMoodLabel } from "./moods";

describe("moods", () => {
  it("defines the 8 moods in the expected order", () => {
    expect(MOODS.map((m) => m.id)).toEqual([
      "happy",
      "neutral",
      "sad",
      "miserable",
      "inspired",
      "anxious",
      "tired",
      "sick",
    ]);
  });

  it("returns expected pt-BR labels for every mood", () => {
    expect(MOODS.map((m) => getMoodLabel(m.id, "pt-BR"))).toEqual([
      "Feliz",
      "Neutro",
      "Triste",
      "Miserável",
      "Inspirado",
      "Ansioso",
      "Cansado",
      "Doente",
    ]);
  });

  it("returns expected en labels for every mood", () => {
    expect(MOODS.map((m) => getMoodLabel(m.id, "en"))).toEqual([
      "Happy",
      "Neutral",
      "Sad",
      "Miserable",
      "Inspired",
      "Anxious",
      "Tired",
      "Sick",
    ]);
  });

  it("resolves valid mood options and returns undefined for empty or removed legacy IDs", () => {
    expect(getMood("happy")?.id).toBe("happy");
    expect(getMood("sick")?.id).toBe("sick");
    expect(getMood("")).toBeUndefined();
    expect(getMood(undefined)).toBeUndefined();
    expect(getMood("radiant")).toBeUndefined();
    expect(getMood("calm")).toBeUndefined();
    expect(getMood("grateful")).toBeUndefined();
    expect(getMood("reflective")).toBeUndefined();
    expect(getMood("cozy")).toBeUndefined();
  });

  it("returns an empty string for empty or undefined mood labels", () => {
    expect(getMoodLabel("", "pt-BR")).toBe("");
    expect(getMoodLabel(undefined, "en")).toBe("");
  });
});
