import { TRANSLATIONS, type Locale } from "./translations";

export interface MoodOption {
  id: string;
  label: string;
  color: string;
  bg: string;
}

export const MOODS: MoodOption[] = [
  { id: "happy", label: "Happy", color: "#C97D2E", bg: "rgba(201, 125, 46, 0.14)" },
  { id: "neutral", label: "Neutral", color: "#56887D", bg: "rgba(86, 136, 125, 0.14)" },
  { id: "sad", label: "Sad", color: "#5578A2", bg: "rgba(85, 120, 162, 0.15)" },
  { id: "miserable", label: "Miserable", color: "#67608E", bg: "rgba(103, 96, 142, 0.16)" },
  { id: "inspired", label: "Inspired", color: "#8B5E83", bg: "rgba(139, 94, 131, 0.15)" },
  { id: "anxious", label: "Anxious", color: "#A44E4E", bg: "rgba(164, 78, 78, 0.14)" },
  { id: "tired", label: "Tired", color: "#7E766E", bg: "rgba(126, 118, 110, 0.16)" },
  { id: "sick", label: "Sick", color: "#738C45", bg: "rgba(115, 140, 69, 0.15)" },
];

export function getMood(id: string | undefined): MoodOption | undefined {
  if (!id) return undefined;
  return MOODS.find((m) => m.id === id);
}

export function getMoodLabel(id: string | undefined, locale: Locale = "en"): string {
  if (!id) return "";
  const labels = TRANSLATIONS[locale].moods.labels as Record<string, string>;
  return labels[id] || getMood(id)?.label || id;
}
