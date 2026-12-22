package db

import (
	"database/sql"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestSaveGetAndEmptyCleanup(t *testing.T) {
	s := openTestStore(t)

	empty, err := s.GetEntry("2026-12-21")
	if err != nil {
		t.Fatalf("GetEntry empty: %v", err)
	}
	if empty.Exists {
		t.Fatalf("expected Exists=false for unwritten day")
	}

	saved, err := s.SaveEntry(SaveEntryRequest{
		Date:        "2026-12-21",
		Title:       "Morning Coffee",
		ContentJSON: `{"type":"doc","content":[]}`,
		ContentHTML: `<p>Quiet morning rain.</p>`,
		PlainText:   "Quiet morning rain.",
		Mood:        "calm",
		Tags:        []string{"#Morning", "coffee", "MORNING", " "},
		WordCount:   3,
	})
	if err != nil {
		t.Fatalf("SaveEntry: %v", err)
	}
	if !saved.Exists {
		t.Fatalf("expected Exists=true")
	}
	wantTags := []string{"coffee", "morning"}
	if !reflect.DeepEqual(saved.Tags, wantTags) {
		t.Fatalf("tags = %v, want %v", saved.Tags, wantTags)
	}

	// Saving completely empty content should remove the entry and orphan tags.
	cleared, err := s.SaveEntry(SaveEntryRequest{
		Date:        "2026-12-21",
		Title:       "   ",
		ContentJSON: "{}",
		PlainText:   "  \n ",
		Tags:        nil,
	})
	if err != nil {
		t.Fatalf("SaveEntry clear: %v", err)
	}
	if cleared.Exists {
		t.Fatalf("expected Exists=false after clearing")
	}
	tags, err := s.ListTags()
	if err != nil {
		t.Fatalf("ListTags: %v", err)
	}
	if len(tags) != 0 {
		t.Fatalf("expected orphan tags to be pruned, got %v", tags)
	}
}

func TestMonthSummaryAndFilters(t *testing.T) {
	s := openTestStore(t)

	_, err := s.SaveEntry(SaveEntryRequest{
		Date:      "2026-12-01",
		Title:     "First Day",
		PlainText: "Starting December strong with café notes.",
		Mood:      "inspired",
		Tags:      []string{"work", "coffee"},
		WordCount: 6,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.SaveEntry(SaveEntryRequest{
		Date:      "2026-12-10",
		Title:     "Cozy Evening",
		PlainText: "Reading by the fireplace tonight.",
		Mood:      "cozy",
		Tags:      []string{"reading"},
		WordCount: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.SaveEntry(SaveEntryRequest{
		Date:      "2026-11-28",
		Title:     "November",
		PlainText: "Previous month entry.",
		Mood:      "calm",
		Tags:      []string{"reading"},
		WordCount: 3,
	})
	if err != nil {
		t.Fatal(err)
	}

	dec, err := s.GetMonthSummary(2026, 12)
	if err != nil {
		t.Fatalf("GetMonthSummary: %v", err)
	}
	if len(dec) != 2 {
		t.Fatalf("dec len = %d, want 2", len(dec))
	}

	filtered, err := s.ListEntries("", "reading", 20, 0)
	if err != nil {
		t.Fatalf("ListEntries tag filter: %v", err)
	}
	if len(filtered) != 2 || filtered[0].Date != "2026-12-10" {
		t.Fatalf("unexpected filtered results: %+v", filtered)
	}
}

func TestFTSSearch(t *testing.T) {
	s := openTestStore(t)

	_, _ = s.SaveEntry(SaveEntryRequest{
		Date:      "2026-12-15",
		Title:     "Morning Espresso",
		PlainText: "Had a wonderful café visit and sketched in my notebook.",
		Mood:      "radiant",
		Tags:      []string{"sketch", "coffee"},
		WordCount: 9,
	})
	_, _ = s.SaveEntry(SaveEntryRequest{
		Date:      "2026-12-16",
		Title:     "Rainy Walk",
		PlainText: "Walked along the river under grey clouds.",
		Mood:      "reflective",
		Tags:      []string{"walk"},
		WordCount: 7,
	})

	// Diacritics + prefix matching
	hits, err := s.SearchEntries("cafe note", "", "", 10)
	if err != nil {
		t.Fatalf("SearchEntries: %v", err)
	}
	if len(hits) != 1 || hits[0].Date != "2026-12-15" {
		t.Fatalf("unexpected hits: %+v", hits)
	}

	// Punctuation-only query should not error
	hits, err = s.SearchEntries("!!! ??? ---", "", "", 10)
	if err != nil {
		t.Fatalf("SearchEntries punctuation: %v", err)
	}
	if len(hits) != 0 {
		t.Fatalf("expected 0 hits for punctuation query, got %d", len(hits))
	}
}

func TestStreaks(t *testing.T) {
	s := openTestStore(t)

	for _, d := range []string{"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-19", "2026-12-20"} {
		_, err := s.SaveEntry(SaveEntryRequest{
			Date:      d,
			PlainText: "Log entry",
			WordCount: 2,
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	// Today (2026-12-21) not written yet, yesterday (2026-12-20) and day before written -> current streak 2
	stats, err := s.GetStats("2026-12-21")
	if err != nil {
		t.Fatalf("GetStats: %v", err)
	}
	if stats.TotalEntries != 6 || stats.TotalWords != 12 {
		t.Fatalf("unexpected totals: %+v", stats)
	}
	if stats.CurrentStreak != 2 || stats.LongestStreak != 4 {
		t.Fatalf("streaks = (cur=%d, long=%d), want (2, 4)", stats.CurrentStreak, stats.LongestStreak)
	}

	// Broken streak when checking two days later
	stats2, err := s.GetStats("2026-12-23")
	if err != nil {
		t.Fatal(err)
	}
	if stats2.CurrentStreak != 0 {
		t.Fatalf("expected broken streak 0, got %d", stats2.CurrentStreak)
	}
}

func TestSettingsPersistence(t *testing.T) {
	s := openTestStore(t)

	def, err := s.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if def.Theme != "light" || def.DefaultFont != "Newsreader" {
		t.Fatalf("unexpected defaults: %+v", def)
	}
	if def.Language != "en" || !def.ShowRecentLogs || len(def.CustomDictionary) != 0 {
		t.Fatalf("unexpected new setting defaults: %+v", def)
	}

	custom := *def
	custom.Theme = "dark"
	custom.TypewriterProfile = "mechanical"
	custom.TypewriterVolume = 0.8
	custom.Language = "pt-BR"
	custom.ShowRecentLogs = false
	custom.CustomDictionary = []string{" Journey ", "Wails", "journey", ""}
	if err := s.SaveSettings(custom); err != nil {
		t.Fatal(err)
	}

	loaded, err := s.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	want := custom
	want.CustomDictionary = []string{"Journey", "Wails"}
	if !reflect.DeepEqual(*loaded, want) {
		t.Fatalf("loaded = %+v, want %+v", loaded, want)
	}

	invalid := *loaded
	invalid.Language = "fr"
	if err := s.SaveSettings(invalid); err != nil {
		t.Fatal(err)
	}
	loaded2, err := s.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if loaded2.Language != "en" {
		t.Fatalf("expected invalid language to normalize to en, got %q", loaded2.Language)
	}
}

func TestPragmasAndUserVersion(t *testing.T) {
	s := openTestStore(t)

	var journalMode string
	if err := s.db.QueryRow(`PRAGMA journal_mode;`).Scan(&journalMode); err != nil {
		t.Fatalf("journal_mode: %v", err)
	}
	if strings.ToLower(journalMode) != "wal" {
		t.Fatalf("journal_mode = %q, want wal", journalMode)
	}

	var syncMode int
	if err := s.db.QueryRow(`PRAGMA synchronous;`).Scan(&syncMode); err != nil {
		t.Fatalf("synchronous: %v", err)
	}
	if syncMode != 1 {
		t.Fatalf("synchronous = %d, want 1 (NORMAL)", syncMode)
	}

	var userVersion int
	if err := s.db.QueryRow(`PRAGMA user_version;`).Scan(&userVersion); err != nil {
		t.Fatalf("user_version: %v", err)
	}
	if userVersion != 1 {
		t.Fatalf("user_version = %d, want 1", userVersion)
	}
}

func TestMigrateFTSRowIDsFromLegacyDB(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	raw, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	raw.SetMaxOpenConns(1)
	if _, err := raw.Exec(schemaSQL); err != nil {
		_ = raw.Close()
		t.Fatalf("apply schemaSQL: %v", err)
	}
	// Seed an entry with a deliberately mismatched entries_fts.rowid and user_version=0.
	if _, err := raw.Exec(`
		INSERT INTO entries (date, title, content_json, content_html, plain_text, mood, word_count, created_at, updated_at)
		VALUES ('2026-12-05', 'Legacy Title', '{}', '<p>hello legacy world</p>', 'hello legacy world', 'calm', 3, '2026-12-05T10:00:00Z', '2026-12-05T10:00:00Z');
		INSERT INTO tags (name) VALUES ('alpha'), ('beta');
		INSERT INTO entry_tags (entry_date, tag_id)
		SELECT '2026-12-05', id FROM tags;
		INSERT INTO entries_fts (rowid, date, title, plain_text, tags_text)
		VALUES (999, '2026-12-05', 'Legacy Title', 'hello legacy world', 'alpha beta');
		PRAGMA user_version = 0;
	`); err != nil {
		_ = raw.Close()
		t.Fatalf("seed legacy db: %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("close legacy db: %v", err)
	}

	s, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open migrated db: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	var userVersion int
	if err := s.db.QueryRow(`PRAGMA user_version;`).Scan(&userVersion); err != nil {
		t.Fatal(err)
	}
	if userVersion != 1 {
		t.Fatalf("user_version = %d, want 1", userVersion)
	}

	var entryRowID, ftsRowID int64
	if err := s.db.QueryRow(`SELECT rowid FROM entries WHERE date = '2026-12-05'`).Scan(&entryRowID); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow(`SELECT rowid FROM entries_fts WHERE date = '2026-12-05'`).Scan(&ftsRowID); err != nil {
		t.Fatal(err)
	}
	if entryRowID != ftsRowID {
		t.Fatalf("fts rowid = %d, want entry rowid %d", ftsRowID, entryRowID)
	}

	// Updating should replace the exact rowid without leaving duplicates.
	if _, err := s.SaveEntry(SaveEntryRequest{
		Date:      "2026-12-05",
		Title:     "Updated Title",
		PlainText: "brand new searchable phrase",
		Mood:      "calm",
		Tags:      []string{"beta", "alpha"},
		WordCount: 4,
	}); err != nil {
		t.Fatalf("SaveEntry after migration: %v", err)
	}
	var ftsCount int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM entries_fts WHERE date = '2026-12-05'`).Scan(&ftsCount); err != nil {
		t.Fatal(err)
	}
	if ftsCount != 1 {
		t.Fatalf("fts row count = %d, want 1", ftsCount)
	}
	oldHits, err := s.SearchEntries("legacy", "", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(oldHits) != 0 {
		t.Fatalf("expected 0 hits for old text, got %+v", oldHits)
	}
	newHits, err := s.SearchEntries("searchable", "", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(newHits) != 1 || newHits[0].Date != "2026-12-05" {
		t.Fatalf("unexpected hits for updated text: %+v", newHits)
	}

	if err := s.DeleteEntry("2026-12-05"); err != nil {
		t.Fatalf("DeleteEntry after migration: %v", err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM entries_fts WHERE date = '2026-12-05'`).Scan(&ftsCount); err != nil {
		t.Fatal(err)
	}
	if ftsCount != 0 {
		t.Fatalf("expected 0 fts rows after delete, got %d", ftsCount)
	}
}

func TestSaveEntryPreservesCreatedAtAndSkipsUnchangedFTS(t *testing.T) {
	s := openTestStore(t)

	first, err := s.SaveEntry(SaveEntryRequest{
		Date:        "2026-12-12",
		Title:       "Focus Day",
		ContentJSON: `{"type":"doc","content":[]}`,
		ContentHTML: `<p>Deep work session.</p>`,
		PlainText:   "Deep work session.",
		Mood:        "calm",
		Tags:        []string{"Work", "focus"},
		WordCount:   3,
	})
	if err != nil {
		t.Fatalf("first SaveEntry: %v", err)
	}
	var rowID1 int64
	if err := s.db.QueryRow(`SELECT rowid FROM entries WHERE date = '2026-12-12'`).Scan(&rowID1); err != nil {
		t.Fatal(err)
	}

	// Update only mood and rich HTML; title, plain_text, and tags stay identical.
	second, err := s.SaveEntry(SaveEntryRequest{
		Date:        "2026-12-12",
		Title:       "Focus Day",
		ContentJSON: `{"type":"doc","content":[{"type":"paragraph"}]}`,
		ContentHTML: `<p><strong>Deep</strong> work session.</p>`,
		PlainText:   "Deep work session.",
		Mood:        "inspired",
		Tags:        []string{"focus", "#WORK"},
		WordCount:   3,
	})
	if err != nil {
		t.Fatalf("second SaveEntry: %v", err)
	}
	if second.CreatedAt != first.CreatedAt {
		t.Fatalf("CreatedAt changed: got %q, want %q", second.CreatedAt, first.CreatedAt)
	}
	var rowID2 int64
	if err := s.db.QueryRow(`SELECT rowid FROM entries WHERE date = '2026-12-12'`).Scan(&rowID2); err != nil {
		t.Fatal(err)
	}
	if rowID2 != rowID1 {
		t.Fatalf("rowid changed: got %d, want %d", rowID2, rowID1)
	}

	fetched, err := s.GetEntry("2026-12-12")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(second.Tags, fetched.Tags) {
		t.Fatalf("returned tags %v != fetched tags %v", second.Tags, fetched.Tags)
	}
	if second.Mood != "inspired" || fetched.Mood != "inspired" {
		t.Fatalf("expected updated mood inspired, got returned=%q fetched=%q", second.Mood, fetched.Mood)
	}

	// FTS search still finds entry by text and tag.
	hits, err := s.SearchEntries("session focus", "", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Date != "2026-12-12" {
		t.Fatalf("unexpected FTS hits: %+v", hits)
	}
}

func TestDeleteEntryNonExistentAndExisting(t *testing.T) {
	s := openTestStore(t)

	if err := s.DeleteEntry("2026-12-29"); err != nil {
		t.Fatalf("DeleteEntry non-existent: %v", err)
	}

	if _, err := s.SaveEntry(SaveEntryRequest{
		Date:      "2026-12-29",
		Title:     "Temp",
		PlainText: "ephemeral note",
		Tags:      []string{"temp"},
		WordCount: 2,
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteEntry("2026-12-29"); err != nil {
		t.Fatalf("DeleteEntry existing: %v", err)
	}
	tags, err := s.ListTags()
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 0 {
		t.Fatalf("expected orphan tags removed, got %v", tags)
	}
	hits, err := s.SearchEntries("ephemeral", "", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("expected FTS row removed, got %+v", hits)
	}
}

func TestLongPlainTextPreviewPrefix(t *testing.T) {
	s := openTestStore(t)

	longText := "   \n\t  " + strings.Repeat("word ", 350)
	if _, err := s.SaveEntry(SaveEntryRequest{
		Date:      "2026-12-18",
		Title:     "Long Entry",
		PlainText: longText,
		WordCount: 350,
	}); err != nil {
		t.Fatal(err)
	}

	wantPreview := makePreview(longText)
	if !strings.HasSuffix(wantPreview, "…") {
		t.Fatalf("expected truncated preview ending in ellipsis, got %q", wantPreview)
	}

	month, err := s.GetMonthSummary(2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	if len(month) != 1 || month[0].Preview != wantPreview {
		t.Fatalf("month preview = %q, want %q", month[0].Preview, wantPreview)
	}

	list, err := s.ListEntries("", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Preview != wantPreview {
		t.Fatalf("list preview = %q, want %q", list[0].Preview, wantPreview)
	}
}

func TestReplaceAllAndRollback(t *testing.T) {
	s := openTestStore(t)

	// Seed existing data that should be completely replaced.
	if _, err := s.SaveEntry(SaveEntryRequest{
		Date:      "2026-11-01",
		Title:     "Old Entry",
		PlainText: "obsolete memory",
		Mood:      "calm",
		Tags:      []string{"oldtag"},
		WordCount: 2,
	}); err != nil {
		t.Fatal(err)
	}
	oldSettings := DefaultSettings()
	oldSettings.Theme = "sepia"
	if err := s.SaveSettings(oldSettings); err != nil {
		t.Fatal(err)
	}

	// ReplaceAll with invalid date must fail and leave existing data untouched.
	if err := s.ReplaceAll([]Entry{
		{Date: "2026-12-01", Title: "Valid"},
		{Date: "not-a-date", Title: "Invalid"},
	}, DefaultSettings()); err == nil {
		t.Fatalf("expected error for invalid date")
	}

	// ReplaceAll with duplicate date must fail and leave existing data untouched.
	if err := s.ReplaceAll([]Entry{
		{Date: "2026-12-01", Title: "First"},
		{Date: "2026-12-01", Title: "Duplicate"},
	}, DefaultSettings()); err == nil {
		t.Fatalf("expected error for duplicate date")
	}

	stillOld, err := s.GetEntry("2026-11-01")
	if err != nil || !stillOld.Exists {
		t.Fatalf("expected existing entry preserved after failed ReplaceAll, got %+v, err=%v", stillOld, err)
	}

	// Valid replacement
	newSettings := DefaultSettings()
	newSettings.Theme = "dark"
	newSettings.Language = "pt-BR"
	newSettings.CustomDictionary = []string{" Journey ", "journey", "Svelte"}
	imported := []Entry{
		{
			Date:        "2026-12-20",
			Title:       "Restored Day",
			ContentJSON: `{"type":"doc","content":[]}`,
			ContentHTML: "<p>Fresh espresso and rain.</p>",
			PlainText:   "Fresh espresso and rain.",
			Mood:        "cozy",
			Tags:        []string{"#Coffee", "rain", "COFFEE"},
			WordCount:   4,
			CreatedAt:   "2026-12-20T10:00:00Z",
			UpdatedAt:   "2026-12-20T12:30:00Z",
		},
	}
	if err := s.ReplaceAll(imported, newSettings); err != nil {
		t.Fatalf("ReplaceAll: %v", err)
	}

	all, err := s.ListAllEntries()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].Date != "2026-12-20" {
		t.Fatalf("unexpected entries after ReplaceAll: %+v", all)
	}
	if all[0].CreatedAt != "2026-12-20T10:00:00Z" || all[0].UpdatedAt != "2026-12-20T12:30:00Z" {
		t.Fatalf("timestamps not preserved: created=%q updated=%q", all[0].CreatedAt, all[0].UpdatedAt)
	}
	if !reflect.DeepEqual(all[0].Tags, []string{"coffee", "rain"}) {
		t.Fatalf("tags = %v, want [coffee rain]", all[0].Tags)
	}

	tags, err := s.ListTags()
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 {
		t.Fatalf("expected only new tags, got %+v", tags)
	}

	oldHits, err := s.SearchEntries("obsolete", "", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(oldHits) != 0 {
		t.Fatalf("expected old FTS row removed, got %+v", oldHits)
	}
	newHits, err := s.SearchEntries("espresso", "", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(newHits) != 1 || newHits[0].Date != "2026-12-20" {
		t.Fatalf("expected new FTS row indexed, got %+v", newHits)
	}

	gotSettings, err := s.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if gotSettings.Theme != "dark" || gotSettings.Language != "pt-BR" || !reflect.DeepEqual(gotSettings.CustomDictionary, []string{"Journey", "Svelte"}) {
		t.Fatalf("unexpected settings after ReplaceAll: %+v", gotSettings)
	}
}
