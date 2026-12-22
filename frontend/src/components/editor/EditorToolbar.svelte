<script lang="ts">
  import type { Editor } from "@tiptap/core";
  import {
    Bold,
    Italic,
    Underline,
    Strikethrough,
    Code,
    Heading1,
    Heading2,
    Heading3,
    List,
    ListOrdered,
    ListTodo,
    Quote,
    Minus,
    AlignLeft,
    AlignCenter,
    AlignRight,
    AlignJustify,
    Highlighter,
    Baseline,
    Link as LinkIcon,
    Image as ImageIcon,
    Paperclip,
    ChevronDown,
  } from "@lucide/svelte";
  import {
    FONT_OPTIONS,
    FONT_SIZES,
    HIGHLIGHT_SWATCHES,
    INK_SWATCHES,
    getFontCategoryLabel,
  } from "../../lib/fonts";
  import { getLocale, getStrings } from "../../lib/i18n.svelte";

  let {
    editor,
    version = 0,
    defaultFont = "Newsreader",
    defaultFontSize = 18,
    onInsertImage,
    onAttachFile,
  }: {
    editor: Editor | null;
    version: number;
    defaultFont: string;
    defaultFontSize: number;
    onInsertImage: () => void;
    onAttachFile: () => void;
  } = $props();

  const s = $derived(getStrings());
  const locale = $derived(getLocale());

  let openMenu = $state<null | "font" | "size" | "color" | "highlight" | "link">(null);
  let linkUrl = $state("");

  function toggleMenu(menu: typeof openMenu) {
    openMenu = openMenu === menu ? null : menu;
    if (menu === "link" && openMenu === "link" && editor) {
      linkUrl = (editor.getAttributes("link").href as string) || "";
    }
  }

  function closeMenus() {
    openMenu = null;
  }

  const activeFontLabel = $derived.by(() => {
    void version;
    const raw = editor?.getAttributes("textStyle").fontFamily as string | undefined;
    if (!raw) return defaultFont;
    const match = FONT_OPTIONS.find((f) => raw.includes(f.label));
    return match ? match.label : defaultFont;
  });

  const activeFontSize = $derived.by(() => {
    void version;
    const raw = editor?.getAttributes("textStyle").fontSize as string | undefined;
    if (!raw) return defaultFontSize;
    const parsed = parseInt(raw, 10);
    return Number.isFinite(parsed) ? parsed : defaultFontSize;
  });

  const activeColor = $derived.by(() => {
    void version;
    return (editor?.getAttributes("textStyle").color as string | undefined) || "";
  });

  function isActive(nameOrAttrs: string | Record<string, unknown>, attrs?: Record<string, unknown>): boolean {
    void version;
    if (!editor) return false;
    if (typeof nameOrAttrs === "string") {
      return editor.isActive(nameOrAttrs, attrs);
    }
    return editor.isActive(nameOrAttrs);
  }

  function applyFont(fontValue: string) {
    if (!editor) return;
    editor.chain().focus().setFontFamily(fontValue).run();
    closeMenus();
  }

  function applySize(size: number) {
    if (!editor) return;
    const clamped = Math.max(10, Math.min(48, size));
    editor.chain().focus().setFontSize(`${clamped}px`).run();
    closeMenus();
  }

  function stepSize(delta: number) {
    if (!editor) return;
    const next = Math.max(10, Math.min(48, activeFontSize + delta));
    editor.chain().focus().setFontSize(`${next}px`).run();
  }

  function applyColor(color: string) {
    if (!editor) return;
    if (!color) {
      editor.chain().focus().unsetColor().run();
    } else {
      editor.chain().focus().setColor(color).run();
    }
    closeMenus();
  }

  function applyHighlight(color: string) {
    if (!editor) return;
    if (!color) {
      editor.chain().focus().unsetHighlight().run();
    } else {
      editor.chain().focus().toggleHighlight({ color }).run();
    }
    closeMenus();
  }

  function applyLink(e: Event) {
    e.preventDefault();
    if (!editor) return;
    const trimmed = linkUrl.trim();
    if (!trimmed) {
      editor.chain().focus().unsetLink().run();
    } else {
      const normalized = /^https?:\/\//i.test(trimmed) ? trimmed : `https://${trimmed}`;
      editor.chain().focus().setLink({ href: normalized }).run();
    }
    closeMenus();
  }
