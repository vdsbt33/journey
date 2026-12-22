<script lang="ts">
  import { fade, scale } from "svelte/transition";
  import {
    X,
    Volume2,
    Download,
    Upload,
    AlertTriangle,
    SlidersHorizontal,
    Palette,
    Keyboard,
    Database,
    Check,
  } from "@lucide/svelte";
  import { api, type BackupPreview, type Settings } from "../lib/api";
  import { FONT_OPTIONS, FONT_SIZES, getFontCategoryLabel } from "../lib/fonts";
  import { formatTemplate, getLocale, getStrings } from "../lib/i18n.svelte";
  import { SUPPORTED_LOCALES } from "../lib/translations";
  import { typewriterAudio, type TypewriterProfile } from "../lib/typewriterAudio";

  let {
    open = false,
    settings,
    dataDir = "",
    onClose,
    onUpdateSettings,
    onBeforeImport,
    onDataImported,
  }: {
    open: boolean;
    settings: Settings;
    dataDir: string;
    onClose: () => void;
    onUpdateSettings: (next: Settings) => void;
    onBeforeImport: () => void;
    onDataImported: () => Promise<void>;
  } = $props();

  let tab = $state<"general" | "appearance" | "sound" | "data">("general");
  let dataStatus = $state("");
  let dataStatusKind = $state<"ok" | "error">("ok");
  let pendingImport = $state<BackupPreview | null>(null);
  let busy = $state(false);

  $effect(() => {
    if (!open) {
      pendingImport = null;
      dataStatus = "";
      dataStatusKind = "ok";
      busy = false;
    }
  });

  const s = $derived(getStrings());
  const locale = $derived(getLocale());

  const THEMES = $derived([
    {
      id: "light" as const,
      label: s.settings.appearance.themes.light.label,
      desc: s.settings.appearance.themes.light.desc,
      canvas: "#FBF8F3",
      ink: "#2C2621",
      accent: "#B85D3B",
    },
    {
      id: "sepia" as const,
      label: s.settings.appearance.themes.sepia.label,
      desc: s.settings.appearance.themes.sepia.desc,
      canvas: "#F2E8D5",
      ink: "#3B2F23",
      accent: "#A24B2C",
    },
    {
      id: "dark" as const,
      label: s.settings.appearance.themes.dark.label,
      desc: s.settings.appearance.themes.dark.desc,
      canvas: "#191715",
      ink: "#EAE3D9",
      accent: "#D47A55",
    },
  ]);

  const PROFILES = $derived<Array<{ id: TypewriterProfile; label: string; desc: string }>>([
    {
      id: "vintage",
      label: s.settings.sound.profiles.vintage.label,
      desc: s.settings.sound.profiles.vintage.desc,
    },
    {
      id: "mechanical",
      label: s.settings.sound.profiles.mechanical.label,
      desc: s.settings.sound.profiles.mechanical.desc,
    },
    {
      id: "soft",
      label: s.settings.sound.profiles.soft.label,
      desc: s.settings.sound.profiles.soft.desc,
    },
  ]);

  function patch(partial: Partial<Settings>) {
    onUpdateSettings({ ...settings, ...partial });
  }

  function testSound() {
    typewriterAudio.setConfig({
      enabled: settings.typewriterEnabled,
      profile: settings.typewriterProfile as TypewriterProfile,
      volume: settings.typewriterVolume,
    });
    typewriterAudio.playSample();
  }

  function switchTab(next: "general" | "appearance" | "sound" | "data") {
    tab = next;
    if (next !== "data") {
      pendingImport = null;
      dataStatus = "";
      dataStatusKind = "ok";
    }
  }

  async function doExportBackup() {
    if (busy) return;
    dataStatus = "";
    pendingImport = null;
    busy = true;
    try {
      const path = await api.exportBackup();
      if (path) {
        dataStatusKind = "ok";
        dataStatus = formatTemplate(s.settings.data.savedTo, { path });
      }
    } catch (err) {
      dataStatusKind = "error";
      dataStatus = formatTemplate(s.settings.data.exportFailed, { error: String(err) });
    } finally {
      busy = false;
    }
  }

  async function startImportBackup() {
    if (busy) return;
    dataStatus = "";
    pendingImport = null;
    busy = true;
    try {
      const preview = await api.pickBackupFile();
      if (preview) {
        pendingImport = preview;
      }
    } catch (err) {
      dataStatusKind = "error";
      dataStatus = formatTemplate(s.settings.data.importFailed, { error: String(err) });
    } finally {
      busy = false;
    }
  }

  function cancelImport() {
    if (busy) return;
    pendingImport = null;
  }

  async function confirmImportBackup() {
    if (busy || !pendingImport) return;
    const target = pendingImport;
    dataStatus = "";
    busy = true;
    try {
      onBeforeImport();
      const result = await api.importBackupFromPath(target.path);
      await onDataImported();
      pendingImport = null;
      dataStatusKind = "ok";
      dataStatus = formatTemplate(s.settings.data.importedSummary, {
        entries: String(result?.entryCount ?? target.entryCount),
        attachments: String(result?.attachmentCount ?? target.attachmentCount),
      });
    } catch (err) {
      dataStatusKind = "error";
      dataStatus = formatTemplate(s.settings.data.importFailed, { error: String(err) });
    } finally {
      busy = false;
    }
  }
