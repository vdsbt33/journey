<script lang="ts">
  import { scale } from "svelte/transition";
  import { Smile, Plus, X, Hash } from "@lucide/svelte";
  import { formatTemplate, getLocale, getStrings } from "../lib/i18n.svelte";
  import { MOODS, getMood, getMoodLabel } from "../lib/moods";

  let {
    mood = "",
    tags = [],
    allTags = [],
    onMoodChange,
    onTagsChange,
    onFilterTag,
  }: {
    mood: string;
    tags: string[];
    allTags: string[];
    onMoodChange: (nextMood: string) => void;
    onTagsChange: (nextTags: string[]) => void;
    onFilterTag: (tag: string) => void;
  } = $props();

  let moodOpen = $state(false);
  let addingTag = $state(false);
  let tagInput = $state("");
  let tagInputEl: HTMLInputElement | null = $state(null);

  const s = $derived(getStrings());
  const locale = $derived(getLocale());
  const activeMood = $derived(getMood(mood));

  const suggestions = $derived.by(() => {
    const q = tagInput.trim().toLowerCase().replace(/^#/, "");
    return allTags
      .filter((t) => !tags.includes(t) && (!q || t.includes(q)))
      .slice(0, 5);
  });

  function pickMood(id: string) {
    onMoodChange(mood === id ? "" : id);
    moodOpen = false;
  }

  function startAddTag() {
    addingTag = true;
    tagInput = "";
    queueMicrotask(() => tagInputEl?.focus());
  }

  function commitTag(raw?: string) {
    const clean = (raw ?? tagInput).trim().toLowerCase().replace(/^#/, "");
    if (clean && !tags.includes(clean)) {
      onTagsChange([...tags, clean]);
    }
    tagInput = "";
    addingTag = false;
  }

  function removeTag(tag: string) {
    onTagsChange(tags.filter((t) => t !== tag));
  }
</script>

<svelte:window onclick={() => (moodOpen = false)} />

<div class="meta-bar">
  <!-- Mood Selector -->
  <div class="mood-wrap" role="presentation" onclick={(e) => e.stopPropagation()}>
    <button
      type="button"
      class="mood-btn"
      style={activeMood
        ? `background: ${activeMood.bg}; color: ${activeMood.color}; border-color: transparent;`
        : ""}
      onclick={() => (moodOpen = !moodOpen)}
    >
      {#if activeMood}
        <span class="mood-dot" style="background: {activeMood.color};"></span>
        <span>{getMoodLabel(activeMood.id, locale)}</span>
      {:else}
        <Smile size={13} />
        <span>{s.moods.mood}</span>
      {/if}
    </button>

    {#if moodOpen}
      <div class="mood-popover" transition:scale={{ start: 0.94, duration: 140 }}>
        {#each MOODS as opt}
          <button
            type="button"
            class="mood-option"
            class:active={mood === opt.id}
            onclick={() => pickMood(opt.id)}
          >
            <span class="mood-dot" style="background: {opt.color};"></span>
            <span>{getMoodLabel(opt.id, locale)}</span>
          </button>
        {/each}
        {#if mood}
          <button
            type="button"
            class="mood-clear"
            onclick={() => pickMood(mood)}
          >
            {s.moods.clearMood}
          </button>
        {/if}
      </div>
    {/if}
  </div>

  <!-- Tags -->
  <div class="tags-wrap">
    {#each tags as tag (tag)}
      <span class="tag-chip" transition:scale={{ start: 0.85, duration: 130 }}>
        <button
          type="button"
          class="tag-label"
          title={formatTemplate(s.tags.filterBy, { tag })}
          onclick={() => onFilterTag(tag)}
        >
          <Hash size={10} />
          {tag}
        </button>
        <button
          type="button"
          class="tag-remove"
          title={s.tags.removeTag}
          onclick={() => removeTag(tag)}
        >
          <X size={10} />
        </button>
      </span>
    {/each}

    {#if addingTag}
      <div class="tag-input-wrap">
        <input
          bind:this={tagInputEl}
          type="text"
          class="tag-input"
          placeholder={s.tags.placeholder}
          bind:value={tagInput}
          onkeydown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              commitTag();
            } else if (e.key === "Escape") {
              addingTag = false;
              tagInput = "";
            }
          }}
          onblur={() => {
            setTimeout(() => commitTag(), 120);
          }}
        />
        {#if suggestions.length > 0}
          <div class="tag-suggestions">
            {#each suggestions as sug}
              <button
                type="button"
                class="tag-sug"
                onmousedown={(e) => {
                  e.preventDefault();
                  commitTag(sug);
                }}
              >
                #{sug}
              </button>
            {/each}
          </div>
        {/if}
      </div>
    {:else}
      <button type="button" class="add-tag-btn" onclick={startAddTag}>
        <Plus size={12} />
        <span>{s.tags.addButton}</span>
      </button>
    {/if}
  </div>
</div>

<style>
  .meta-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-bottom: 20px;
  }

  .mood-wrap {
    position: relative;
  }

  .mood-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 27px;
    padding: 0 10px;
    border-radius: 999px;
    border: 1px dashed var(--border-strong);
    background: transparent;
    color: var(--text-muted);
    font-size: 12px;
    font-weight: 500;
    cursor: pointer;
    transition: all 140ms ease;
  }

  .mood-btn:hover {
    border-color: var(--accent);
    color: var(--text-ink);
  }

  .mood-dot {
    width: 7px;
    height: 7px;
    border-radius: 999px;
    flex-shrink: 0;
  }

  .mood-popover {
    position: absolute;
    top: calc(100% + 6px);
    left: 0;
    width: max-content;
    min-width: 224px;
    max-width: calc(100vw - 32px);
    padding: 6px;
    border-radius: 12px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    box-shadow: var(--shadow-pop);
    display: grid;
    grid-template-columns: repeat(2, minmax(max-content, 1fr));
    gap: 3px 4px;
    z-index: 40;
  }

  .mood-option {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 8px;
    border: none;
    border-radius: 7px;
    background: transparent;
    color: var(--text-ink);
    font-size: 12px;
    cursor: pointer;
    text-align: left;
    white-space: nowrap;
  }

  .mood-option:hover {
    background: var(--bg-hover);
  }

  .mood-option.active {
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 600;
  }

  .mood-clear {
    grid-column: span 2;
    margin-top: 2px;
    padding: 5px;
    border: none;
    border-top: 1px solid var(--border);
    background: transparent;
    color: var(--text-muted);
    font-size: 11px;
    cursor: pointer;
  }

  .mood-clear:hover {
    color: var(--text-ink);
  }

  .tags-wrap {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
  }

  .tag-chip {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    height: 25px;
    padding: 0 6px 0 8px;
    border-radius: 999px;
    background: var(--bg-hover);
    color: var(--text-secondary);
    font-size: 11.5px;
    font-weight: 500;
  }

  .tag-label {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    border: none;
    background: transparent;
    color: inherit;
    cursor: pointer;
    padding: 0;
  }

  .tag-label:hover {
    color: var(--accent);
  }

  .tag-remove {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 15px;
    height: 15px;
    border: none;
    border-radius: 999px;
    background: transparent;
    color: var(--text-muted);
    cursor: pointer;
    padding: 0;
  }

  .tag-remove:hover {
    background: var(--border);
    color: var(--text-ink);
  }

  .add-tag-btn {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    height: 25px;
    padding: 0 8px;
    border-radius: 999px;
    border: 1px dashed transparent;
    background: transparent;
    color: var(--text-muted);
    font-size: 11.5px;
    cursor: pointer;
    transition: all 140ms ease;
  }

  .add-tag-btn:hover {
    border-color: var(--border-strong);
    color: var(--text-ink);
    background: var(--bg-hover);
  }

  .tag-input-wrap {
    position: relative;
  }

  .tag-input {
    width: 96px;
    height: 25px;
    padding: 0 8px;
    border-radius: 999px;
    border: 1px solid var(--accent);
    background: var(--bg-paper);
    color: var(--text-ink);
    font-size: 11.5px;
    outline: none;
  }

  .tag-suggestions {
    position: absolute;
    top: calc(100% + 4px);
    left: 0;
    min-width: 130px;
    padding: 4px;
    border-radius: 8px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    box-shadow: var(--shadow-pop);
    z-index: 40;
  }

  .tag-sug {
    display: block;
    width: 100%;
    padding: 5px 8px;
    border: none;
    border-radius: 5px;
    background: transparent;
    color: var(--text-ink);
    font-size: 12px;
    text-align: left;
    cursor: pointer;
  }

  .tag-sug:hover {
    background: var(--accent-soft);
    color: var(--accent);
  }
</style>
