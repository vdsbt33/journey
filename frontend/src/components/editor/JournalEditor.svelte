<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { Editor } from "@tiptap/core";
  import StarterKit from "@tiptap/starter-kit";
  import {
    TextStyle,
    FontFamily,
    FontSize,
    Color,
  } from "@tiptap/extension-text-style";
  import Highlight from "@tiptap/extension-highlight";
  import TextAlign from "@tiptap/extension-text-align";
  import TaskList from "@tiptap/extension-task-list";
  import TaskItem from "@tiptap/extension-task-item";
  import Placeholder from "@tiptap/extension-placeholder";
  import CharacterCount from "@tiptap/extension-character-count";

  import { JourneyImage, createJourneyAttachment } from "./extensions";
  import {
    JourneySpellcheck,
    recheckSpellcheck as runRecheckSpellcheck,
    replaceSpellRange,
    updateSpellcheckConfig,
  } from "./spellcheckExtension";
  import EditorToolbar from "./EditorToolbar.svelte";
  import { api, type SavedAttachment } from "../../lib/api";
  import { getStrings } from "../../lib/i18n.svelte";
  import type { Locale } from "../../lib/translations";
  import { typewriterAudio } from "../../lib/typewriterAudio";
  import { resolveFontFamily } from "../../lib/fonts";

  export interface EditorPayload {
    contentJson: string;
    contentHtml: string;
    plainText: string;
    wordCount: number;
    hasMedia: boolean;
  }

  let {
    initialJson = "{}",
    defaultFont = "Newsreader",
    defaultFontSize = 18,
    lineHeight = 1.75,
    spellcheck = true,
    language = "en" as Locale,
    customDictionary = [] as string[],
    showToolbar = true,
    onChange,
  }: {
    initialJson: string;
    defaultFont: string;
    defaultFontSize: number;
    lineHeight: number;
    spellcheck: boolean;
    language: Locale;
    customDictionary: string[];
    showToolbar: boolean;
    onChange: (change: { wordCount: number }) => void;
  } = $props();

  let editorEl: HTMLDivElement | null = null;
  let editor = $state<Editor | null>(null);
  let editorVersion = $state(0);

  function parseInitialDoc(raw: string): Record<string, unknown> | string {
    if (!raw || raw === "{}") return "";
    try {
      const parsed = JSON.parse(raw);
      if (parsed && typeof parsed === "object" && parsed.type === "doc") {
        return parsed;
      }
      return "";
    } catch {
      return "";
    }
  }

  export function getSnapshot(): EditorPayload | null {
    if (!editor || editor.isDestroyed) return null;
    const json = editor.getJSON() as Record<string, unknown>;
    const contentJson = JSON.stringify(json);
    const words = editor.storage.characterCount?.words?.() ?? 0;
    return {
      contentJson,
      contentHtml: editor.getHTML(),
      plainText: editor.getText({ blockSeparator: "\n" }),
      wordCount: words,
      hasMedia:
        contentJson.includes('"type":"image"') ||
        contentJson.includes('"type":"journeyAttachment"'),
    };
  }

  function insertSavedAttachment(ed: Editor, att: SavedAttachment) {
    if (att.isImage) {
      ed.chain()
        .focus()
        .setImage({ src: att.url, alt: att.originalName })
        .run();
    } else {
      ed.chain()
        .focus()
        .insertAttachment({
          filename: att.filename,
          originalName: att.originalName,
          url: att.url,
          mimeType: att.mimeType,
          size: att.size,
        })
        .run();
    }
  }

  async function uploadBrowserFile(ed: Editor, file: File) {
    const dataUrl = await new Promise<string>((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = () => resolve(String(reader.result || ""));
      reader.onerror = () => reject(reader.error);
      reader.readAsDataURL(file);
    });
    const saved = await api.uploadAttachmentBase64(
      file.name || "pasted-image.png",
      file.type,
      dataUrl
    );
    if (saved) {
      insertSavedAttachment(ed, saved);
    }
  }

  async function handleInsertImage() {
    if (!editor) return;
    const saved = await api.pickAttachment(true);
    if (saved) insertSavedAttachment(editor, saved);
  }

  async function handleAttachFile() {
    if (!editor) return;
    const saved = await api.pickAttachment(false);
    if (saved) insertSavedAttachment(editor, saved);
  }

  export function focusEditor() {
    editor?.commands.focus("end");
  }

  export function replaceRange(from: number, to: number, text: string) {
    replaceSpellRange(editor, from, to, text);
  }

  export function recheckSpellcheck() {
    runRecheckSpellcheck(editor);
  }

  export function getSelectedText(): string {
    if (!editor) return "";
    const { from, to } = editor.state.selection;
    if (from === to) return "";
    return editor.state.doc.textBetween(from, to, "\n");
  }

  export function deleteSelection() {
    if (!editor) return;
    editor.chain().focus().deleteSelection().run();
  }

  export function insertText(text: string) {
    if (!editor) return;
    editor.chain().focus().insertContent(text).run();
  }

  export function selectAll() {
    if (!editor) return;
    editor.chain().focus().selectAll().run();
  }

  onMount(() => {
    if (!editorEl) return;

    const ed = new Editor({
      element: editorEl,
      content: parseInitialDoc(initialJson),
      extensions: [
        StarterKit.configure({
          link: {
            openOnClick: false,
            autolink: true,
          },
        }),
        TextStyle,
        FontFamily,
        FontSize,
        Color,
        Highlight.configure({ multicolor: true }),
        TextAlign.configure({ types: ["heading", "paragraph"] }),
        TaskList,
        TaskItem.configure({ nested: true }),
        JourneyImage.configure({ inline: false, allowBase64: false }),
        createJourneyAttachment((filename) => {
          void api.openAttachment(filename);
        }),
        Placeholder.configure({
          placeholder: () => getStrings().editor.placeholder,
        }),
        JourneySpellcheck.configure({
          enabled: spellcheck,
          language,
          customDictionary,
        }),
        CharacterCount,
      ],
      editorProps: {
        attributes: {
          class: "journey-editor-content",
          spellcheck: "false",
          lang: language,
        },
        handleDOMEvents: {
          keydown(_view, event) {
            typewriterAudio.playKeyEvent(event);
            return false;
          },
          compositionstart() {
            typewriterAudio.handleCompositionStart();
            return false;
          },
          compositionupdate(_view, event) {
            typewriterAudio.handleCompositionUpdate(event);
            return false;
          },
          compositionend(_view, event) {
            typewriterAudio.handleCompositionEnd(event);
            return false;
          },
          beforeinput(_view, event) {
            typewriterAudio.handleBeforeInput(event);
            return false;
          },
        },
        handlePaste(_view, event) {
          const items = event.clipboardData?.items;
          if (!items) return false;
          const files: File[] = [];
          for (const item of Array.from(items)) {
            if (item.kind === "file") {
              const f = item.getAsFile();
              if (f) files.push(f);
            }
          }
          if (files.length === 0) return false;
          event.preventDefault();
          for (const file of files) {
            void uploadBrowserFile(ed, file);
          }
          return true;
        },
        handleDrop(_view, event) {
          const files = event.dataTransfer?.files;
          if (!files || files.length === 0) return false;
          event.preventDefault();
          for (const file of Array.from(files)) {
            void uploadBrowserFile(ed, file);
          }
          return true;
        },
      },
      onTransaction() {
        editorVersion += 1;
      },
      onUpdate() {
        const words = ed.storage.characterCount?.words?.() ?? 0;
        onChange({ wordCount: words });
      },
    });

    editor = ed;
  });

  $effect(() => {
    const enabled = spellcheck;
    const lang = language;
    const dict = customDictionary;
    if (editor?.view?.dom) {
      editor.view.dom.setAttribute("spellcheck", "false");
      editor.view.dom.setAttribute("lang", lang);
    }
    updateSpellcheckConfig(editor, {
      enabled,
      language: lang,
      customDictionary: dict,
    });
  });

  $effect(() => {
    void language;
    if (editor && !editor.isDestroyed) {
      // Refresh dynamic TipTap Placeholder text when switching locale
      const tr = editor.state.tr.setMeta("addToHistory", false);
      editor.view.dispatch(tr);
    }
  });

  onDestroy(() => {
    editor?.destroy();
    editor = null;
  });
</script>

<div
  class="editor-wrap"
  style="--editor-font-family: {resolveFontFamily(defaultFont)}; --editor-font-size: {defaultFontSize}px; --editor-line-height: {lineHeight};"
>
  {#if showToolbar}
    <EditorToolbar
      {editor}
      version={editorVersion}
      {defaultFont}
      {defaultFontSize}
      onInsertImage={handleInsertImage}
      onAttachFile={handleAttachFile}
    />
  {/if}

  <div bind:this={editorEl}></div>
</div>

<style>
  .editor-wrap {
    width: 100%;
  }
</style>