</script>

{#if open}
  <div
    class="backdrop"
    role="dialog"
    aria-modal="true"
    aria-label={s.settings.title}
    tabindex="-1"
    transition:fade={{ duration: 150 }}
    onclick={onClose}
    onkeydown={(e) => {
      if (e.key === "Escape") onClose();
    }}
  >
    <div
      class="modal"
      role="document"
      transition:scale={{ start: 0.96, duration: 170 }}
      onclick={(e) => e.stopPropagation()}
      onkeydown={(e) => {
        if (e.key === "Escape") onClose();
      }}
    >
      <div class="modal-head">
        <h2>{s.settings.title}</h2>
        <button type="button" class="close-btn" onclick={onClose}>
          <X size={16} />
        </button>
      </div>

      <div class="tabs">
        <button
          type="button"
          class="tab"
          class:active={tab === "general"}
          onclick={() => switchTab("general")}
        >
          <SlidersHorizontal size={14} /> {s.settings.tabs.general}
        </button>
        <button
          type="button"
          class="tab"
          class:active={tab === "appearance"}
          onclick={() => switchTab("appearance")}
        >
          <Palette size={14} /> {s.settings.tabs.appearance}
        </button>
        <button
          type="button"
          class="tab"
          class:active={tab === "sound"}
          onclick={() => switchTab("sound")}
        >
          <Keyboard size={14} /> {s.settings.tabs.sound}
        </button>
        <button
          type="button"
          class="tab"
          class:active={tab === "data"}
          onclick={() => switchTab("data")}
        >
          <Database size={14} /> {s.settings.tabs.data}
        </button>
      </div>

      <div class="body">
        {#if tab === "general"}
          <div class="section">
            <label class="label" for="app-language">{s.settings.general.language}</label>
            <div class="toggle-desc">{s.settings.general.languageDesc}</div>
            <select
              id="app-language"
              class="select"
              value={settings.language}
              onchange={(e) =>
                patch({ language: (e.currentTarget as HTMLSelectElement).value })}
            >
              {#each SUPPORTED_LOCALES as loc (loc.id)}
                <option value={loc.id}>{loc.label}</option>
              {/each}
            </select>
          </div>

          <label class="toggle-row">
            <div>
              <div class="toggle-title">{s.settings.general.spellcheck}</div>
              <div class="toggle-desc">{s.settings.general.spellcheckDesc}</div>
            </div>
            <input
              type="checkbox"
              class="switch"
              checked={settings.spellcheck}
              onchange={(e) =>
                patch({ spellcheck: (e.currentTarget as HTMLInputElement).checked })}
            />
          </label>

          <label class="toggle-row">
            <div>
              <div class="toggle-title">{s.settings.general.showRecentLogs}</div>
              <div class="toggle-desc">{s.settings.general.showRecentLogsDesc}</div>
            </div>
            <input
              type="checkbox"
              class="switch"
              checked={settings.showRecentLogs}
              onchange={(e) =>
                patch({ showRecentLogs: (e.currentTarget as HTMLInputElement).checked })}
            />
          </label>
        {:else if tab === "appearance"}
          <div class="section">
            <div class="label">{s.settings.appearance.theme}</div>
            <div class="theme-grid">
              {#each THEMES as th (th.id)}
                <button
                  type="button"
                  class="theme-card"
                  class:selected={settings.theme === th.id}
                  onclick={() => patch({ theme: th.id })}
                >
                  <div
                    class="theme-swatch"
                    style="background: {th.canvas}; color: {th.ink};"
                  >
                    <span class="swatch-aa">Aa</span>
                    <span class="swatch-dot" style="background: {th.accent};"></span>
                  </div>
                  <div class="theme-name">
                    <span>{th.label}</span>
                    {#if settings.theme === th.id}
                      <Check size={13} />
                    {/if}
                  </div>
                  <div class="theme-desc">{th.desc}</div>
                </button>
              {/each}
            </div>
          </div>

          <div class="row-grid">
            <div class="section">
              <label class="label" for="default-font">{s.settings.appearance.defaultFont}</label>
              <select
                id="default-font"
                class="select"
                value={settings.defaultFont}
                onchange={(e) => patch({ defaultFont: (e.currentTarget as HTMLSelectElement).value })}
              >
                {#each FONT_OPTIONS as f}
                  <option value={f.label}>
                    {f.label} ({getFontCategoryLabel(f.category, locale)})
                  </option>
                {/each}
              </select>
            </div>

            <div class="section">
              <label class="label" for="default-size">{s.settings.appearance.defaultSize}</label>
              <select
                id="default-size"
                class="select"
                value={settings.defaultFontSize}
                onchange={(e) =>
                  patch({ defaultFontSize: Number((e.currentTarget as HTMLSelectElement).value) })}
              >
                {#each FONT_SIZES as sz}
                  <option value={sz}>{sz} px</option>
                {/each}
              </select>
            </div>
          </div>

          <div class="section">
            <div class="label-row">
              <span class="label">{s.settings.appearance.lineSpacing}</span>
              <span class="val">{settings.lineHeight.toFixed(2)}</span>
            </div>
            <input
              type="range"
              min="1.35"
              max="2.2"
              step="0.05"
              value={settings.lineHeight}
              oninput={(e) =>
                patch({ lineHeight: Number((e.currentTarget as HTMLInputElement).value) })}
            />
          </div>
        {:else if tab === "sound"}
          <label class="toggle-row">
            <div>
              <div class="toggle-title">{s.settings.sound.enable}</div>
              <div class="toggle-desc">{s.settings.sound.enableDesc}</div>
            </div>
            <input
              type="checkbox"
              class="switch"
              checked={settings.typewriterEnabled}
              onchange={(e) =>
                patch({ typewriterEnabled: (e.currentTarget as HTMLInputElement).checked })}
            />
          </label>

          <div class="section">
            <div class="label">{s.settings.sound.profile}</div>
            <div class="profile-grid">
              {#each PROFILES as prof (prof.id)}
                <button
                  type="button"
                  class="profile-card"
                  class:selected={settings.typewriterProfile === prof.id}
                  onclick={() => patch({ typewriterProfile: prof.id })}
                >
                  <div class="prof-name">{prof.label}</div>
                  <div class="prof-desc">{prof.desc}</div>
                </button>
              {/each}
            </div>
          </div>

          <div class="section">
            <div class="label-row">
              <span class="label">{s.settings.sound.volume}</span>
              <span class="val">{Math.round(settings.typewriterVolume * 100)}%</span>
            </div>
            <input
              type="range"
              min="0"
              max="1"
              step="0.05"
              value={settings.typewriterVolume}
              oninput={(e) =>
                patch({ typewriterVolume: Number((e.currentTarget as HTMLInputElement).value) })}
            />
          </div>

          <button type="button" class="test-btn" onclick={testSound}>
            <Volume2 size={15} />
            {s.settings.sound.testButton}
          </button>
        {:else}
          <div class="section">
            <div class="label">{s.settings.data.storageLocation}</div>
            <div class="path-box">{dataDir || "~/.local/share/journey"}</div>
          </div>

          <div class="export-list">
            <button type="button" class="export-btn" disabled={busy} onclick={doExportBackup}>
              <Download size={16} />
              <div>
                <div class="exp-title">{s.settings.data.exportBackupTitle}</div>
                <div class="exp-desc">{s.settings.data.exportBackupDesc}</div>
              </div>
            </button>

            <button type="button" class="export-btn" disabled={busy} onclick={startImportBackup}>
              <Upload size={16} />
              <div>
                <div class="exp-title">{s.settings.data.importBackupTitle}</div>
                <div class="exp-desc">{s.settings.data.importBackupDesc}</div>
              </div>
            </button>
          </div>

          {#if pendingImport}
            <div class="confirm-box" role="alertdialog" aria-labelledby="import-confirm-title">
              <div class="confirm-head">
                <AlertTriangle size={16} />
                <span id="import-confirm-title">{s.settings.data.importConfirmTitle}</span>
              </div>
              <p class="confirm-body">
                {formatTemplate(s.settings.data.importConfirmBody, {
                  filename: pendingImport.filename,
                  entries: String(pendingImport.entryCount),
                  attachments: String(pendingImport.attachmentCount),
                })}
              </p>
              <div class="confirm-actions">
                <button
                  type="button"
                  class="confirm-cancel"
                  disabled={busy}
                  onclick={cancelImport}
                >
                  {s.settings.data.importCancelButton}
                </button>
                <button
                  type="button"
                  class="confirm-danger"
                  disabled={busy}
                  onclick={confirmImportBackup}
                >
                  {busy ? s.settings.data.importing : s.settings.data.importConfirmButton}
                </button>
              </div>
            </div>
          {/if}

          {#if dataStatus}
            <div class="export-status" class:error={dataStatusKind === "error"}>{dataStatus}</div>
          {/if}
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background: rgba(20, 16, 12, 0.42);
    backdrop-filter: blur(4px);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 100;
  }

  .modal {
    width: min(600px, 92vw);
    max-height: 82vh;
    display: flex;
    flex-direction: column;
    border-radius: 16px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    box-shadow: var(--shadow-pop);
    overflow: hidden;
  }

  .modal-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px 20px;
    border-bottom: 1px solid var(--border);
  }

  .modal-head h2 {
    margin: 0;
    font-family: "Newsreader", Georgia, serif;
    font-size: 21px;
    font-weight: 600;
  }

  .close-btn {
    border: none;
    background: transparent;
    color: var(--text-muted);
    cursor: pointer;
    padding: 6px;
    border-radius: 8px;
  }

  .close-btn:hover {
    background: var(--bg-hover);
    color: var(--text-ink);
  }

  .tabs {
    display: flex;
    flex-wrap: nowrap;
    overflow-x: auto;
    gap: 4px;
    padding: 8px 16px;
    border-bottom: 1px solid var(--border);
    background: var(--bg-sidebar);
  }

  .tab {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 7px 11px;
    white-space: nowrap;
    border: none;
    border-radius: 8px;
    background: transparent;
    color: var(--text-secondary);
    font-size: 12.5px;
    font-weight: 500;
    cursor: pointer;
    transition: all 120ms ease;
  }

  .tab:hover {
    background: var(--bg-hover);
    color: var(--text-ink);
  }

  .tab.active {
    background: var(--bg-paper);
    color: var(--accent);
    box-shadow: var(--shadow-paper);
  }

  .body {
    padding: 20px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 18px;
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .label-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .label {
    font-size: 11.5px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--text-muted);
  }

  .val {
    font-size: 12px;
    font-variant-numeric: tabular-nums;
    color: var(--text-secondary);
  }

  .theme-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
  }

  .theme-card {
    padding: 8px;
    border-radius: 12px;
    border: 1.5px solid var(--border);
    background: var(--bg-paper);
    color: var(--text-ink);
    text-align: left;
    cursor: pointer;
    transition: border-color 130ms ease, transform 110ms ease;
  }

  .theme-card:hover {
    border-color: var(--border-strong);
  }

  .theme-card.selected {
    border-color: var(--accent);
  }

  .theme-swatch {
    height: 48px;
    border-radius: 8px;
    border: 1px solid rgba(0, 0, 0, 0.08);
    padding: 6px 10px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 8px;
  }

  .swatch-aa {
    font-family: "Newsreader", Georgia, serif;
    font-size: 20px;
    font-weight: 600;
  }

  .swatch-dot {
    width: 10px;
    height: 10px;
    border-radius: 999px;
  }

  .theme-name {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 12.5px;
    font-weight: 600;
  }

  .theme-desc {
    font-size: 11px;
    color: var(--text-muted);
    margin-top: 2px;
  }

  .row-grid {
    display: grid;
    grid-template-columns: 1.4fr 0.8fr;
    gap: 12px;
  }

  .select {
    height: 36px;
    padding: 0 10px;
    border-radius: 9px;
    border: 1px solid var(--border-strong);
    background: var(--bg-paper);
    color: var(--text-ink);
    font-size: 13px;
    outline: none;
  }

  .select:focus {
    border-color: var(--accent);
  }

  input[type="range"] {
    accent-color: var(--accent);
    width: 100%;
    cursor: pointer;
  }

  .toggle-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 12px 14px;
    border-radius: 11px;
    background: var(--bg-paper);
    border: 1px solid var(--border);
    cursor: pointer;
  }

  .toggle-title {
    font-size: 13.5px;
    font-weight: 600;
    color: var(--text-ink);
  }

  .toggle-desc {
    font-size: 11.5px;
    color: var(--text-muted);
    margin-top: 2px;
  }

  .switch {
    appearance: none;
    width: 38px;
    height: 22px;
    border-radius: 999px;
    background: var(--border-strong);
    position: relative;
    cursor: pointer;
    flex-shrink: 0;
    transition: background-color 150ms ease;
  }

  .switch::after {
    content: "";
    position: absolute;
    top: 3px;
    left: 3px;
    width: 16px;
    height: 16px;
    border-radius: 999px;
    background: #fff;
    transition: transform 150ms ease;
  }

  .switch:checked {
    background: var(--accent);
  }

  .switch:checked::after {
    transform: translateX(16px);
  }

  .profile-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 8px;
  }

  .profile-card {
    padding: 10px;
    border-radius: 10px;
    border: 1.5px solid var(--border);
    background: var(--bg-paper);
    color: var(--text-ink);
    text-align: left;
    cursor: pointer;
  }

  .profile-card.selected {
    border-color: var(--accent);
    background: var(--accent-soft);
  }

  .prof-name {
    font-size: 13px;
    font-weight: 600;
  }

  .prof-desc {
    font-size: 11px;
    color: var(--text-muted);
    margin-top: 3px;
    line-height: 1.35;
  }

  .test-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    height: 38px;
    padding: 0 16px;
    border: none;
    border-radius: 10px;
    background: var(--accent);
    color: #fff;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    align-self: flex-start;
    transition: background-color 120ms ease, transform 100ms ease;
  }

  .test-btn:hover {
    background: var(--accent-hover);
  }

  .test-btn:active {
    transform: scale(0.97);
  }

  .path-box {
    padding: 9px 12px;
    border-radius: 9px;
    background: var(--bg-sidebar);
    border: 1px solid var(--border);
    font-family: "JetBrains Mono", monospace;
    font-size: 12px;
    color: var(--text-secondary);
    word-break: break-all;
    user-select: text;
    -webkit-user-select: text;
    cursor: text;
  }

  .export-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .export-btn {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    padding: 12px 14px;
    border-radius: 11px;
    border: 1px solid var(--border);
    background: var(--bg-paper);
    color: var(--text-ink);
    text-align: left;
    cursor: pointer;
    transition: border-color 130ms ease, background-color 130ms ease;
  }

  .export-btn:hover:not(:disabled) {
    border-color: var(--accent);
    background: var(--accent-soft);
  }

  .export-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .exp-title {
    font-size: 13px;
    font-weight: 600;
  }

  .exp-desc {
    font-size: 11.5px;
    color: var(--text-muted);
    margin-top: 2px;
  }

  .confirm-box {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 12px 14px;
    border-radius: 11px;
    border: 1px solid #c94c38;
    background: rgba(201, 76, 56, 0.08);
  }

  .confirm-head {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 13px;
    font-weight: 600;
    color: #b43b28;
  }

  .confirm-body {
    margin: 0;
    font-size: 12px;
    line-height: 1.45;
    color: var(--text-ink);
  }

  .confirm-actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 2px;
  }

  .confirm-cancel,
  .confirm-danger {
    height: 32px;
    padding: 0 12px;
    border-radius: 8px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    transition: opacity 120ms ease, background-color 120ms ease;
  }

  .confirm-cancel {
    border: 1px solid var(--border-strong);
    background: var(--bg-paper);
    color: var(--text-ink);
  }

  .confirm-danger {
    border: none;
    background: #b43b28;
    color: #fff;
  }

  .confirm-cancel:disabled,
  .confirm-danger:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .export-status {
    font-size: 12px;
    color: var(--accent);
    padding: 8px 12px;
    border-radius: 8px;
    background: var(--accent-soft);
    word-break: break-all;
    user-select: text;
    -webkit-user-select: text;
    cursor: text;
  }

  .export-status.error {
    color: #b43b28;
    background: rgba(201, 76, 56, 0.1);
  }
</style>
