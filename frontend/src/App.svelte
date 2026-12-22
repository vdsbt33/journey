<script lang="ts">
  import { onMount } from "svelte";
  import { fly, fade } from "svelte/transition";
  import { cubicOut } from "svelte/easing";
  import {
    PanelLeft,
    ChevronLeft,
    ChevronRight,
    Volume2,
    VolumeX,
    Maximize2,
    Minimize2,
    Settings as SettingsIcon,
    Search,
  } from "@lucide/svelte";

  import { Clipboard } from "@wailsio/runtime";
  import Sidebar from "./components/Sidebar.svelte";
  import MetadataBar from "./components/MetadataBar.svelte";
  import SearchModal from "./components/SearchModal.svelte";
  import SettingsModal from "./components/SettingsModal.svelte";
  import EditorContextMenu from "./components/EditorContextMenu.svelte";
  import JournalEditor from "./components/editor/JournalEditor.svelte";

  import {
    api,
    DEFAULT_SETTINGS,
    type DaySummary,
    type Entry,
    type JournalStats,
    type Settings,
    type TagCount,
  } from "./lib/api";
  import {
    formatDisplayDate,
    getYearMonth,
    isToday,
    relativeDayLabel,
    shiftDate,
    todayISO,
  } from "./lib/dates";
  import { getLocale, getStrings, setLocale } from "./lib/i18n.svelte";
  import { spellcheckClient } from "./lib/spellcheckClient";
  import type { Locale } from "./lib/translations";
  import { createAutosaveController, type SaveStatus } from "./lib/autosave";
  import { typewriterAudio, type TypewriterProfile } from "./lib/typewriterAudio";

  let settings = $state<Settings>({ ...DEFAULT_SETTINGS });
  let dataDir = $state("");

  let currentDate = $state(todayISO());
  let pageDirection = $state(1);
  let loadedDateKey = $state("");

  let viewYear = $state(getYearMonth(todayISO()).year);
  let viewMonth = $state(getYearMonth(todayISO()).month);

  let monthSummaries = $state<DaySummary[]>([]);
  let sidebarEntries = $state<DaySummary[]>([]);
  let allTags = $state<TagCount[]>([]);
  let stats = $state<JournalStats>({
    totalEntries: 0,
    totalWords: 0,
    currentStreak: 0,
    longestStreak: 0,
  });

  let filterMood = $state("");
  let filterTag = $state("");

  // Active page state
  let title = $state("");
  let initialContentJson = $state("{}");
  let contentJson = "{}";
  let contentHtml = "";
  let plainText = "";
  let mood = $state("");
  let entryTags = $state<string[]>([]);
  let wordCount = $state(0);
  let hasMedia = false;

  let loadedEntryExists = false;
  let lastSavedTags: string[] = [];
  let lastSavedMood = "";

  let saveState = $state<SaveStatus>("idle");

  let focusMode = $state(false);
  let searchOpen = $state(false);
  let settingsOpen = $state(false);
  let editorReady = $state(false);
  let journalEditorRef: JournalEditor | null = $state(null);

  // App-native context menu state (replaces browser menu everywhere)
  let ctxOpen = $state(false);
  let ctxX = $state(0);
  let ctxY = $state(0);
  let ctxKind = $state<"editor" | "input" | null>(null);
  let ctxInputEl = $state<HTMLInputElement | HTMLTextAreaElement | null>(null);
  let ctxSpellWord = $state<string | null>(null);
  let ctxSpellFrom = $state<number | null>(null);
  let ctxSpellTo = $state<number | null>(null);
  let ctxSuggestions = $state<string[]>([]);
  let ctxLoadingSuggestions = $state(false);
  let ctxCanCut = $state(false);
  let ctxCanCopy = $state(false);
  let ctxCanPaste = $state(true);
  let ctxRequestSeq = 0;

  const s = $derived(getStrings());
  const locale = $derived(getLocale());
  const sidebarVisible = $derived(settings.sidebarOpen && !focusMode);
  const tagNames = $derived(allTags.map((t) => t.name));

  function applyPreferences(next: Settings) {
    document.documentElement.setAttribute("data-theme", next.theme || "light");
    const activeLocale = setLocale(next.language);
    typewriterAudio.setConfig({
      enabled: next.typewriterEnabled,
      profile: (next.typewriterProfile as TypewriterProfile) || "vintage",
      volume: next.typewriterVolume,
    });
    if (next.spellcheck) {
      void spellcheckClient.preload(activeLocale, next.customDictionary ?? []);
    }
  }

  async function refreshSidebarData() {
    const [mSum, list, tagsRes, st] = await Promise.all([
      api.getMonthSummary(viewYear, viewMonth),
      api.listEntries(filterMood, filterTag, 80, 0),
      api.listTags(),
      api.getStats(todayISO()),
    ]);
    monthSummaries = mSum;
    sidebarEntries = list;
    allTags = tagsRes;
    stats = st;
  }

  const PREVIEW_MAX_LEN = 140;

  function makePreview(plain: string): string {
    const joined = plain.trim().split(/\s+/).filter(Boolean).join(" ");
    if (!joined) return "";
    const chars = Array.from(joined);
    if (chars.length <= PREVIEW_MAX_LEN) return joined;
    return `${chars.slice(0, PREVIEW_MAX_LEN).join("").trimEnd()}…`;
  }

  function sameStringArray(a: string[], b: string[]): boolean {
    if (a.length !== b.length) return false;
    for (let i = 0; i < a.length; i++) {
      if (a[i] !== b[i]) return false;
    }
    return true;
  }

  function patchSummaryList(list: DaySummary[], saved: Entry): DaySummary[] {
    const idx = list.findIndex((item) => item.date === saved.date);
    if (idx === -1) return list;
    const next = list.slice();
    next[idx] = {
      ...next[idx],
      title: saved.title,
      preview: makePreview(saved.plainText),
      mood: saved.mood,
      wordCount: saved.wordCount,
      tags: [...(saved.tags ?? [])],
      updatedAt: saved.updatedAt,
    };
    return next;
  }

  const autosave = createAutosaveController({
    onSave: persistCurrent,
    onStatusChange: (next) => {
      saveState = next;
    },
  });

  async function persistCurrent(): Promise<void> {
    if (!loadedDateKey) return;
    const snapshot = journalEditorRef?.getSnapshot();
    if (snapshot) {
      contentJson = snapshot.contentJson;
      contentHtml = snapshot.contentHtml;
      plainText = snapshot.plainText;
      wordCount = snapshot.wordCount;
      hasMedia = snapshot.hasMedia;
    }
    const targetDate = loadedDateKey;
    const saved = await api.saveEntry({
      date: targetDate,
      title,
      contentJson,
      contentHtml,
      plainText,
      mood,
      tags: entryTags,
      wordCount,
      hasMedia,
    });
    const savedTags = saved.tags ?? [];
    const existenceChanged = saved.exists !== loadedEntryExists;
    const tagsChanged = !sameStringArray(savedTags, lastSavedTags);
    const moodFilterAffected = filterMood !== "" && saved.mood !== lastSavedMood;

    loadedEntryExists = saved.exists;
    lastSavedTags = [...savedTags];
    lastSavedMood = saved.mood;

    if (existenceChanged || tagsChanged || moodFilterAffected) {
      await refreshSidebarData();
    } else {
      monthSummaries = patchSummaryList(monthSummaries, saved);
      sidebarEntries = patchSummaryList(sidebarEntries, saved);
    }
  }

  async function loadDate(
    date: string,
    options: { flush?: boolean; forceMonthRefresh?: boolean } = {}
  ) {
    if (options.flush !== false) {
      await autosave.flush();
    }

    pageDirection = date >= currentDate ? 1 : -1;
    currentDate = date;
    const ym = getYearMonth(date);
    const monthChanged = ym.year !== viewYear || ym.month !== viewMonth;
    viewYear = ym.year;
    viewMonth = ym.month;

    editorReady = false;
    const entry = await api.getEntry(date);
    title = entry.title;
    const loadedJson = entry.contentJson || "{}";
    initialContentJson = loadedJson;
    contentJson = loadedJson;
    contentHtml = entry.contentHtml || "";
    plainText = entry.plainText || "";
    mood = entry.mood || "";
    entryTags = [...(entry.tags ?? [])];
    wordCount = entry.wordCount || 0;
    hasMedia =
      loadedJson.includes('"type":"image"') ||
      loadedJson.includes('"type":"journeyAttachment"');
    loadedEntryExists = entry.exists;
    lastSavedTags = [...(entry.tags ?? [])];
    lastSavedMood = entry.mood || "";
    loadedDateKey = date;
    autosave.reset(entry.exists ? "saved" : "idle");
    editorReady = true;

    if (monthChanged || options.forceMonthRefresh) {
      monthSummaries = await api.getMonthSummary(viewYear, viewMonth);
    }
  }

  async function handleChangeMonth(year: number, month: number) {
    viewYear = year;
    viewMonth = month;
    monthSummaries = await api.getMonthSummary(year, month);
  }

  function handleEditorChange(change: { wordCount: number }) {
    wordCount = change.wordCount;
    autosave.markDirty();
  }

  function handleTitleInput(e: Event) {
    title = (e.currentTarget as HTMLInputElement).value;
    autosave.markDirty();
  }

  function handleMoodChange(nextMood: string) {
    mood = nextMood;
    autosave.markDirty();
  }

  function handleTagsChange(nextTags: string[]) {
    entryTags = nextTags;
    autosave.markDirty();
  }

  async function handleUpdateSettings(next: Settings) {
    settings = next;
    applyPreferences(next);
    await api.saveSettings(next);
  }

  function handleBeforeImport() {
    autosave.reset("idle");
  }

  async function handleDataImported() {
    autosave.reset("idle");
    const nextSettings = await api.getSettings();
    settings = nextSettings;
    applyPreferences(nextSettings);
    filterMood = "";
    filterTag = "";
    await loadDate(currentDate, { flush: false, forceMonthRefresh: true });
    await refreshSidebarData();
  }

  function toggleSidebar() {
    void handleUpdateSettings({ ...settings, sidebarOpen: !settings.sidebarOpen });
  }

  function toggleRecentLogs() {
    void handleUpdateSettings({
      ...settings,
      showRecentLogs: !settings.showRecentLogs,
    });
  }

  async function readClipboardText(): Promise<string> {
    try {
      const text = await Clipboard.Text();
      if (typeof text === "string") return text;
    } catch {
      // Fallback to browser clipboard API (e.g., plain Vite preview)
    }
    try {
      return await navigator.clipboard.readText();
    } catch {
      return "";
    }
  }

  async function writeClipboardText(text: string): Promise<void> {
    if (!text) return;
    try {
      await Clipboard.SetText(text);
      return;
    } catch {
      // Fallback to browser clipboard API
    }
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      // Ignore clipboard failures
    }
  }

  function isEditableInput(el: HTMLElement | null): el is HTMLInputElement | HTMLTextAreaElement {
    if (!el) return false;
    if (el instanceof HTMLTextAreaElement) {
      return !el.readOnly && !el.disabled;
    }
    if (el instanceof HTMLInputElement) {
      const type = (el.type || "text").toLowerCase();
      const textTypes = ["text", "search", "url", "email", "tel", "password"];
      return textTypes.includes(type) && !el.readOnly && !el.disabled;
    }
    return false;
  }

  function closeContextMenu() {
    ctxOpen = false;
    ctxKind = null;
    ctxInputEl = null;
    ctxSpellWord = null;
    ctxSpellFrom = null;
    ctxSpellTo = null;
    ctxSuggestions = [];
    ctxLoadingSuggestions = false;
  }

  function handleGlobalContextMenu(e: MouseEvent) {
    // Always suppress browser-like context menu (Back, Forward, Reload, Inspect, etc.)
    e.preventDefault();

    const target = e.target as HTMLElement | null;
    const seq = ++ctxRequestSeq;

    if (target?.closest(".journey-editor-content")) {
      const selText = journalEditorRef?.getSelectedText() ?? "";
      ctxKind = "editor";
      ctxInputEl = null;
      ctxX = e.clientX;
      ctxY = e.clientY;
      ctxCanCopy = selText.length > 0;
      ctxCanCut = selText.length > 0;
      ctxCanPaste = true;

      const spellEl = target.closest(".journey-spell-error") as HTMLElement | null;
      const word = spellEl?.dataset.spellWord ?? null;
      const from = spellEl?.dataset.spellFrom ? Number(spellEl.dataset.spellFrom) : null;
      const to = spellEl?.dataset.spellTo ? Number(spellEl.dataset.spellTo) : null;

      if (word && from !== null && to !== null && Number.isFinite(from) && Number.isFinite(to)) {
        ctxSpellWord = word;
        ctxSpellFrom = from;
        ctxSpellTo = to;
        ctxSuggestions = [];
        ctxLoadingSuggestions = true;
        const activeLocale = getLocale();
        void spellcheckClient.suggest(activeLocale, word, 5).then((list) => {
          if (seq !== ctxRequestSeq) return;
          ctxSuggestions = list;
          ctxLoadingSuggestions = false;
        });
      } else {
        ctxSpellWord = null;
        ctxSpellFrom = null;
        ctxSpellTo = null;
        ctxSuggestions = [];
        ctxLoadingSuggestions = false;
      }

      ctxOpen = true;
      return;
    }

    if (isEditableInput(target)) {
      const start = target.selectionStart ?? 0;
      const end = target.selectionEnd ?? 0;
      const hasSel = end > start;
      ctxKind = "input";
      ctxInputEl = target;
      ctxX = e.clientX;
      ctxY = e.clientY;
      ctxSpellWord = null;
      ctxSpellFrom = null;
      ctxSpellTo = null;
      ctxSuggestions = [];
      ctxLoadingSuggestions = false;
      ctxCanCopy = hasSel;
      ctxCanCut = hasSel;
      ctxCanPaste = true;
      ctxOpen = true;
      return;
    }

    closeContextMenu();
  }

  function handleSelectSuggestion(word: string) {
    if (ctxSpellFrom === null || ctxSpellTo === null) return;
    journalEditorRef?.replaceRange(ctxSpellFrom, ctxSpellTo, word);
  }

  function handleAddToDictionary(word: string) {
    const clean = word.trim();
    if (!clean) return;
    const exists = (settings.customDictionary ?? []).some(
      (w) => w.toLowerCase() === clean.toLowerCase()
    );
    void spellcheckClient.addWord(clean).then(() => {
      journalEditorRef?.recheckSpellcheck();
    });
    if (!exists) {
      void handleUpdateSettings({
        ...settings,
        customDictionary: [...(settings.customDictionary ?? []), clean],
      });
    }
  }

  function handleIgnoreWord(word: string) {
    void spellcheckClient.ignoreWord(word).then(() => {
      journalEditorRef?.recheckSpellcheck();
    });
  }

  function handleCtxCut() {
    if (ctxKind === "editor") {
      const selected = journalEditorRef?.getSelectedText() ?? "";
      if (!selected) return;
      void writeClipboardText(selected);
      journalEditorRef?.deleteSelection();
    } else if (ctxKind === "input" && ctxInputEl) {
      const el = ctxInputEl;
      const start = el.selectionStart ?? 0;
      const end = el.selectionEnd ?? 0;
      if (end <= start) return;
      void writeClipboardText(el.value.slice(start, end));
      el.setRangeText("", start, end, "start");
      el.dispatchEvent(new Event("input", { bubbles: true }));
      el.focus();
    }
  }

  function handleCtxCopy() {
    if (ctxKind === "editor") {
      const selected = journalEditorRef?.getSelectedText() ?? "";
      if (selected) void writeClipboardText(selected);
    } else if (ctxKind === "input" && ctxInputEl) {
      const el = ctxInputEl;
      const start = el.selectionStart ?? 0;
      const end = el.selectionEnd ?? 0;
      if (end > start) {
        void writeClipboardText(el.value.slice(start, end));
      }
    }
  }

  function handleCtxPaste() {
    const kind = ctxKind;
    const inputEl = ctxInputEl;
    void readClipboardText().then((text) => {
      if (!text) return;
      if (kind === "editor") {
        journalEditorRef?.insertText(text);
      } else if (kind === "input" && inputEl) {
        const start = inputEl.selectionStart ?? inputEl.value.length;
        const end = inputEl.selectionEnd ?? inputEl.value.length;
        inputEl.setRangeText(text, start, end, "end");
        inputEl.dispatchEvent(new Event("input", { bubbles: true }));
        inputEl.focus();
      }
    });
  }

  function handleCtxSelectAll() {
    if (ctxKind === "editor") {
      journalEditorRef?.selectAll();
    } else if (ctxKind === "input" && ctxInputEl) {
      ctxInputEl.focus();
      ctxInputEl.select();
    }
  }

  function toggleTypewriterMute() {
    void handleUpdateSettings({
      ...settings,
      typewriterEnabled: !settings.typewriterEnabled,
    });
  }

  async function applyFilterMood(nextMood: string) {
    filterMood = nextMood;
    sidebarEntries = await api.listEntries(filterMood, filterTag, 80, 0);
  }

  async function applyFilterTag(nextTag: string) {
    filterTag = nextTag;
    sidebarEntries = await api.listEntries(filterMood, filterTag, 80, 0);
  }

  function handleGlobalKeyDown(e: KeyboardEvent) {
    if (e.isComposing || e.key === "Dead" || e.key === "Process" || e.keyCode === 229) {
      return;
    }
    const isAltGraph =
      typeof e.getModifierState === "function" && e.getModifierState("AltGraph");
    if (isAltGraph) {
      return;
    }
    const mod = e.ctrlKey || e.metaKey;
    if (mod && e.key.toLowerCase() === "k") {
      e.preventDefault();
      searchOpen = !searchOpen;
    } else if (mod && e.key === "\\") {
      e.preventDefault();
      focusMode = !focusMode;
    } else if (e.altKey && e.key === "ArrowLeft") {
      e.preventDefault();
      void loadDate(shiftDate(currentDate, -1));
    } else if (e.altKey && e.key === "ArrowRight") {
      e.preventDefault();
      void loadDate(shiftDate(currentDate, 1));
    } else if (e.altKey && e.key.toLowerCase() === "t") {
      e.preventDefault();
      void loadDate(todayISO());
    }
  }

  onMount(() => {
    const onBeforeUnload = () => {
      if (autosave.isDirty()) {
        void autosave.flush();
      }
    };
    const onVisibilityChange = () => {
      if (document.visibilityState === "hidden" && autosave.isDirty()) {
        void autosave.flush();
      }
    };
    window.addEventListener("beforeunload", onBeforeUnload);
    document.addEventListener("visibilitychange", onVisibilityChange);

    void (async () => {
      const [loadedSettings, dir, nativeAudio] = await Promise.all([
        api.getSettings(),
        api.getDataDir(),
        api.hasNativeAudio(),
      ]);
      if (nativeAudio) {
        typewriterAudio.setNativePlayer((kind, cfg, keyToken) => {
          const wireKind = kind === "key" && keyToken ? `key:${keyToken}` : kind;
          void api.playTypewriterKey(
            wireKind,
            cfg.profile,
            cfg.volume
          );
        });
      }
      settings = loadedSettings;
      dataDir = dir;
      applyPreferences(loadedSettings);
      await loadDate(todayISO());
      await refreshSidebarData();
    })();

    return () => {
      window.removeEventListener("beforeunload", onBeforeUnload);
      document.removeEventListener("visibilitychange", onVisibilityChange);
      autosave.dispose();
    };
  });
