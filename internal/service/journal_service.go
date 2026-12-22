package service

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"journey/internal/attachments"
	"journey/internal/audio"
	"journey/internal/db"
	"journey/internal/export"
)

// JournalService exposes Journey's backend API to the Svelte frontend via Wails v3.
type JournalService struct {
	store       *db.Store
	attachments *attachments.Service
	audio       *audio.Player
	dataDir     string
	app         *application.App
}

// NewJournalService constructs a JournalService backed by store, attachmentsSvc, and audioPlayer.
func NewJournalService(store *db.Store, attachmentsSvc *attachments.Service, audioPlayer *audio.Player, dataDir string) *JournalService {
	return &JournalService{
		store:       store,
		attachments: attachmentsSvc,
		audio:       audioPlayer,
		dataDir:     dataDir,
	}
}

// SetApp attaches the Wails application instance so native OS dialogs can be invoked.
func (s *JournalService) SetApp(app *application.App) {
	s.app = app
}

// ServiceShutdown closes the audio player and SQLite database gracefully when the app exits.
func (s *JournalService) ServiceShutdown() error {
	if s.audio != nil {
		_ = s.audio.Close()
	}
	if s.store != nil {
		return s.store.Close()
	}
	return nil
}

// HasNativeAudio reports whether the Go backend can play typewriter sounds natively.
func (s *JournalService) HasNativeAudio() bool {
	return s.audio != nil && s.audio.Available()
}

// PlayTypewriterKey synthesizes and plays a typewriter keystroke on the native audio backend.
func (s *JournalService) PlayTypewriterKey(kind string, profile string, volume float64) {
	if s.audio != nil {
		s.audio.Play(kind, profile, volume)
	}
}

// GetDataDir returns the local folder where journal.db and attachments are stored.
func (s *JournalService) GetDataDir() string {
	return s.dataDir
}

func (s *JournalService) GetEntry(date string) (*db.Entry, error) {
	return s.store.GetEntry(date)
}

func (s *JournalService) SaveEntry(req db.SaveEntryRequest) (*db.Entry, error) {
	return s.store.SaveEntry(req)
}

func (s *JournalService) DeleteEntry(date string) error {
	return s.store.DeleteEntry(date)
}

func (s *JournalService) GetMonthSummary(year, month int) ([]db.DaySummary, error) {
	return s.store.GetMonthSummary(year, month)
}

func (s *JournalService) ListEntries(mood, tag string, limit, offset int) ([]db.DaySummary, error) {
	return s.store.ListEntries(mood, tag, limit, offset)
}

func (s *JournalService) SearchEntries(query, tag, mood string) ([]db.SearchResult, error) {
	return s.store.SearchEntries(query, tag, mood, 50)
}

func (s *JournalService) ListTags() ([]db.TagCount, error) {
	return s.store.ListTags()
}

func (s *JournalService) GetStats(today string) (*db.JournalStats, error) {
	return s.store.GetStats(today)
}

func (s *JournalService) GetSettings() (*db.Settings, error) {
	return s.store.GetSettings()
}

func (s *JournalService) SaveSettings(settings db.Settings) (*db.Settings, error) {
	if err := s.store.SaveSettings(settings); err != nil {
		return nil, err
	}
	return s.store.GetSettings()
}

func (s *JournalService) UploadAttachmentBase64(origName, mimeType, base64Data string) (*attachments.SavedAttachment, error) {
	return s.attachments.SaveBase64(origName, mimeType, base64Data)
}

func (s *JournalService) currentLanguage() string {
	settings, err := s.store.GetSettings()
	if err != nil || settings == nil {
		return "en"
	}
	if settings.Language == "pt-BR" {
		return "pt-BR"
	}
	return "en"
}

// PickAttachment opens a native OS file picker and stores the chosen file locally.
// Returns (nil, nil) if the user cancels the dialog.
func (s *JournalService) PickAttachment(imagesOnly bool) (*attachments.SavedAttachment, error) {
	if s.app == nil {
		return nil, fmt.Errorf("application not initialized")
	}
	ptBR := s.currentLanguage() == "pt-BR"
	dialog := s.app.Dialog.OpenFile().
		CanChooseFiles(true).
		CanChooseDirectories(false)
	if imagesOnly {
		title := "Insert Image"
		filterLabel := "Images"
		if ptBR {
			title = "Inserir imagem"
			filterLabel = "Imagens"
		}
		dialog.SetTitle(title).
			AddFilter(filterLabel, "*.png;*.jpg;*.jpeg;*.gif;*.webp;*.svg;*.avif")
	} else {
		title := "Attach File"
		if ptBR {
			title = "Anexar arquivo"
		}
		dialog.SetTitle(title)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}
	return s.attachments.SaveFromFile(path)
}

func (s *JournalService) OpenAttachment(filename string) error {
	return s.attachments.OpenExternal(filename)
}

func (s *JournalService) saveWithDialog(title, defaultFilename, filterLabel, filterPattern string, content []byte) (string, error) {
	if s.app == nil {
		return "", fmt.Errorf("application not initialized")
	}
	dest, err := s.app.Dialog.SaveFile().
		SetMessage(title).
		SetFilename(defaultFilename).
		AddFilter(filterLabel, filterPattern).
		CanCreateDirectories(true).
		PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if dest == "" {
		return "", nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", fmt.Errorf("create export dir: %w", err)
	}
	if err := os.WriteFile(dest, content, 0o644); err != nil {
		return "", fmt.Errorf("write export file: %w", err)
	}
	return dest, nil
}

// ExportDayMarkdown exports a single day's entry as a Markdown file via native Save dialog.
func (s *JournalService) ExportDayMarkdown(date string) (string, error) {
	entry, err := s.store.GetEntry(date)
	if err != nil {
		return "", err
	}
	md := export.EntryToMarkdown(*entry)
	title := "Export Day as Markdown"
	if s.currentLanguage() == "pt-BR" {
		title = "Exportar dia como Markdown"
	}
	return s.saveWithDialog(
		title,
		"journey-"+date+".md",
		"Markdown",
		"*.md",
		[]byte(md),
	)
}

// ExportAllMarkdown exports all entries chronologically as a Markdown file.
func (s *JournalService) ExportAllMarkdown() (string, error) {
	entries, err := s.store.ListAllEntries()
	if err != nil {
		return "", err
	}
	md := export.JournalToMarkdown(entries)
	title := "Export All Logs as Markdown"
	if s.currentLanguage() == "pt-BR" {
		title = "Exportar todos os registros como Markdown"
	}
	return s.saveWithDialog(
		title,
		"journey-export.md",
		"Markdown",
		"*.md",
		[]byte(md),
	)
}

// ExportBackupJSON exports all entries and settings as a versioned JSON backup.
func (s *JournalService) ExportBackupJSON() (string, error) {
	entries, err := s.store.ListAllEntries()
	if err != nil {
		return "", err
	}
	settings, err := s.store.GetSettings()
	if err != nil {
		return "", err
	}
	raw, err := export.JournalToJSON(entries, *settings)
	if err != nil {
		return "", err
	}
	title := "Export Full JSON Backup"
	if s.currentLanguage() == "pt-BR" {
		title = "Exportar backup completo em JSON"
	}
	return s.saveWithDialog(
		title,
		"journey-backup.json",
		"JSON",
		"*.json",
		raw,
	)
}
