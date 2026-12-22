<script lang="ts">
  import {
    Scissors,
    Copy,
    ClipboardPaste,
    TextSelect,
    BookPlus,
    EyeOff,
    Check,
  } from "@lucide/svelte";
  import { getStrings } from "../lib/i18n.svelte";

  let {
    open = false,
    x = 0,
    y = 0,
    spellWord = null,
    suggestions = [],
    loadingSuggestions = false,
    canCut = false,
    canCopy = false,
    canPaste = true,
    canSelectAll = true,
    onSelectSuggestion,
    onAddToDictionary,
    onIgnoreWord,
    onCut,
    onCopy,
    onPaste,
    onSelectAll,
    onClose,
  }: {
    open: boolean;
    x: number;
    y: number;
    spellWord: string | null;
    suggestions: string[];
    loadingSuggestions: boolean;
    canCut: boolean;
    canCopy: boolean;
    canPaste: boolean;
    canSelectAll: boolean;
    onSelectSuggestion: (word: string) => void;
    onAddToDictionary: (word: string) => void;
    onIgnoreWord: (word: string) => void;
    onCut: () => void;
    onCopy: () => void;
    onPaste: () => void;
    onSelectAll: () => void;
    onClose: () => void;
  } = $props();

  const s = $derived(getStrings());

  let menuEl: HTMLDivElement | null = $state(null);
  let clampedX = $state(0);
  let clampedY = $state(0);

  $effect(() => {
    if (!open) return;
    clampedX = x;
    clampedY = y;
    const pad = 8;
    const raf = requestAnimationFrame(() => {
      if (!menuEl) return;
      const rect = menuEl.getBoundingClientRect();
      const maxX = Math.max(pad, window.innerWidth - rect.width - pad);
      const maxY = Math.max(pad, window.innerHeight - rect.height - pad);
      clampedX = Math.min(Math.max(pad, x), maxX);
      clampedY = Math.min(Math.max(pad, y), maxY);
    });
    return () => cancelAnimationFrame(raf);
  });

  function handleWindowPointerDown(e: MouseEvent) {
    if (!open) return;
    if (menuEl && menuEl.contains(e.target as Node)) return;
    onClose();
  }

  function handleWindowKeyDown(e: KeyboardEvent) {
    if (!open) return;
    if (e.key === "Escape") {
      e.preventDefault();
      onClose();
    }
  }
</script>

<svelte:window
  onmousedown={handleWindowPointerDown}
  onkeydown={handleWindowKeyDown}
  onblur={onClose}
  onresize={onClose}
/>

{#if open}
  <div
    bind:this={menuEl}
    class="ctx-menu"
    role="menu"
    tabindex="-1"
    style="left: {clampedX}px; top: {clampedY}px;"
    onmousedown={(e) => e.stopPropagation()}
    oncontextmenu={(e) => {
      e.preventDefault();
      e.stopPropagation();
    }}
  >
    {#if spellWord}
      {#if loadingSuggestions}
        <div class="ctx-status">{s.contextMenu.loadingSuggestions}</div>
      {:else if suggestions.length > 0}
        {#each suggestions as sug (sug)}
          <button
            type="button"
            class="ctx-item suggestion"
            role="menuitem"
            onclick={() => {
              onSelectSuggestion(sug);
              onClose();
            }}
          >
            <Check size={13} class="ctx-icon accent" />
            <span>{sug}</span>
          </button>
        {/each}
      {:else}
        <div class="ctx-status">{s.contextMenu.noSuggestions}</div>
      {/if}

      <div class="ctx-sep"></div>

      <button
        type="button"
        class="ctx-item"
        role="menuitem"
        onclick={() => {
          onAddToDictionary(spellWord);
          onClose();
        }}
      >
        <BookPlus size={13} class="ctx-icon" />
        <span>{s.contextMenu.addToDictionary}</span>
      </button>

      <button
        type="button"
        class="ctx-item"
        role="menuitem"
        onclick={() => {
          onIgnoreWord(spellWord);
          onClose();
        }}
      >
        <EyeOff size={13} class="ctx-icon" />
        <span>{s.contextMenu.ignore}</span>
      </button>

      <div class="ctx-sep"></div>
    {/if}

    <button
      type="button"
      class="ctx-item"
      role="menuitem"
      disabled={!canCut}
      onclick={() => {
        onCut();
        onClose();
      }}
    >
      <Scissors size={13} class="ctx-icon" />
      <span>{s.contextMenu.cut}</span>
    </button>

    <button
      type="button"
      class="ctx-item"
      role="menuitem"
      disabled={!canCopy}
      onclick={() => {
        onCopy();
        onClose();
      }}
    >
      <Copy size={13} class="ctx-icon" />
      <span>{s.contextMenu.copy}</span>
    </button>

    <button
      type="button"
      class="ctx-item"
      role="menuitem"
      disabled={!canPaste}
      onclick={() => {
        onPaste();
        onClose();
      }}
    >
      <ClipboardPaste size={13} class="ctx-icon" />
      <span>{s.contextMenu.paste}</span>
    </button>

    <div class="ctx-sep"></div>

    <button
      type="button"
      class="ctx-item"
      role="menuitem"
      disabled={!canSelectAll}
      onclick={() => {
        onSelectAll();
        onClose();
      }}
    >
      <TextSelect size={13} class="ctx-icon" />
      <span>{s.contextMenu.selectAll}</span>
    </button>
  </div>
{/if}

<style>
  .ctx-menu {
    position: fixed;
    z-index: 300;
    min-width: 188px;
    max-width: 260px;
    padding: 5px;
    border-radius: 10px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    box-shadow: var(--shadow-pop);
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .ctx-item {
    display: flex;
    align-items: center;
    gap: 9px;
    width: 100%;
    padding: 7px 10px;
    border: none;
    border-radius: 7px;
    background: transparent;
    color: var(--text-ink);
    font-size: 12.5px;
    text-align: left;
    cursor: pointer;
    transition: background-color 100ms ease, color 100ms ease;
  }

  .ctx-item:hover:not(:disabled) {
    background: var(--bg-hover);
  }

  .ctx-item.suggestion {
    font-weight: 600;
    color: var(--text-ink);
  }

  .ctx-item:disabled {
    opacity: 0.4;
    cursor: default;
  }

  .ctx-status {
    padding: 6px 10px;
    font-size: 12px;
    color: var(--text-muted);
    font-style: italic;
  }

  .ctx-sep {
    height: 1px;
    background: var(--border);
    margin: 4px 6px;
  }

  :global(.ctx-icon) {
    color: var(--text-muted);
    flex-shrink: 0;
  }

  :global(.ctx-icon.accent) {
    color: var(--accent);
  }
</style>
