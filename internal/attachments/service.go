package attachments

import (
	"encoding/base64"
	"fmt"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"github.com/google/uuid"
)

const MaxAttachmentBytes = 25 * 1024 * 1024 // 25 MB

var safeFilenameRe = regexp.MustCompile(`^[a-zA-Z0-9_-]+\.[a-zA-Z0-9]+$`)

// SavedAttachment describes a file persisted under the local attachments directory.
type SavedAttachment struct {
	Filename     string `json:"filename"`
	OriginalName string `json:"originalName"`
	URL          string `json:"url"`
	MimeType     string `json:"mimeType"`
	Size         int64  `json:"size"`
	IsImage      bool   `json:"isImage"`
}

// Service manages local image and file attachments on disk and serves them over HTTP.
type Service struct {
	dir string
}

// NewService creates an attachments Service backed by dir (created if needed).
func NewService(dir string) (*Service, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create attachments dir: %w", err)
	}
	return &Service{dir: dir}, nil
}

// Dir returns the directory where attachments are stored.
func (s *Service) Dir() string {
	return s.dir
}

// IsSafeFilename reports whether name is a safe flat attachment filename.
func IsSafeFilename(name string) bool {
	return safeFilenameRe.MatchString(name)
}

// ListFiles returns all valid attachment filenames in the service directory, sorted ascending.
func (s *Service) ListFiles() ([]string, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("list attachments dir: %w", err)
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		name := entry.Name()
		if !IsSafeFilename(name) {
			continue
		}
		files = append(files, name)
	}
	sort.Strings(files)
	return files, nil
}

// ReplaceAllFromDir validates all files in stagedDir and atomically swaps them into s.dir.
// stagedDir must live on the same filesystem as s.dir (e.g., sibling inside dataDir).
func (s *Service) ReplaceAllFromDir(stagedDir string) (int, error) {
	entries, err := os.ReadDir(stagedDir)
	if err != nil {
		return 0, fmt.Errorf("read staged attachments dir: %w", err)
	}
	count := 0
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			return 0, fmt.Errorf("invalid staged attachment entry %q: not a regular file", entry.Name())
		}
		if !IsSafeFilename(entry.Name()) {
			return 0, fmt.Errorf("invalid staged attachment filename %q", entry.Name())
		}
		info, err := entry.Info()
		if err != nil {
			return 0, fmt.Errorf("stat staged attachment %q: %w", entry.Name(), err)
		}
		if info.Size() > MaxAttachmentBytes {
			return 0, fmt.Errorf("staged attachment %q exceeds maximum size of 25 MB", entry.Name())
		}
		count++
	}

	parent := filepath.Dir(s.dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return 0, fmt.Errorf("create attachments parent dir: %w", err)
	}

	oldDir, err := os.MkdirTemp(parent, ".attachments-old-*")
	if err != nil {
		return 0, fmt.Errorf("reserve backup dir: %w", err)
	}
	if err := os.Remove(oldDir); err != nil {
		return 0, fmt.Errorf("clear reserved backup dir: %w", err)
	}

	movedOld := false
	if _, err := os.Stat(s.dir); err == nil {
		if err := os.Rename(s.dir, oldDir); err != nil {
			return 0, fmt.Errorf("move current attachments aside: %w", err)
		}
		movedOld = true
	} else if !os.IsNotExist(err) {
		return 0, fmt.Errorf("stat current attachments dir: %w", err)
	}

	if err := os.Rename(stagedDir, s.dir); err != nil {
		if movedOld {
			_ = os.Rename(oldDir, s.dir)
		}
		return 0, fmt.Errorf("install staged attachments dir: %w", err)
	}

	if movedOld {
		_ = os.RemoveAll(oldDir)
	}
	return count, nil
}

func resolveExtension(origName, mimeType string) string {
	ext := strings.ToLower(filepath.Ext(origName))
	if ext != "" && regexp.MustCompile(`^\.[a-z0-9]{1,8}$`).MatchString(ext) {
		return ext
	}
	if mimeType != "" {
		if exts, err := mime.ExtensionsByType(mimeType); err == nil && len(exts) > 0 {
			clean := strings.ToLower(exts[0])
			if clean == ".jpe" || clean == ".jfif" {
				return ".jpg"
			}
			return clean
		}
	}
	return ".bin"
}

