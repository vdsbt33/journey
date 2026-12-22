import { TRANSLATIONS, type Locale } from "./translations";

export interface FontOption {
  label: string;
  category: "Serif" | "Sans" | "Mono" | "Handwritten";
  value: string;
}

export const FONT_OPTIONS: FontOption[] = [
  { label: "Newsreader", category: "Serif", value: "'Newsreader', Georgia, serif" },
  { label: "Lora", category: "Serif", value: "'Lora', Georgia, serif" },
  { label: "EB Garamond", category: "Serif", value: "'EB Garamond', Georgia, serif" },
  { label: "Playfair Display", category: "Serif", value: "'Playfair Display', Georgia, serif" },
  { label: "Plus Jakarta Sans", category: "Sans", value: "'Plus Jakarta Sans', system-ui, sans-serif" },
  { label: "Inter", category: "Sans", value: "'Inter', system-ui, sans-serif" },
  { label: "JetBrains Mono", category: "Mono", value: "'JetBrains Mono', ui-monospace, monospace" },
  { label: "IBM Plex Mono", category: "Mono", value: "'IBM Plex Mono', ui-monospace, monospace" },
  { label: "Caveat", category: "Handwritten", value: "'Caveat', cursive" },
];

export const FONT_SIZES = [12, 14, 15, 16, 18, 20, 22, 24, 28, 32, 36];

export const INK_SWATCHES = [
  { key: "default" as const, label: "Default Ink", value: "" },
  { key: "espresso" as const, label: "Espresso", value: "#2C2621" },
  { key: "terracotta" as const, label: "Terracotta", value: "#B85D3B" },
  { key: "forest" as const, label: "Forest", value: "#3B6A5A" },
  { key: "slateBlue" as const, label: "Slate Blue", value: "#4A5A78" },
  { key: "plum" as const, label: "Plum", value: "#6E4764" },
  { key: "ochre" as const, label: "Ochre", value: "#9E6E24" },
  { key: "crimson" as const, label: "Crimson", value: "#9A3B3B" },
];

export const HIGHLIGHT_SWATCHES = [
  { key: "none" as const, label: "None", value: "" },
  { key: "butter" as const, label: "Butter", value: "rgba(245, 213, 128, 0.5)" },
  { key: "peach" as const, label: "Peach", value: "rgba(232, 175, 146, 0.45)" },
  { key: "sage" as const, label: "Sage", value: "rgba(167, 204, 185, 0.48)" },
  { key: "lavender" as const, label: "Lavender", value: "rgba(198, 186, 224, 0.45)" },
  { key: "rose" as const, label: "Rose", value: "rgba(232, 176, 186, 0.45)" },
];

export function resolveFontFamily(labelOrValue: string): string {
  const match = FONT_OPTIONS.find(
    (f) => f.label === labelOrValue || f.value === labelOrValue
  );
  return match ? match.value : FONT_OPTIONS[0].value;
}

export function getFontCategoryLabel(
  category: FontOption["category"],
  locale: Locale = "en"
): string {
  return TRANSLATIONS[locale].editor.fontCategories[category] ?? category;
}
