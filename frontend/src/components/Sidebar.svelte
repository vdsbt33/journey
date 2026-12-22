<script lang="ts">
  import { slide } from "svelte/transition";
  import {
    Search,
    Settings,
    Flame,
    BookOpen,
    X,
    ChevronDown,
    ChevronRight,
  } from "@lucide/svelte";
  import CalendarWidget from "./CalendarWidget.svelte";
  import type { DaySummary, JournalStats, TagCount } from "../lib/api";
  import { formatShortDate } from "../lib/dates";
  import { formatTemplate, getLocale, getStrings } from "../lib/i18n.svelte";
  import { getMood, getMoodLabel } from "../lib/moods";

  let {
    selectedDate,
    viewYear,
    viewMonth,
    monthSummaries = [],
    entries = [],
    tags = [],
    stats,
    filterMood = "",
    filterTag = "",
    showRecentLogs = true,
    onSelectDate,
    onChangeMonth,
    onGoToday,
    onOpenSearch,
    onOpenSettings,
    onFilterMood,
    onFilterTag,
    onToggleRecentLogs,
  }: {
    selectedDate: string;
    viewYear: number;
    viewMonth: number;
    monthSummaries: DaySummary[];
    entries: DaySummary[];
    tags: TagCount[];
    stats: JournalStats;
    filterMood: string;
    filterTag: string;
    showRecentLogs: boolean;
    onSelectDate: (date: string) => void;
    onChangeMonth: (year: number, month: number) => void;
    onGoToday: () => void;
    onOpenSearch: () => void;
    onOpenSettings: () => void;
    onFilterMood: (mood: string) => void;
    onFilterTag: (tag: string) => void;
    onToggleRecentLogs: () => void;
  } = $props();

  const s = $derived(getStrings());
  const locale = $derived(getLocale());
  const activeMoodObj = $derived(getMood(filterMood));
  const hasFilter = $derived(Boolean(filterTag || filterMood));
  const logsVisible = $derived(showRecentLogs || hasFilter);
</script>

