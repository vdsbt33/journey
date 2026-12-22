<script lang="ts">
  import { fly } from "svelte/transition";
  import { cubicOut } from "svelte/easing";
  import { ChevronLeft, ChevronRight } from "@lucide/svelte";
  import type { DaySummary } from "../lib/api";
  import {
    formatMonthYear,
    getCalendarGrid,
    isToday,
    shiftMonth,
  } from "../lib/dates";
  import { formatTemplate, getLocale, getStrings } from "../lib/i18n.svelte";
  import { getMood } from "../lib/moods";

  const s = $derived(getStrings());
  const locale = $derived(getLocale());

  let {
    selectedDate,
    viewYear,
    viewMonth,
    monthSummaries = [],
    onSelectDate,
    onChangeMonth,
    onGoToday,
  }: {
    selectedDate: string;
    viewYear: number;
    viewMonth: number;
    monthSummaries: DaySummary[];
    onSelectDate: (date: string) => void;
    onChangeMonth: (year: number, month: number) => void;
    onGoToday: () => void;
  } = $props();

  let direction = $state(1);

  const summaryMap = $derived.by(() => {
    const map = new Map<string, DaySummary>();
    for (const s of monthSummaries) {
      map.set(s.date, s);
    }
    return map;
  });

  const cells = $derived(getCalendarGrid(viewYear, viewMonth));
  const monthKey = $derived(`${viewYear}-${viewMonth}`);

  function moveMonth(delta: number) {
    direction = delta;
    const next = shiftMonth(viewYear, viewMonth, delta);
    onChangeMonth(next.year, next.month);
  }
</script>

<div class="calendar">
  <div class="cal-header">
    <div class="cal-title">{formatMonthYear(viewYear, viewMonth, locale)}</div>
    <div class="cal-nav">
      <button type="button" class="nav-btn" title={s.calendar.previousMonth} onclick={() => moveMonth(-1)}>
        <ChevronLeft size={15} />
      </button>
      <button type="button" class="today-pill" onclick={onGoToday}>{s.calendar.today}</button>
      <button type="button" class="nav-btn" title={s.calendar.nextMonth} onclick={() => moveMonth(1)}>
        <ChevronRight size={15} />
      </button>
    </div>
  </div>

  <div class="weekdays">
    {#each s.calendar.weekdays as wd}
      <span>{wd}</span>
    {/each}
  </div>

  <div class="grid-viewport">
    {#key monthKey}
      <div
        class="days-grid"
        in:fly={{ x: direction * 22, duration: 200, easing: cubicOut }}
      >
        {#each cells as cell (cell.date)}
          {@const summary = summaryMap.get(cell.date)}
          {@const mood = getMood(summary?.mood)}
          {@const selected = cell.date === selectedDate}
          {@const today = isToday(cell.date)}
          <button
            type="button"
            class="day-cell"
            class:muted={!cell.inCurrentMonth}
            class:selected
            class:today
            class:has-entry={Boolean(summary)}
            title={summary
              ? formatTemplate(s.calendar.daySummaryTooltip, {
                  title: summary.title || cell.date,
                  count: summary.wordCount,
                  unit:
                    summary.wordCount === 1
                      ? s.common.wordSingular
                      : s.common.wordPlural,
                })
              : cell.date}
            onclick={() => onSelectDate(cell.date)}
          >
            <span>{cell.day}</span>
            {#if summary}
              <span
                class="entry-dot"
                style="background: {selected ? '#fff' : mood?.color || 'var(--accent)'};"
              ></span>
            {/if}
          </button>
        {/each}
      </div>
    {/key}
  </div>
</div>

<style>
  .calendar {
    padding: 12px;
    border-radius: 12px;
    background: var(--bg-paper);
    border: 1px solid var(--border);
  }

  .cal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 10px;
  }

  .cal-title {
    font-family: "Newsreader", Georgia, serif;
    font-size: 15.5px;
    font-weight: 600;
    color: var(--text-ink);
  }

  .cal-nav {
    display: inline-flex;
    align-items: center;
    gap: 2px;
  }

  .nav-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    border-radius: 6px;
    border: none;
    background: transparent;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .nav-btn:hover {
    background: var(--bg-hover);
    color: var(--text-ink);
  }

  .today-pill {
    border: none;
    background: transparent;
    color: var(--accent);
    font-size: 11px;
    font-weight: 600;
    padding: 3px 6px;
    border-radius: 5px;
    cursor: pointer;
  }

  .today-pill:hover {
    background: var(--accent-soft);
  }

  .weekdays {
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    text-align: center;
    font-size: 10.5px;
    font-weight: 600;
    color: var(--text-muted);
    margin-bottom: 4px;
    letter-spacing: 0.03em;
  }

  .grid-viewport {
    overflow: hidden;
  }

  .days-grid {
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    gap: 2px;
  }

  .day-cell {
    position: relative;
    height: 32px;
    border: none;
    border-radius: 8px;
    background: transparent;
    color: var(--text-ink);
    font-size: 12.5px;
    font-variant-numeric: tabular-nums;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background-color 120ms ease, transform 100ms ease, color 120ms ease;
  }

  .day-cell:hover {
    background: var(--bg-hover);
  }

  .day-cell:active {
    transform: scale(0.92);
  }

  .day-cell.muted {
    color: var(--text-muted);
    opacity: 0.42;
  }

  .day-cell.today:not(.selected) {
    color: var(--accent);
    font-weight: 700;
    box-shadow: inset 0 0 0 1px var(--accent-soft);
  }

  .day-cell.selected {
    background: var(--accent);
    color: #fff;
    font-weight: 600;
    box-shadow: 0 2px 8px rgba(184, 93, 59, 0.28);
  }

  .entry-dot {
    position: absolute;
    bottom: 4px;
    width: 4px;
    height: 4px;
    border-radius: 999px;
  }
</style>
