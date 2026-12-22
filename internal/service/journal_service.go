package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"journey/internal/attachments"
	"journey/internal/audio"
	"journey/internal/db"
	"journey/internal/export"
)

// BackupPreview describes a selected backup archive before the user confirms importing it.
type BackupPreview struct {
	Path            string `json:"path"`
	Filename        string `json:"filename"`
	ExportedAt      string `json:"exportedAt"`
	EntryCount      int    `json:"entryCount"`
	AttachmentCount int    `json:"attachmentCount"`
}

// ImportResult reports how many entries and attachments were restored.
type ImportResult struct {
	EntryCount      int `json:"entryCount"`
	AttachmentCount int `json:"attachmentCount"`
}

// JournalService exposes Journey's backend API to the Svelte frontend via Wails v3.
type JournalService struct {
	store       *db.Store
	attachments *attachments.Service
	audio       *audio.Player
	dataDir     string
	app         *application.App
	backupMu    sync.Mutex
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

// ExportBackup exports all entries, tags, settings, and attachments as a .zip archive.
// Returns "" if the user cancels the save dialog.
func (s *JournalService) ExportBackup() (string, error) {
	if s.app == nil {
		return "", fmt.Errorf("application not initialized")
	}
	s.backupMu.Lock()
	defer s.backupMu.Unlock()

	ptBR := s.currentLanguage() == "pt-BR"
	title := "Export Full Backup"
	filterLabel := "Journey Backup"
	if ptBR {
		title = "Exportar backup completo"
		filterLabel = "Backup do Journey"
	}
	defaultName := fmt.Sprintf("journey-backup-%s.zip", time.Now().Format("2006-01-02"))
	dest, err := s.app.Dialog.SaveFile().
		SetMessage(title).
		SetFilename(defaultName).
		AddFilter(filterLabel, "*.zip").
		CanCreateDirectories(true).
		PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if dest == "" {
		return "", nil
	}
	if filepath.Ext(dest) == "" {
		dest += ".zip"
	}

	entries, err := s.store.ListAllEntries()
	if err != nil {
		return "", err
	}
	settings, err := s.store.GetSettings()
	if err != nil {
		return "", err
	}
	if _, err := export.WriteBackupZip(dest, entries, *settings, s.attachments.Dir()); err != nil {
		return "", err
	}
	return dest, nil
}

// PickBackupFile opens a native OS file picker for .zip backup archives,
// validates the selected file without modifying local data, and returns preview metadata.
// Returns (nil, nil) if the user cancels the dialog.
func (s *JournalService) PickBackupFile() (*BackupPreview, error) {
	if s.app == nil {
		return nil, fmt.Errorf("application not initialized")
	}
	ptBR := s.currentLanguage() == "pt-BR"
	title := "Import Backup"
	filterLabel := "Journey Backup"
	if ptBR {
		title = "Importar backup"
		filterLabel = "Backup do Journey"
	}
	path, err := s.app.Dialog.OpenFile().
		SetTitle(title).
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter(filterLabel, "*.zip").
		PromptForSingleSelection()
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}
	info, err := export.InspectBackupFile(path)
	if err != nil {
		return nil, err
	}
	return &BackupPreview{
		Path:            path,
		Filename:        filepath.Base(path),
		ExportedAt:      info.ExportedAt,
		EntryCount:      info.EntryCount,
		AttachmentCount: info.AttachmentCount,
	}, nil
}

// ImportBackupFromPath validates and imports a .zip backup archive,
// replacing all current entries, tags, settings, and local attachments.
func (s *JournalService) ImportBackupFromPath(srcPath string) (*ImportResult, error) {
	if strings.TrimSpace(srcPath) == "" {
		return nil, fmt.Errorf("backup path is required")
	}
	s.backupMu.Lock()
	defer s.backupMu.Unlock()

	stagedDir, err := os.MkdirTemp(s.dataDir, ".attachments-import-*")
	if err != nil {
		return nil, fmt.Errorf("create attachment staging dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(stagedDir) }()

	payload, attachmentCount, err := export.ReadBackupFile(srcPath, stagedDir)
	if err != nil {
		return nil, err
	}
	if err := s.store.ReplaceAll(payload.Entries, payload.Settings); err != nil {
		return nil, err
	}
	if _, err := s.attachments.ReplaceAllFromDir(stagedDir); err != nil {
		return nil, err
	}
	return &ImportResult{
		EntryCount:      len(payload.Entries),
		AttachmentCount: attachmentCount,
	}, nil
}
