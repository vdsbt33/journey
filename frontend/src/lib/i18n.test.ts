import { describe, it, expect } from "vitest";
import { TRANSLATIONS } from "./translations";
import {
  formatDisplayDate,
  formatMonthYear,
  relativeDayLabel,
  shiftDate,
  todayISO,
} from "./dates";

function collectLeafEntries(
  obj: unknown,
  prefix = ""
): Array<[string, unknown]> {
  if (Array.isArray(obj)) {
    return [[prefix, obj]];
  }
  if (obj && typeof obj === "object") {
    const entries: Array<[string, unknown]> = [];
    for (const [k, v] of Object.entries(obj)) {
      entries.push(...collectLeafEntries(v, prefix ? `${prefix}.${k}` : k));
    }
    return entries;
  }
  return [[prefix, obj]];
}

describe("translations & i18n", () => {
  it("keeps 100% key parity and non-empty strings between en and pt-BR", () => {
    const enEntries = collectLeafEntries(TRANSLATIONS.en);
    const ptEntries = collectLeafEntries(TRANSLATIONS["pt-BR"]);

    const enKeys = enEntries.map(([k]) => k).sort();
    const ptKeys = ptEntries.map(([k]) => k).sort();
    expect(ptKeys).toEqual(enKeys);

    for (const [key, val] of [...enEntries, ...ptEntries]) {
      if (Array.isArray(val)) {
        expect(val.length, `${key} array length`).toBe(7);
        for (const item of val) {
          expect(typeof item === "string" && item.trim().length > 0, `${key} item`).toBe(true);
        }
      } else {
        expect(typeof val === "string" && val.trim().length > 0, `${key} non-empty`).toBe(true);
      }
    }
  });

  it("formats dates and relative day labels for en and pt-BR", () => {
    const today = todayISO();
    const yesterday = shiftDate(today, -1);

    expect(relativeDayLabel(today, "en")).toBe("Today");
    expect(relativeDayLabel(today, "pt-BR")).toBe("Hoje");
    expect(relativeDayLabel(yesterday, "en")).toBe("Yesterday");
    expect(relativeDayLabel(yesterday, "pt-BR")).toBe("Ontem");

    expect(formatMonthYear(2026, 12, "en")).toContain("December");
    expect(formatMonthYear(2026, 12, "pt-BR")).toContain("Dezembro");

    expect(formatDisplayDate("2026-12-21", "en")).toContain("December");
    expect(formatDisplayDate("2026-12-21", "pt-BR").toLowerCase()).toContain("dezembro");
  });
});
