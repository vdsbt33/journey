import {
  TRANSLATIONS,
  normalizeLocale,
  type Locale,
  type TranslationDict,
} from "./translations";

let currentLocale = $state<Locale>("en");

export function getLocale(): Locale {
  return currentLocale;
}

export function setLocale(next?: string): Locale {
  const normalized = normalizeLocale(next);
  currentLocale = normalized;
  if (typeof document !== "undefined") {
    document.documentElement.lang = normalized;
  }
  return normalized;
}

export function getStrings(): TranslationDict {
  return TRANSLATIONS[currentLocale];
}

export function formatTemplate(
  tpl: string,
  vars: Record<string, string | number>
): string {
  return tpl.replace(/\{(\w+)\}/g, (_match, key: string) =>
    key in vars ? String(vars[key]) : ""
  );
}