<aside class="sidebar">
  <!-- Masthead -->
  <div class="masthead">
    <div class="brand">
      <span class="brand-mark">J</span>
      <span class="brand-name">{s.sidebar.brand}</span>
    </div>
    <div class="masthead-actions">
      <button type="button" class="icon-btn" title={s.common.searchLogsShortcut} onclick={onOpenSearch}>
        <Search size={15} />
      </button>
      <button type="button" class="icon-btn" title={s.common.settings} onclick={onOpenSettings}>
        <Settings size={15} />
      </button>
    </div>
  </div>

  <!-- Calendar -->
  <CalendarWidget
    {selectedDate}
    {viewYear}
    {viewMonth}
    {monthSummaries}
    {onSelectDate}
    {onChangeMonth}
    {onGoToday}
  />

  <!-- Active Filter Indicator -->
  {#if filterTag || filterMood}
    <div class="active-filters">
      {#if filterTag}
        <button type="button" class="filter-chip" onclick={() => onFilterTag("")}>
          <span>#{filterTag}</span>
          <X size={11} />
        </button>
      {/if}
      {#if filterMood}
        <button type="button" class="filter-chip" onclick={() => onFilterMood("")}>
          <span
            class="chip-dot"
            style="background: {activeMoodObj?.color || 'var(--accent)'};"
          ></span>
          <span>{getMoodLabel(filterMood, locale)}</span>
          <X size={11} />
        </button>
      {/if}
    </div>
  {/if}

  <!-- Popular Tags Strip -->
  {#if tags.length > 0 && !filterTag}
    <div class="tags-strip">
      {#each tags.slice(0, 6) as t (t.name)}
        <button
          type="button"
          class="mini-tag"
          onclick={() => onFilterTag(t.name)}
        >
          #{t.name}
        </button>
      {/each}
    </div>
  {/if}

  <!-- Timeline / Logs List -->
  <button
    type="button"
    class="logs-header-btn"
    aria-expanded={logsVisible}
    title={logsVisible ? s.sidebar.hideRecentLogs : s.sidebar.showRecentLogs}
    onclick={onToggleRecentLogs}
  >
    <span class="logs-header-left">
      {#if logsVisible}
        <ChevronDown size={12} />
      {:else}
        <ChevronRight size={12} />
      {/if}
      <span>{hasFilter ? s.sidebar.filteredLogs : s.sidebar.recentLogs}</span>
    </span>
    <span class="logs-count">{entries.length}</span>
  </button>

  {#if logsVisible}
    <div class="logs-list" transition:slide={{ duration: 160 }}>
      {#if entries.length === 0}
        <div class="empty-logs">
          {hasFilter ? s.sidebar.emptyFiltered : s.sidebar.emptyDefault}
        </div>
      {:else}
        {#each entries as entry (entry.date)}
          {@const moodObj = getMood(entry.mood)}
          <button
            type="button"
            class="log-item"
            class:active={entry.date === selectedDate}
            onclick={() => onSelectDate(entry.date)}
          >
            <div class="log-top">
              <span class="log-date">{formatShortDate(entry.date, locale)}</span>
              {#if moodObj}
                <span
                  class="log-mood-dot"
                  title={getMoodLabel(entry.mood, locale)}
                  style="background: {moodObj.color};"
                ></span>
              {/if}
            </div>
            <div class="log-title">
              {entry.title || entry.preview || s.sidebar.untitledEntry}
            </div>
            {#if entry.title && entry.preview}
              <div class="log-preview">{entry.preview}</div>
            {/if}
          </button>
        {/each}
      {/if}
    </div>
  {/if}

  <!-- Stats Footer -->
  <div class="stats-bar">
    <div class="stat">
      <BookOpen size={13} />
      <span>
        {stats.totalEntries}
        {stats.totalEntries === 1 ? s.common.daySingular : s.common.dayPlural}
      </span>
    </div>
    <div
      class="stat"
      title={formatTemplate(s.sidebar.longestStreak, { count: stats.longestStreak })}
    >
      <Flame size={13} />
      <span>{formatTemplate(s.sidebar.streak, { count: stats.currentStreak })}</span>
    </div>
  </div>
</aside>

<style>
  .sidebar {
    width: 292px;
    flex-shrink: 0;
    height: 100%;
    display: flex;
    flex-direction: column;
    padding: 16px 14px 12px;
    background: var(--bg-sidebar);
    border-right: 1px solid var(--border);
    overflow: hidden;
  }

  .masthead {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 14px;
    padding: 0 2px;
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 9px;
  }

  .brand-mark {
    width: 26px;
    height: 26px;
    border-radius: 7px;
    background: var(--accent);
    color: #fff;
    font-family: "Newsreader", Georgia, serif;
    font-size: 16px;
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    box-shadow: 0 2px 6px rgba(184, 93, 59, 0.25);
  }

  .brand-name {
    font-family: "Newsreader", Georgia, serif;
    font-size: 19px;
    font-weight: 600;
    letter-spacing: -0.01em;
    color: var(--text-ink);
  }

  .masthead-actions {
    display: flex;
    align-items: center;
    gap: 2px;
  }

  .icon-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 30px;
    height: 30px;
    border: none;
    border-radius: 8px;
    background: transparent;
    color: var(--text-secondary);
    cursor: pointer;
    transition: background-color 120ms ease, color 120ms ease;
  }

  .icon-btn:hover {
    background: var(--bg-hover);
    color: var(--text-ink);
  }

  .active-filters {
    display: flex;
    flex-wrap: wrap;
    gap: 5px;
    margin-top: 10px;
  }

  .filter-chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    height: 24px;
    padding: 0 8px;
    border: none;
    border-radius: 999px;
    background: var(--accent-soft);
    color: var(--accent);
    font-size: 11.5px;
    font-weight: 600;
    cursor: pointer;
  }

  .chip-dot {
    width: 6px;
    height: 6px;
    border-radius: 999px;
  }

  .tags-strip {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin-top: 10px;
    padding: 0 2px;
  }

  .mini-tag {
    border: none;
    border-radius: 999px;
    padding: 2px 8px;
    background: var(--bg-hover);
    color: var(--text-muted);
    font-size: 11px;
    cursor: pointer;
    transition: color 120ms ease, background-color 120ms ease;
  }

  .mini-tag:hover {
    background: var(--accent-soft);
    color: var(--accent);
  }

  .logs-header-btn {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    margin: 14px 0 6px;
    padding: 4px 4px;
    border: none;
    border-radius: 6px;
    background: transparent;
    font-size: 10.5px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--text-muted);
    cursor: pointer;
    transition: background-color 120ms ease, color 120ms ease;
  }

  .logs-header-btn:hover {
    background: var(--bg-hover);
    color: var(--text-ink);
  }

  .logs-header-left {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .logs-count {
    font-variant-numeric: tabular-nums;
  }

  .logs-list {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 3px;
    padding-right: 2px;
  }

  .empty-logs {
    padding: 18px 8px;
    text-align: center;
    font-size: 12.5px;
    color: var(--text-muted);
    line-height: 1.5;
  }

  .log-item {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding: 9px 10px;
    border-radius: 9px;
    border: 1px solid transparent;
    background: transparent;
    color: var(--text-ink);
    text-align: left;
    cursor: pointer;
    transition: background-color 130ms ease, border-color 130ms ease;
  }

  .log-item:hover {
    background: var(--bg-hover);
  }

  .log-item.active {
    background: var(--bg-paper);
    border-color: var(--border-strong);
    box-shadow: var(--shadow-paper);
  }

  .log-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .log-date {
    font-size: 11px;
    font-weight: 600;
    color: var(--accent);
    letter-spacing: 0.01em;
  }

  .log-mood-dot {
    width: 7px;
    height: 7px;
    border-radius: 999px;
  }

  .log-title {
    font-size: 13px;
    font-weight: 500;
    color: var(--text-ink);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .log-preview {
    font-size: 11.5px;
    color: var(--text-muted);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .stats-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: auto;
    padding: 9px 6px 2px;
    border-top: 1px solid var(--border);
    font-size: 11.5px;
    color: var(--text-muted);
  }

  .stat {
    display: inline-flex;
    align-items: center;
    gap: 5px;
  }
</style>
