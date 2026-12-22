import { TRANSLATIONS, type Locale } from "./translations";

export interface CalendarCell {
  date: string; // YYYY-MM-DD
  day: number;
  inCurrentMonth: boolean;
}

function toIntlLocale(locale: Locale): string {
  return locale === "pt-BR" ? "pt-BR" : "en-US";
}

function capitalizeFirst(value: string): string {
  if (!value) return value;
  return value.charAt(0).toUpperCase() + value.slice(1);
}

export function formatLocalISO(date: Date): string {
  const y = date.getFullYear();
  const m = String(date.getMonth() + 1).padStart(2, "0");
  const d = String(date.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
}

export function todayISO(): string {
  return formatLocalISO(new Date());
}

export function parseISODate(iso: string): Date {
  const [y, m, d] = iso.split("-").map(Number);
  return new Date(y, (m || 1) - 1, d || 1);
}

export function shiftDate(iso: string, deltaDays: number): string {
  const d = parseISODate(iso);
  d.setDate(d.getDate() + deltaDays);
  return formatLocalISO(d);
}

export function isToday(iso: string): boolean {
  return iso === todayISO();
}

export function isYesterday(iso: string): boolean {
  return iso === shiftDate(todayISO(), -1);
}

export function isFuture(iso: string): boolean {
  return iso > todayISO();
}

export function formatWeekday(iso: string, locale: Locale = "en"): string {
  const raw = parseISODate(iso).toLocaleDateString(toIntlLocale(locale), {
    weekday: "long",
  });
  return locale === "pt-BR" ? capitalizeFirst(raw) : raw;
}

export function formatDisplayDate(iso: string, locale: Locale = "en"): string {
  return parseISODate(iso).toLocaleDateString(toIntlLocale(locale), {
    month: "long",
    day: "numeric",
    year: "numeric",
  });
}

export function formatShortDate(iso: string, locale: Locale = "en"): string {
  const d = parseISODate(iso);
  const nowYear = new Date().getFullYear();
  return d.toLocaleDateString(toIntlLocale(locale), {
    month: "short",
    day: "numeric",
    ...(d.getFullYear() !== nowYear ? { year: "numeric" } : {}),
  });
}

export function formatMonthYear(
  year: number,
  month: number,
  locale: Locale = "en"
): string {
  const raw = new Date(year, month - 1, 1).toLocaleDateString(
    toIntlLocale(locale),
    {
      month: "long",
      year: "numeric",
    }
  );
  return locale === "pt-BR" ? capitalizeFirst(raw) : raw;
}

export function relativeDayLabel(iso: string, locale: Locale = "en"): string {
  if (isToday(iso)) return TRANSLATIONS[locale].common.today;
  if (isYesterday(iso)) return TRANSLATIONS[locale].common.yesterday;
  return formatWeekday(iso, locale);
}

export function getCalendarGrid(year: number, month: number): CalendarCell[] {
  // month is 1-indexed (1 = January)
  const firstOfMonth = new Date(year, month - 1, 1);
  const startWeekday = firstOfMonth.getDay(); // 0 = Sun
  const gridStart = new Date(year, month - 1, 1 - startWeekday);

  const cells: CalendarCell[] = [];
  for (let i = 0; i < 42; i++) {
    const cellDate = new Date(
      gridStart.getFullYear(),
      gridStart.getMonth(),
      gridStart.getDate() + i
    );
    cells.push({
      date: formatLocalISO(cellDate),
      day: cellDate.getDate(),
      inCurrentMonth:
        cellDate.getFullYear() === year && cellDate.getMonth() === month - 1,
    });
  }
  return cells;
}

export function getYearMonth(iso: string): { year: number; month: number } {
  const d = parseISODate(iso);
  return { year: d.getFullYear(), month: d.getMonth() + 1 };
}

export function shiftMonth(
  year: number,
  month: number,
  delta: number
): { year: number; month: number } {
  const d = new Date(year, month - 1 + delta, 1);
  return { year: d.getFullYear(), month: d.getMonth() + 1 };
}
