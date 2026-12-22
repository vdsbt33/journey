package export

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"journey/internal/attachments"
	"journey/internal/db"
)

const (
	backupSchemaVersion     = 1
	backupAppName           = "journey"
	backupJSONFilename      = "backup.json"
	backupAttachmentsPrefix = "attachments/"
	maxBackupJSONBytes      = 64 << 20 // 64 MiB
	maxTotalAttachmentBytes = 1 << 30  // 1 GiB
)

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// BackupPayload is the versioned JSON backup format for Journey.
type BackupPayload struct {
	SchemaVersion int         `json:"schemaVersion"`
	App           string      `json:"app"`
	ExportedAt    string      `json:"exportedAt"`
	Settings      db.Settings `json:"settings"`
	Entries       []db.Entry  `json:"entries"`
}

// BackupInfo summarizes a backup archive's metadata without extracting or modifying app data.
type BackupInfo struct {
	ExportedAt      string
	EntryCount      int
	AttachmentCount int
}

// JournalToJSON serializes all entries and settings into a versioned JSON backup.
func JournalToJSON(entries []db.Entry, settings db.Settings) ([]byte, error) {
	payload := BackupPayload{
		SchemaVersion: backupSchemaVersion,
		App:           backupAppName,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Settings:      settings,
		Entries:       entries,
	}
	if payload.Entries == nil {
		payload.Entries = []db.Entry{}
	}
	return json.MarshalIndent(payload, "", "  ")
}

// ParseBackupJSON validates and decodes a versioned JSON backup payload.
func ParseBackupJSON(raw []byte) (*BackupPayload, error) {
	payload := BackupPayload{
		Settings: db.DefaultSettings(),
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("invalid backup JSON: %w", err)
	}
	if payload.App != backupAppName {
		return nil, fmt.Errorf("unsupported backup app %q", payload.App)
	}
	if payload.SchemaVersion != backupSchemaVersion {
		return nil, fmt.Errorf("unsupported backup schema version %d", payload.SchemaVersion)
	}
	if payload.Entries == nil {
		payload.Entries = []db.Entry{}
	}
	seenDates := make(map[string]struct{}, len(payload.Entries))
	for i, e := range payload.Entries {
		if !dateRe.MatchString(e.Date) {
			return nil, fmt.Errorf("entry %d has invalid date format %q", i, e.Date)
		}
		if _, err := time.Parse("2006-01-02", e.Date); err != nil {
			return nil, fmt.Errorf("entry %d has invalid calendar date %q: %w", i, e.Date, err)
		}
		if _, dup := seenDates[e.Date]; dup {
			return nil, fmt.Errorf("duplicate entry date %q in backup", e.Date)
		}
		seenDates[e.Date] = struct{}{}
	}
	return &payload, nil
}

func zipMethodForExt(name string) uint16 {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".pdf", ".zip", ".mp4", ".mp3", ".webm":
		return zip.Store
	default:
		return zip.Deflate
	}
}

