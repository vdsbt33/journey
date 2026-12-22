# Journey

A satisfying, local-only desktop journaling app for myself. Built with Go, Wails v3, Svelte 5 and SQLite.
Everything stays on your computer. Nothing ever leaves.

![Journey app screenshot](docs/screenshot.jpg)

## Features

- **Rich-text daily pages** with TipTap, 9 bundled fonts, inline formatting, checklists, and distraction-free focus mode
- **Calendar & mood tracking** with 8 moods, custom tags, and writing streak statistics
- **Offline full-text search** powered by SQLite FTS5 with mood and tag filters
- **Local attachments** for embedding images and files directly inside entries
- **Full backup & restore** exporting and importing all entries, tags, settings, and attachments as a single `.zip` archive
- **Typewriter sound profiles** with native Linux audio and Web Audio fallback
- **Offline spellcheck** for English (`en`) and Brazilian Portuguese (`pt-BR`) with a custom dictionary
- **Themes & localization** supporting light/dark themes and `en`/`pt-BR` UI strings

## Data Storage

All journal data stays locally on your machine in `$XDG_DATA_HOME/journey` (defaulting to `~/.local/share/journey`), containing:

- `journal.db` — SQLite database for entries, tags, moods, and settings
- `attachments/` — locally copied images and attached files

## Prerequisites

- **Go** `1.26+`
- **Node.js** `22.12+` (CI uses `24`) and `npm`
- **[Task](https://taskfile.dev/)** `v3`
- **Wails v3 CLI** (`wails3`) for `task dev` and `task bindings`
- **Linux system libraries** (Wails v3 uses GTK 4 + WebKitGTK 6.0):
  - Debian/Ubuntu: `build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev libx11-dev`
- **Windows**: WebView2 runtime (pre-installed on Windows 11 and modern Windows 10)

## Development

```bash
task frontend:ci      # Install frontend dependencies from lockfile
task dev              # Run in Wails development mode
task test             # Run Go tests, svelte-check, and Vitest
task bindings         # Regenerate TypeScript Wails bindings
task build            # Build production binary for the current OS
task build:linux      # Build production Linux binary (bin/journey)
task build:windows    # Build production Windows binary (bin/journey.exe)
task install:desktop  # Install binary and .desktop entry on Linux
task clean            # Remove build outputs
```

## CI/CD & Releases

GitHub Actions (`.github/workflows/ci.yml`) runs tests on every push and pull request to `main`, then builds and uploads `journey-linux-amd64.tar.gz` and `journey-windows-amd64.zip` as workflow artifacts.

Pushing a version tag publishes a GitHub Release with both binaries and `SHA256SUMS.txt`:

```bash
git tag v0.1.0
git push origin v0.1.0
```