</script>

<svelte:window onclick={closeMenus} />

<div
  class="toolbar"
  role="toolbar"
  aria-label={s.editor.toolbarLabel}
  tabindex="-1"
  onclick={(e) => e.stopPropagation()}
  onkeydown={(e) => {
    if (e.key === "Escape") closeMenus();
  }}
>
  <!-- Font Family -->
  <div class="menu-wrap">
    <button
      type="button"
      class="tb-select"
      title={s.editor.fontFamily}
      onclick={() => toggleMenu("font")}
    >
      <span class="truncate max-w-[110px]">{activeFontLabel}</span>
      <ChevronDown size={13} />
    </button>
    {#if openMenu === "font"}
      <div class="popover w-56 max-h-80 overflow-y-auto">
        {#each FONT_OPTIONS as font}
          <button
            type="button"
            class="menu-item"
            class:selected={activeFontLabel === font.label}
            onclick={() => applyFont(font.value)}
          >
            <span style="font-family: {font.value}; font-size: 15px;">{font.label}</span>
            <span class="menu-hint">{getFontCategoryLabel(font.category, locale)}</span>
          </button>
        {/each}
      </div>
    {/if}
  </div>

  <!-- Font Size -->
  <div class="size-group">
    <button
      type="button"
      class="tb-mini"
      title={s.editor.decreaseFontSize}
      onclick={() => stepSize(-1)}
    >
      −
    </button>
    <div class="menu-wrap">
      <button
        type="button"
        class="tb-size-val"
        title={s.editor.fontSize}
        onclick={() => toggleMenu("size")}
      >
        {activeFontSize}
      </button>
      {#if openMenu === "size"}
        <div class="popover w-24 max-h-64 overflow-y-auto">
          {#each FONT_SIZES as size}
            <button
              type="button"
              class="menu-item"
              class:selected={activeFontSize === size}
              onclick={() => applySize(size)}
            >
              <span>{size} px</span>
            </button>
          {/each}
        </div>
      {/if}
    </div>
    <button
      type="button"
      class="tb-mini"
      title={s.editor.increaseFontSize}
      onclick={() => stepSize(1)}
    >
      +
    </button>
  </div>

  <span class="divider"></span>

  <!-- Headings -->
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("heading", { level: 1 })}
    title={s.editor.heading1}
    onclick={() => editor?.chain().focus().toggleHeading({ level: 1 }).run()}
  >
    <Heading1 size={15} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("heading", { level: 2 })}
    title={s.editor.heading2}
    onclick={() => editor?.chain().focus().toggleHeading({ level: 2 }).run()}
  >
    <Heading2 size={15} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("heading", { level: 3 })}
    title={s.editor.heading3}
    onclick={() => editor?.chain().focus().toggleHeading({ level: 3 }).run()}
  >
    <Heading3 size={15} />
  </button>

  <span class="divider"></span>

  <!-- Inline Styles -->
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("bold")}
    title={s.editor.bold}
    onclick={() => editor?.chain().focus().toggleBold().run()}
  >
    <Bold size={15} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("italic")}
    title={s.editor.italic}
    onclick={() => editor?.chain().focus().toggleItalic().run()}
  >
    <Italic size={15} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("underline")}
    title={s.editor.underline}
    onclick={() => editor?.chain().focus().toggleUnderline().run()}
  >
    <Underline size={15} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("strike")}
    title={s.editor.strikethrough}
    onclick={() => editor?.chain().focus().toggleStrike().run()}
  >
    <Strikethrough size={15} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("code")}
    title={s.editor.inlineCode}
    onclick={() => editor?.chain().focus().toggleCode().run()}
  >
    <Code size={15} />
  </button>

  <!-- Ink Color -->
  <div class="menu-wrap">
    <button
      type="button"
      class="tb-btn"
      title={s.editor.inkColor}
      onclick={() => toggleMenu("color")}
    >
      <span class="color-icon">
        <Baseline size={14} />
        <span
          class="color-bar"
          style="background: {activeColor || 'var(--text-ink)'};"
        ></span>
      </span>
    </button>
    {#if openMenu === "color"}
      <div class="popover p-2.5 w-44">
        <div class="popover-label">{s.editor.inkColor}</div>
        <div class="swatch-grid">
          {#each INK_SWATCHES as sw}
            <button
              type="button"
              class="swatch"
              class:selected={activeColor === sw.value}
              title={s.editor.inkSwatches[sw.key]}
              style="background: {sw.value || 'var(--text-ink)'};"
              onclick={() => applyColor(sw.value)}
            ></button>
          {/each}
        </div>
      </div>
    {/if}
  </div>

  <!-- Highlight -->
  <div class="menu-wrap">
    <button
      type="button"
      class="tb-btn"
      class:active={isActive("highlight")}
      title={s.editor.highlighter}
      onclick={() => toggleMenu("highlight")}
    >
      <Highlighter size={14} />
    </button>
    {#if openMenu === "highlight"}
      <div class="popover p-2.5 w-44">
        <div class="popover-label">{s.editor.highlighter}</div>
        <div class="swatch-grid">
          {#each HIGHLIGHT_SWATCHES as sw}
            <button
              type="button"
              class="swatch"
              title={s.editor.highlightSwatches[sw.key]}
              style="background: {sw.value || 'var(--bg-paper)'};"
              onclick={() => applyHighlight(sw.value)}
            >
              {#if !sw.value}
                <span class="text-[10px] leading-none text-[var(--text-muted)]">×</span>
              {/if}
            </button>
          {/each}
        </div>
      </div>
    {/if}
  </div>

  <span class="divider"></span>

  <!-- Alignment -->
  <button
    type="button"
    class="tb-btn"
    class:active={isActive({ textAlign: "left" })}
    title={s.editor.alignLeft}
    onclick={() => editor?.chain().focus().setTextAlign("left").run()}
  >
    <AlignLeft size={14} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive({ textAlign: "center" })}
    title={s.editor.alignCenter}
    onclick={() => editor?.chain().focus().setTextAlign("center").run()}
  >
    <AlignCenter size={14} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive({ textAlign: "right" })}
    title={s.editor.alignRight}
    onclick={() => editor?.chain().focus().setTextAlign("right").run()}
  >
    <AlignRight size={14} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive({ textAlign: "justify" })}
    title={s.editor.justify}
    onclick={() => editor?.chain().focus().setTextAlign("justify").run()}
  >
    <AlignJustify size={14} />
  </button>

  <span class="divider"></span>

  <!-- Lists & Structure -->
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("bulletList")}
    title={s.editor.bulletList}
    onclick={() => editor?.chain().focus().toggleBulletList().run()}
  >
    <List size={15} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("orderedList")}
    title={s.editor.numberedList}
    onclick={() => editor?.chain().focus().toggleOrderedList().run()}
  >
    <ListOrdered size={15} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("taskList")}
    title={s.editor.checklist}
    onclick={() => editor?.chain().focus().toggleTaskList().run()}
  >
    <ListTodo size={15} />
  </button>
  <button
    type="button"
    class="tb-btn"
    class:active={isActive("blockquote")}
    title={s.editor.quote}
    onclick={() => editor?.chain().focus().toggleBlockquote().run()}
  >
    <Quote size={14} />
  </button>
  <button
    type="button"
    class="tb-btn"
    title={s.editor.divider}
    onclick={() => editor?.chain().focus().setHorizontalRule().run()}
  >
    <Minus size={14} />
  </button>

  <!-- Link -->
  <div class="menu-wrap">
    <button
      type="button"
      class="tb-btn"
      class:active={isActive("link")}
      title={s.editor.link}
      onclick={() => toggleMenu("link")}
    >
      <LinkIcon size={14} />
    </button>
    {#if openMenu === "link"}
      <form class="popover p-2.5 w-64 flex gap-1.5" onsubmit={applyLink}>
        <input
          type="text"
          class="link-input"
          placeholder={s.editor.linkPlaceholder}
          bind:value={linkUrl}
        />
        <button type="submit" class="link-apply">{s.editor.setLink}</button>
      </form>
    {/if}
  </div>

  <span class="divider"></span>

  <!-- Media & Files -->
  <button
    type="button"
    class="tb-btn"
    title={s.editor.insertImage}
    onclick={onInsertImage}
  >
    <ImageIcon size={15} />
  </button>
  <button
    type="button"
    class="tb-btn"
    title={s.editor.attachFile}
    onclick={onAttachFile}
  >
    <Paperclip size={15} />
  </button>
</div>

<style>
  .toolbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 2px;
    padding: 6px 10px;
    border-radius: 12px;
    background: var(--bg-paper);
    border: 1px solid var(--border);
    box-shadow: var(--shadow-paper);
    margin-bottom: 24px;
    position: sticky;
    top: 10px;
    z-index: 20;
  }

  .tb-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    border-radius: 7px;
    border: none;
    background: transparent;
    color: var(--text-secondary);
    cursor: pointer;
    transition: background-color 120ms ease, color 120ms ease, transform 100ms ease;
  }

  .tb-btn:hover {
    background: var(--bg-hover);
    color: var(--text-ink);
  }

  .tb-btn:active {
    transform: scale(0.94);
  }

  .tb-btn.active {
    background: var(--accent-soft);
    color: var(--accent);
  }

  .tb-select {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 28px;
    padding: 0 8px;
    border-radius: 7px;
    border: 1px solid var(--border);
    background: transparent;
    color: var(--text-ink);
    font-size: 12.5px;
    font-weight: 500;
    cursor: pointer;
    transition: background-color 120ms ease, border-color 120ms ease;
  }

  .tb-select:hover {
    background: var(--bg-hover);
    border-color: var(--border-strong);
  }

  .size-group {
    display: inline-flex;
    align-items: center;
    border: 1px solid var(--border);
    border-radius: 7px;
    height: 28px;
    margin-left: 2px;
  }

  .tb-mini {
    width: 22px;
    height: 100%;
    border: none;
    background: transparent;
    color: var(--text-secondary);
    font-size: 14px;
    line-height: 1;
    cursor: pointer;
    border-radius: 6px;
  }

  .tb-mini:hover {
    background: var(--bg-hover);
    color: var(--text-ink);
  }

  .tb-size-val {
    width: 28px;
    height: 100%;
    border: none;
    background: transparent;
    color: var(--text-ink);
    font-size: 12px;
    font-weight: 500;
    font-variant-numeric: tabular-nums;
    cursor: pointer;
  }

  .tb-size-val:hover {
    background: var(--bg-hover);
  }

  .divider {
    width: 1px;
    height: 18px;
    background: var(--border);
    margin: 0 4px;
  }

  .menu-wrap {
    position: relative;
  }

  .popover {
    position: absolute;
    top: calc(100% + 6px);
    left: 0;
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 10px;
    box-shadow: var(--shadow-pop);
    padding: 5px;
    z-index: 50;
  }

  .popover-label {
    font-size: 10.5px;
    font-weight: 600;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--text-muted);
    margin-bottom: 6px;
  }

  .menu-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    padding: 6px 9px;
    border: none;
    border-radius: 6px;
    background: transparent;
    color: var(--text-ink);
    font-size: 12.5px;
    text-align: left;
    cursor: pointer;
  }

  .menu-item:hover {
    background: var(--bg-hover);
  }

  .menu-item.selected {
    background: var(--accent-soft);
    color: var(--accent);
  }

  .menu-hint {
    font-size: 10.5px;
    color: var(--text-muted);
  }

  .color-icon {
    display: flex;
    flex-direction: column;
    align-items: center;
    line-height: 1;
  }

  .color-bar {
    width: 14px;
    height: 2.5px;
    border-radius: 2px;
    margin-top: 1px;
  }

  .swatch-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 6px;
  }

  .swatch {
    width: 28px;
    height: 28px;
    border-radius: 7px;
    border: 1px solid var(--border-strong);
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    transition: transform 110ms ease;
  }

  .swatch:hover {
    transform: scale(1.08);
  }

  .swatch.selected {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .link-input {
    flex: 1;
    min-width: 0;
    height: 28px;
    padding: 0 8px;
    border-radius: 6px;
    border: 1px solid var(--border-strong);
    background: var(--bg-paper);
    color: var(--text-ink);
    font-size: 12.5px;
    outline: none;
  }

  .link-input:focus {
    border-color: var(--accent);
  }

  .link-apply {
    height: 28px;
    padding: 0 10px;
    border: none;
    border-radius: 6px;
    background: var(--accent);
    color: #fff;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
  }

  .link-apply:hover {
    background: var(--accent-hover);
  }
</style>