// WriteBackupZip writes a full Journey backup (.zip containing backup.json and attachments/)
// to destPath atomically via a temporary sibling file. Returns the number of attachments archived.
func WriteBackupZip(destPath string, entries []db.Entry, settings db.Settings, attachmentsDir string) (int, error) {
	jsonBytes, err := JournalToJSON(entries, settings)
	if err != nil {
		return 0, err
	}

	destDir := filepath.Dir(destPath)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return 0, fmt.Errorf("create export dir: %w", err)
	}

	tmpFile, err := os.CreateTemp(destDir, ".journey-backup-*.tmp")
	if err != nil {
		return 0, fmt.Errorf("create temp backup file: %w", err)
	}
	tmpPath := tmpFile.Name()
	committed := false
	defer func() {
		if !committed {
			_ = tmpFile.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	zw := zip.NewWriter(tmpFile)

	jsonHeader := &zip.FileHeader{
		Name:     backupJSONFilename,
		Method:   zip.Deflate,
		Modified: time.Now().UTC(),
	}
	jw, err := zw.CreateHeader(jsonHeader)
	if err != nil {
		return 0, fmt.Errorf("create %s in zip: %w", backupJSONFilename, err)
	}
	if _, err := jw.Write(jsonBytes); err != nil {
		return 0, fmt.Errorf("write %s in zip: %w", backupJSONFilename, err)
	}

	attCount := 0
	if attachmentsDir != "" {
		dirEntries, err := os.ReadDir(attachmentsDir)
		if err != nil && !os.IsNotExist(err) {
			return 0, fmt.Errorf("read attachments dir: %w", err)
		}
		var names []string
		for _, de := range dirEntries {
			if !de.Type().IsRegular() {
				continue
			}
			name := de.Name()
			if !attachments.IsSafeFilename(name) {
				continue
			}
			names = append(names, name)
		}
		sort.Strings(names)

		for _, name := range names {
			fullPath := filepath.Join(attachmentsDir, name)
			info, err := os.Stat(fullPath)
			if err != nil {
				return 0, fmt.Errorf("stat attachment %q: %w", name, err)
			}
			header := &zip.FileHeader{
				Name:     backupAttachmentsPrefix + name,
				Method:   zipMethodForExt(name),
				Modified: info.ModTime(),
			}
			aw, err := zw.CreateHeader(header)
			if err != nil {
				return 0, fmt.Errorf("create attachment %q in zip: %w", name, err)
			}
			src, err := os.Open(fullPath)
			if err != nil {
				return 0, fmt.Errorf("open attachment %q: %w", name, err)
			}
			_, copyErr := io.Copy(aw, src)
			closeErr := src.Close()
			if copyErr != nil {
				return 0, fmt.Errorf("write attachment %q to zip: %w", name, copyErr)
			}
			if closeErr != nil {
				return 0, fmt.Errorf("close attachment %q: %w", name, closeErr)
			}
			attCount++
		}
	}

	if err := zw.Close(); err != nil {
		return 0, fmt.Errorf("finalize backup zip: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return 0, fmt.Errorf("close backup file: %w", err)
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		return 0, fmt.Errorf("commit backup file: %w", err)
	}
	committed = true
	return attCount, nil
}

func readLimited(r io.Reader, limit int64, label string) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", label, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s exceeds maximum allowed size", label)
	}
	return data, nil
}

// InspectBackupFile validates a .zip backup archive and returns summary metadata
// without writing any files to disk.
func InspectBackupFile(srcPath string) (*BackupInfo, error) {
	payload, attCount, err := readBackupZip(srcPath, "")
	if err != nil {
		return nil, err
	}
	return &BackupInfo{
		ExportedAt:      payload.ExportedAt,
		EntryCount:      len(payload.Entries),
		AttachmentCount: attCount,
	}, nil
}

// ReadBackupFile validates a .zip backup archive and extracts any attachments
// into stageAttachmentsDir (when non-empty).
func ReadBackupFile(srcPath string, stageAttachmentsDir string) (*BackupPayload, int, error) {
	return readBackupZip(srcPath, stageAttachmentsDir)
}

