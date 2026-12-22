package attachments

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveBase64AndServe(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	// Minimal 1x1 PNG bytes
	pngBytes := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	}
	encoded := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)

	saved, err := svc.SaveBase64("sketch.png", "", encoded)
	if err != nil {
		t.Fatalf("SaveBase64: %v", err)
	}
	if !saved.IsImage {
		t.Fatalf("expected IsImage=true")
	}
	if !strings.HasPrefix(saved.URL, "/attachments/") || !strings.HasSuffix(saved.Filename, ".png") {
		t.Fatalf("unexpected saved attachment: %+v", saved)
	}

	// Serve via /attachments/<file>
	req := httptest.NewRequest(http.MethodGet, saved.URL, nil)
	rec := httptest.NewRecorder()
	svc.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("ServeHTTP /attachments/ code = %d, want 200", rec.Code)
	}
	if rec.Body.Len() != len(pngBytes) {
		t.Fatalf("served body len = %d, want %d", rec.Body.Len(), len(pngBytes))
	}

	// Serve via stripped route /<file>
	req2 := httptest.NewRequest(http.MethodGet, "/"+saved.Filename, nil)
	rec2 := httptest.NewRecorder()
	svc.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("ServeHTTP /<file> code = %d, want 200", rec2.Code)
	}
}

func TestSaveFromFile(t *testing.T) {
	srcDir := t.TempDir()
	src := filepath.Join(srcDir, "notes.txt")
	if err := os.WriteFile(src, []byte("hello journey"), 0o644); err != nil {
		t.Fatal(err)
	}

	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	saved, err := svc.SaveFromFile(src)
	if err != nil {
		t.Fatalf("SaveFromFile: %v", err)
	}
	if saved.IsImage {
		t.Fatalf("expected IsImage=false for txt")
	}
	if saved.OriginalName != "notes.txt" || saved.Size != 13 {
		t.Fatalf("unexpected saved: %+v", saved)
	}
}

func TestPathTraversalRejected(t *testing.T) {
	svc, err := NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	for _, bad := range []string{"/../etc/passwd", "/attachments/../secret.txt", "/foo/bar.png", "/noext"} {
		req := httptest.NewRequest(http.MethodGet, bad, nil)
		rec := httptest.NewRecorder()
		svc.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("path %q returned %d, want 400", bad, rec.Code)
		}
	}
}