</script>

<svelte:window onkeydown={handleGlobalKeyDown} oncontextmenu={handleGlobalContextMenu} />

<div class="app-shell">
  {#if sidebarVisible}
    <div transition:fly={{ x: -24, duration: 200, easing: cubicOut }} class="sidebar-wrap">
      <Sidebar
        selectedDate={currentDate}
        {viewYear}
        {viewMonth}
        {monthSummaries}
        entries={sidebarEntries}
        tags={allTags}
        {stats}
        {filterMood}
        {filterTag}
        showRecentLogs={settings.showRecentLogs}
        onSelectDate={(d) => void loadDate(d)}
        onChangeMonth={(y, m) => void handleChangeMonth(y, m)}
        onGoToday={() => void loadDate(todayISO())}
        onOpenSearch={() => (searchOpen = true)}
        onOpenSettings={() => (settingsOpen = true)}
        onFilterMood={(m) => void applyFilterMood(m)}
        onFilterTag={(t) => void applyFilterTag(t)}
        onToggleRecentLogs={toggleRecentLogs}
      />
    </div>
  {/if}

  <main class="main-pane">
    <!-- Top Bar -->
    <header class="topbar">
      <div class="top-left">
        {#if !focusMode}
          <button
            type="button"
            class="tb-icon"
            title={s.common.toggleSidebar}
            onclick={toggleSidebar}
          >
            <PanelLeft size={16} />
          </button>
        {/if}

        <div class="day-nav">
          <button
            type="button"
            class="tb-icon"
            title={s.common.previousDayShortcut}
            onclick={() => void loadDate(shiftDate(currentDate, -1))}
          >
            <ChevronLeft size={16} />
          </button>
          {#if !isToday(currentDate)}
            <button
              type="button"
              class="jump-today"
              onclick={() => void loadDate(todayISO())}
            >
              {s.common.today}
            </button>
          {/if}
          <button
            type="button"
            class="tb-icon"
            title={s.common.nextDayShortcut}
            onclick={() => void loadDate(shiftDate(currentDate, 1))}
          >
            <ChevronRight size={16} />
          </button>
        </div>
      </div>

      <div class="top-right">
        <span class="word-status">
          {wordCount} {wordCount === 1 ? s.common.wordSingular : s.common.wordPlural}
          {#if saveState === "saving"}
            · {s.common.saving}
          {:else if saveState === "saved"}
            · {s.common.saved}
          {/if}
        </span>

        <button
          type="button"
          class="tb-icon"
          title={s.common.searchLogsShortcut}
          onclick={() => (searchOpen = true)}
        >
          <Search size={15} />
        </button>

        <button
          type="button"
          class="tb-icon"
          class:accent={settings.typewriterEnabled}
          title={settings.typewriterEnabled
            ? s.common.typewriterOnTooltip
            : s.common.typewriterOffTooltip}
          onclick={toggleTypewriterMute}
        >
          {#if settings.typewriterEnabled}
            <Volume2 size={16} />
          {:else}
            <VolumeX size={16} />
          {/if}
        </button>

        <button
          type="button"
          class="tb-icon"
          title={focusMode ? s.common.focusExitTooltip : s.common.focusEnterTooltip}
          onclick={() => (focusMode = !focusMode)}
        >
          {#if focusMode}
            <Minimize2 size={15} />
          {:else}
            <Maximize2 size={15} />
          {/if}
        </button>

        <button
          type="button"
          class="tb-icon"
          title={s.common.settings}
          onclick={() => (settingsOpen = true)}
        >
          <SettingsIcon size={15} />
        </button>
      </div>
    </header>

    <!-- Scrollable Writing Surface -->
    <div class="paper-scroll">
      {#if editorReady}
        {#key currentDate}
          <article
            class="paper"
            class:focus={focusMode}
            in:fly={{ x: pageDirection * 24, duration: 220, easing: cubicOut }}
            out:fade={{ duration: 90 }}
          >
            <div class="date-header">
              <div class="rel-day">{relativeDayLabel(currentDate, locale)}</div>
              <h1 class="full-date">{formatDisplayDate(currentDate, locale)}</h1>
            </div>

            <input
              type="text"
              class="title-input"
              placeholder={s.common.titlePlaceholder}
              value={title}
              oninput={handleTitleInput}
              onkeydown={(e) => {
                typewriterAudio.playKeyEvent(e);
              }}
              oncompositionstart={() => {
                typewriterAudio.handleCompositionStart();
              }}
              oncompositionupdate={(e) => {
                typewriterAudio.handleCompositionUpdate(e);
              }}
              oncompositionend={(e) => {
                typewriterAudio.handleCompositionEnd(e);
              }}
              onbeforeinput={(e) => {
                typewriterAudio.handleBeforeInput(e);
              }}
            />

            <MetadataBar
              {mood}
              tags={entryTags}
              allTags={tagNames}
              onMoodChange={handleMoodChange}
              onTagsChange={handleTagsChange}
              onFilterTag={(t) => void applyFilterTag(t)}
            />

            <JournalEditor
              bind:this={journalEditorRef}
              initialJson={initialContentJson}
              defaultFont={settings.defaultFont}
              defaultFontSize={settings.defaultFontSize}
              lineHeight={settings.lineHeight}
              spellcheck={settings.spellcheck}
              language={locale as Locale}
              customDictionary={settings.customDictionary ?? []}
              showToolbar={!focusMode}
              onChange={handleEditorChange}
            />
          </article>
        {/key}
      {/if}
    </div>
  </main>
</div>

<EditorContextMenu
  open={ctxOpen}
  x={ctxX}
  y={ctxY}
  spellWord={ctxSpellWord}
  suggestions={ctxSuggestions}
  loadingSuggestions={ctxLoadingSuggestions}
  canCut={ctxCanCut}
  canCopy={ctxCanCopy}
  canPaste={ctxCanPaste}
  canSelectAll={true}
  onSelectSuggestion={handleSelectSuggestion}
  onAddToDictionary={handleAddToDictionary}
  onIgnoreWord={handleIgnoreWord}
  onCut={handleCtxCut}
  onCopy={handleCtxCopy}
  onPaste={handleCtxPaste}
  onSelectAll={handleCtxSelectAll}
  onClose={closeContextMenu}
/>

<SearchModal
  open={searchOpen}
  tags={allTags}
  onClose={() => (searchOpen = false)}
  onSelectDate={(d) => void loadDate(d)}
/>

<SettingsModal
  open={settingsOpen}
  {settings}
  {dataDir}
  onClose={() => (settingsOpen = false)}
  onUpdateSettings={(next) => void handleUpdateSettings(next)}
  onBeforeImport={handleBeforeImport}
  onDataImported={handleDataImported}
/>

<style>
  .app-shell {
    display: flex;
    width: 100%;
    height: 100%;
    overflow: hidden;
    background: var(--bg-canvas);
  }

  .sidebar-wrap {
    height: 100%;
    flex-shrink: 0;
  }

  .main-pane {
    flex: 1;
    min-width: 0;
    height: 100%;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .topbar {
    height: 50px;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 18px;
    border-bottom: 1px solid var(--border);
    background: var(--bg-canvas);
  }

  .top-left,
  .top-right {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .day-nav {
    display: inline-flex;
    align-items: center;
    gap: 2px;
  }

  .tb-icon {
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
    transition: background-color 120ms ease, color 120ms ease, transform 100ms ease;
  }

  .tb-icon:hover {
    background: var(--bg-hover);
    color: var(--text-ink);
  }

  .tb-icon:active {
    transform: scale(0.93);
  }

  .tb-icon.accent {
    color: var(--accent);
  }

  .jump-today {
    border: none;
    border-radius: 999px;
    padding: 4px 10px;
    background: var(--accent-soft);
    color: var(--accent);
    font-size: 11.5px;
    font-weight: 600;
    cursor: pointer;
    transition: opacity 120ms ease;
  }

  .jump-today:hover {
    opacity: 0.85;
  }

  .word-status {
    font-size: 12px;
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
    margin-right: 6px;
  }

  .paper-scroll {
    flex: 1;
    overflow-y: auto;
    padding: 28px 28px 80px;
    display: flex;
    justify-content: center;
  }

  .paper {
    width: 100%;
    max-width: 780px;
    padding: 36px 46px 72px;
    border-radius: 16px;
    background: var(--bg-paper);
    border: 1px solid var(--border);
    box-shadow: var(--shadow-paper);
    align-self: flex-start;
    transition: max-width 220ms ease, padding 220ms ease, border-color 220ms ease;
  }

  .paper.focus {
    max-width: 720px;
    padding-top: 52px;
    border-color: transparent;
    box-shadow: none;
    background: transparent;
  }

  .date-header {
    margin-bottom: 10px;
  }

  .rel-day {
    font-size: 11.5px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.09em;
    color: var(--accent);
    margin-bottom: 2px;
  }

  .full-date {
    margin: 0;
    font-family: "Newsreader", Georgia, serif;
    font-size: 32px;
    font-weight: 500;
    letter-spacing: -0.02em;
    color: var(--text-ink);
    line-height: 1.15;
  }

  .title-input {
    width: 100%;
    border: none;
    background: transparent;
    padding: 6px 0 8px;
    margin-bottom: 6px;
    font-family: "Newsreader", Georgia, serif;
    font-size: 22px;
    font-weight: 500;
    color: var(--text-secondary);
    outline: none;
  }

  .title-input::placeholder {
    color: var(--text-muted);
    opacity: 0.6;
  }

  @media (max-width: 820px) {
    .paper-scroll {
      padding: 16px 14px 60px;
    }

    .paper {
      padding: 24px 20px 48px;
    }
  }
</style>