func readBackupZip(srcPath string, stageAttachmentsDir string) (*BackupPayload, int, error) {
	zr, err := zip.OpenReader(srcPath)
	if err != nil {
		return nil, 0, fmt.Errorf("open backup zip: %w", err)
	}
	defer zr.Close()

	var payload *BackupPayload
	seenAttachments := make(map[string]struct{})
	var totalAttBytes int64
	attCount := 0

	if stageAttachmentsDir != "" {
		if err := os.MkdirAll(stageAttachmentsDir, 0o755); err != nil {
			return nil, 0, fmt.Errorf("create staging dir: %w", err)
		}
	}

	for _, f := range zr.File {
		name := f.Name
		if name == backupJSONFilename {
			if payload != nil {
				return nil, 0, fmt.Errorf("backup zip contains duplicate %s", backupJSONFilename)
			}
			rc, err := f.Open()
			if err != nil {
				return nil, 0, fmt.Errorf("open %s in zip: %w", backupJSONFilename, err)
			}
			raw, readErr := readLimited(rc, maxBackupJSONBytes, backupJSONFilename)
			closeErr := rc.Close()
			if readErr != nil {
				return nil, 0, readErr
			}
			if closeErr != nil {
				return nil, 0, fmt.Errorf("close %s in zip: %w", backupJSONFilename, closeErr)
			}
			parsed, err := ParseBackupJSON(raw)
			if err != nil {
				return nil, 0, err
			}
			payload = parsed
			continue
		}

		if name == backupAttachmentsPrefix && f.FileInfo().IsDir() {
			continue
		}

		if !strings.HasPrefix(name, backupAttachmentsPrefix) {
			return nil, 0, fmt.Errorf("unexpected file %q in backup zip", name)
		}

		attName := strings.TrimPrefix(name, backupAttachmentsPrefix)
		if attName == "" || strings.ContainsAny(attName, `/\`) || strings.Contains(attName, "..") {
			return nil, 0, fmt.Errorf("invalid attachment path %q in backup zip", name)
		}
		if f.FileInfo().IsDir() {
			return nil, 0, fmt.Errorf("unexpected subdirectory %q in backup zip", name)
		}
		if !attachments.IsSafeFilename(attName) {
			return nil, 0, fmt.Errorf("invalid attachment filename %q in backup zip", attName)
		}
		if _, dup := seenAttachments[attName]; dup {
			return nil, 0, fmt.Errorf("duplicate attachment %q in backup zip", attName)
		}
		seenAttachments[attName] = struct{}{}

		if f.UncompressedSize64 > attachments.MaxAttachmentBytes {
			return nil, 0, fmt.Errorf("attachment %q exceeds maximum size of 25 MB", attName)
		}

		rc, err := f.Open()
		if err != nil {
			return nil, 0, fmt.Errorf("open attachment %q in zip: %w", attName, err)
		}

		if stageAttachmentsDir != "" {
			destPath := filepath.Join(stageAttachmentsDir, attName)
			dst, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				_ = rc.Close()
				return nil, 0, fmt.Errorf("create staged attachment %q: %w", attName, err)
			}
			n, copyErr := io.Copy(dst, io.LimitReader(rc, attachments.MaxAttachmentBytes+1))
			closeDstErr := dst.Close()
			closeRcErr := rc.Close()
			if copyErr != nil {
				return nil, 0, fmt.Errorf("extract attachment %q: %w", attName, copyErr)
			}
			if closeDstErr != nil {
				return nil, 0, fmt.Errorf("close staged attachment %q: %w", attName, closeDstErr)
			}
			if closeRcErr != nil {
				return nil, 0, fmt.Errorf("close zip attachment %q: %w", attName, closeRcErr)
			}
			if n > attachments.MaxAttachmentBytes {
				return nil, 0, fmt.Errorf("attachment %q exceeds maximum size of 25 MB", attName)
			}
			totalAttBytes += n
		} else {
			// Inspect mode: validate actual stream size without writing to disk.
			n, copyErr := io.Copy(io.Discard, io.LimitReader(rc, attachments.MaxAttachmentBytes+1))
			closeRcErr := rc.Close()
			if copyErr != nil {
				return nil, 0, fmt.Errorf("validate attachment %q: %w", attName, copyErr)
			}
			if closeRcErr != nil {
				return nil, 0, fmt.Errorf("close zip attachment %q: %w", attName, closeRcErr)
			}
			if n > attachments.MaxAttachmentBytes {
				return nil, 0, fmt.Errorf("attachment %q exceeds maximum size of 25 MB", attName)
			}
			totalAttBytes += n
		}

		if totalAttBytes > maxTotalAttachmentBytes {
			return nil, 0, fmt.Errorf("backup attachments exceed maximum total size of 1 GB")
		}
		attCount++
	}

	if payload == nil {
		return nil, 0, fmt.Errorf("backup zip is missing %s", backupJSONFilename)
	}
	return payload, attCount, nil
}