func isImageMime(mimeType, ext string) bool {
	if strings.HasPrefix(strings.ToLower(mimeType), "image/") {
		return true
	}
	switch strings.ToLower(ext) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp", ".avif":
		return true
	default:
		return false
	}
}

func (s *Service) writeBytes(origName, mimeType string, data []byte) (*SavedAttachment, error) {
	if int64(len(data)) > MaxAttachmentBytes {
		return nil, fmt.Errorf("attachment exceeds maximum size of 25 MB")
	}
	if mimeType == "" {
		mimeType = mime.TypeByExtension(filepath.Ext(origName))
	}
	if mimeType == "" {
		mimeType = http.DetectContentType(data)
	}
	ext := resolveExtension(origName, mimeType)
	stored := uuid.NewString() + ext
	dest := filepath.Join(s.dir, stored)

	tmp := dest + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return nil, fmt.Errorf("write attachment temp file: %w", err)
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return nil, fmt.Errorf("commit attachment file: %w", err)
	}

	displayName := filepath.Base(origName)
	if displayName == "." || displayName == "/" || displayName == "" {
		displayName = stored
	}

	return &SavedAttachment{
		Filename:     stored,
		OriginalName: displayName,
		URL:          "/attachments/" + stored,
		MimeType:     mimeType,
		Size:         int64(len(data)),
		IsImage:      isImageMime(mimeType, ext),
	}, nil
}

// SaveBase64 decodes base64Data (optionally with a data:...;base64, prefix) and stores it locally.
func (s *Service) SaveBase64(origFilename, mimeType, base64Data string) (*SavedAttachment, error) {
	payload := strings.TrimSpace(base64Data)
	if idx := strings.Index(payload, ","); idx != -1 && strings.HasPrefix(payload, "data:") {
		meta := payload[:idx]
		payload = payload[idx+1:]
		if mimeType == "" {
			if semi := strings.Index(meta, ";"); semi > 5 {
				mimeType = meta[5:semi]
			}
		}
	}
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		raw, err = base64.RawStdEncoding.DecodeString(payload)
		if err != nil {
			return nil, fmt.Errorf("decode base64 attachment: %w", err)
		}
	}
	return s.writeBytes(origFilename, mimeType, raw)
}

// SaveFromFile copies an existing file from disk into the attachments directory.
func (s *Service) SaveFromFile(srcPath string) (*SavedAttachment, error) {
	info, err := os.Stat(srcPath)
	if err != nil {
		return nil, fmt.Errorf("stat source file: %w", err)
	}
	if info.Size() > MaxAttachmentBytes {
		return nil, fmt.Errorf("attachment exceeds maximum size of 25 MB")
	}
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return nil, fmt.Errorf("read source file: %w", err)
	}
	mimeType := mime.TypeByExtension(strings.ToLower(filepath.Ext(srcPath)))
	return s.writeBytes(filepath.Base(srcPath), mimeType, data)
}

func (s *Service) safePath(rawName string) (string, error) {
	cleaned := strings.TrimPrefix(rawName, "/")
	cleaned = strings.TrimPrefix(cleaned, "attachments/")
	cleaned = strings.TrimPrefix(cleaned, "/")
	if !safeFilenameRe.MatchString(cleaned) {
		return "", fmt.Errorf("invalid attachment filename")
	}
	return filepath.Join(s.dir, cleaned), nil
}

// ServeHTTP serves stored attachments safely from disk.
func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	fullPath, err := s.safePath(r.URL.Path)
	if err != nil {
		http.Error(w, "invalid attachment filename", http.StatusBadRequest)
		return
	}
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, fullPath)
}

// OpenExternal opens an attachment with the operating system's default application.
func (s *Service) OpenExternal(filename string) error {
	fullPath, err := s.safePath(filename)
	if err != nil {
		return err
	}
	if _, err := os.Stat(fullPath); err != nil {
		return fmt.Errorf("attachment not found: %w", err)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", fullPath)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", fullPath)
	default:
		cmd = exec.Command("xdg-open", fullPath)
	}
	return cmd.Start()
}
