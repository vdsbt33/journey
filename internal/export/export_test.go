package export

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"journey/internal/attachments"
	"journey/internal/db"
)

func TestJournalToJSON(t *testing.T) {
	entries := []db.Entry{
		{Date: "2026-12-20", Title: "Day One", PlainText: "Hello", WordCount: 1, Tags: []string{}},
	}
	settings := db.DefaultSettings()
	raw, err := JournalToJSON(entries, settings)
	if err != nil {
		t.Fatalf("JournalToJSON: %v", err)
	}
	var decoded BackupPayload
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("Unmarshal backup: %v", err)
	}
	if decoded.SchemaVersion != 1 || decoded.App != "journey" || len(decoded.Entries) != 1 {
		t.Fatalf("unexpected backup payload: %+v", decoded)
	}
}

func TestWriteInspectAndReadBackupZipRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	attDir := filepath.Join(tmp, "attachments")
	if err := os.MkdirAll(attDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pngBytes := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x01, 0x02}
	txtBytes := []byte("attachment note contents")
	if err := os.WriteFile(filepath.Join(attDir, "photo-1.png"), pngBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(attDir, "note_2.txt"), txtBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	// Ignored file
	if err := os.WriteFile(filepath.Join(attDir, "partial.tmp.bak"), []byte("ignore"), 0o644); err != nil {
		t.Fatal(err)
	}

	entries := []db.Entry{
		{
			Date:        "2026-12-21",
			Title:       "Winter Solstice",
			Mood:        "cozy",
			Tags:        []string{"winter", "reflection"},
			ContentJSON: `{"type":"doc","content":[]}`,
			ContentHTML: `<p>Quiet morning.</p>`,
			PlainText:   "Quiet morning.",
			WordCount:   2,
			CreatedAt:   "2026-12-21T08:00:00Z",
			UpdatedAt:   "2026-12-21T09:00:00Z",
		},
	}
	settings := db.DefaultSettings()
	settings.Theme = "dark"
	settings.Language = "pt-BR"

	zipPath := filepath.Join(tmp, "journey-backup.zip")
	archived, err := WriteBackupZip(zipPath, entries, settings, attDir)
	if err != nil {
		t.Fatalf("WriteBackupZip: %v", err)
	}
	if archived != 2 {
		t.Fatalf("archived = %d, want 2", archived)
	}

	info, err := InspectBackupFile(zipPath)
	if err != nil {
		t.Fatalf("InspectBackupFile: %v", err)
	}
	if info.EntryCount != 1 || info.AttachmentCount != 2 || info.ExportedAt == "" {
		t.Fatalf("unexpected BackupInfo: %+v", info)
	}

	stageDir := filepath.Join(tmp, "staged")
	payload, attCount, err := ReadBackupFile(zipPath, stageDir)
	if err != nil {
		t.Fatalf("ReadBackupFile: %v", err)
	}
	if attCount != 2 || len(payload.Entries) != 1 || payload.Settings.Theme != "dark" || payload.Settings.Language != "pt-BR" {
		t.Fatalf("unexpected restored payload: count=%d payload=%+v", attCount, payload)
	}

	gotPng, err := os.ReadFile(filepath.Join(stageDir, "photo-1.png"))
	if err != nil || !bytes.Equal(gotPng, pngBytes) {
		t.Fatalf("photo-1.png mismatch: err=%v", err)
	}
	gotTxt, err := os.ReadFile(filepath.Join(stageDir, "note_2.txt"))
	if err != nil || !bytes.Equal(gotTxt, txtBytes) {
		t.Fatalf("note_2.txt mismatch: err=%v", err)
	}
}

func writeCustomZip(t *testing.T, path string, files map[string][]byte) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReadBackupValidationErrors(t *testing.T) {
	tmp := t.TempDir()
	validJSON, err := JournalToJSON([]db.Entry{{Date: "2026-12-01", Title: "Ok"}}, db.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}

	// Missing backup.json
	missing := filepath.Join(tmp, "missing.zip")
	writeCustomZip(t, missing, map[string][]byte{"attachments/a.png": []byte("x")})
	if _, err := InspectBackupFile(missing); err == nil {
		t.Errorf("expected error for zip missing backup.json")
	}

	// Zip slip path
	slip := filepath.Join(tmp, "slip.zip")
	writeCustomZip(t, slip, map[string][]byte{
		"backup.json":         validJSON,
		"attachments/../x.sh": []byte("bad"),
	})
	if _, err := InspectBackupFile(slip); err == nil {
		t.Errorf("expected error for zip slip path")
	}

	// Nested attachment directory
	nested := filepath.Join(tmp, "nested.zip")
	writeCustomZip(t, nested, map[string][]byte{
		"backup.json":           validJSON,
		"attachments/sub/a.png": []byte("bad"),
	})
	if _, err := InspectBackupFile(nested); err == nil {
		t.Errorf("expected error for nested attachment path")
	}

	// Unexpected root file
	extra := filepath.Join(tmp, "extra.zip")
	writeCustomZip(t, extra, map[string][]byte{
		"backup.json": validJSON,
		"evil.txt":    []byte("bad"),
	})
	if _, err := InspectBackupFile(extra); err == nil {
		t.Errorf("expected error for unexpected root file")
	}

	// Plain JSON file (no longer supported) must be rejected
	plainJSON := filepath.Join(tmp, "plain.json")
	_ = os.WriteFile(plainJSON, validJSON, 0o644)
	if _, err := InspectBackupFile(plainJSON); err == nil {
		t.Errorf("expected error for plain JSON file")
	}

	// Wrong app / schemaVersion inside zip
	badApp := filepath.Join(tmp, "bad-app.zip")
	writeCustomZip(t, badApp, map[string][]byte{
		"backup.json": []byte(`{"app":"other","schemaVersion":1,"entries":[]}`),
	})
	if _, err := InspectBackupFile(badApp); err == nil {
		t.Errorf("expected error for wrong app")
	}

	badVer := filepath.Join(tmp, "bad-ver.zip")
	writeCustomZip(t, badVer, map[string][]byte{
		"backup.json": []byte(`{"app":"journey","schemaVersion":99,"entries":[]}`),
	})
	if _, err := InspectBackupFile(badVer); err == nil {
		t.Errorf("expected error for unsupported schemaVersion")
	}

	// Duplicate dates inside zip
	dup := filepath.Join(tmp, "dup.zip")
	writeCustomZip(t, dup, map[string][]byte{
		"backup.json": []byte(`{"app":"journey","schemaVersion":1,"entries":[{"date":"2026-12-01"},{"date":"2026-12-01"}]}`),
	})
	if _, err := InspectBackupFile(dup); err == nil {
		t.Errorf("expected error for duplicate entry dates")
	}

	// Corrupt / empty file
	empty := filepath.Join(tmp, "empty.zip")
	_ = os.WriteFile(empty, []byte(""), 0o644)
	if _, err := InspectBackupFile(empty); err == nil {
		t.Errorf("expected error for empty file")
	}

	// Oversized attachment
	oversized := filepath.Join(tmp, "oversized.zip")
	big := make([]byte, attachments.MaxAttachmentBytes+1)
	writeCustomZip(t, oversized, map[string][]byte{
		"backup.json":       validJSON,
		"attachments/a.bin": big,
	})
	if _, err := InspectBackupFile(oversized); err == nil {
		t.Errorf("expected error for oversized attachment")
	}
}
