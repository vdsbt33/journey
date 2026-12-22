package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	_ "modernc.org/sqlite"
)

const (
	settingsKeyApp       = "app_settings"
	defaultPreviewLen    = 140
	defaultSearchLim     = 50
	previewPlainSQL      = "SUBSTR(LTRIM(plain_text, ' ' || char(9) || char(10) || char(13)), 1, 1024)"
	previewPlainAliasSQL = "SUBSTR(LTRIM(e.plain_text, ' ' || char(9) || char(10) || char(13)), 1, 1024)"
)

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Store wraps the local SQLite database for Journey.
type Store struct {
	db *sql.DB
}

// DefaultDataDir returns $XDG_DATA_HOME/journey or ~/.local/share/journey,
// creating it if it does not yet exist.
func DefaultDataDir() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("get home dir: %w", err)
		}
		base = filepath.Join(home, ".local", "share")
	}
	dir := filepath.Join(base, "journey")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create data dir: %w", err)
	}
	return dir, nil
}

// Open opens (or creates) the SQLite database at dbPath and runs migrations.
func Open(dbPath string) (*Store, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("create db parent dir: %w", err)
		}
	}
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Keep a single connection to avoid SQLITE_BUSY in WAL mode on desktop.
	conn.SetMaxOpenConns(1)
	if err := migrate(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &Store{db: conn}, nil
}

// Close closes the underlying SQLite database.
func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

func validateDate(date string) error {
	if !dateRe.MatchString(date) {
		return fmt.Errorf("invalid date format %q: expected YYYY-MM-DD", date)
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return fmt.Errorf("invalid calendar date %q: %w", date, err)
	}
	return nil
}

func normalizeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, raw := range tags {
		clean := strings.ToLower(strings.TrimSpace(raw))
		clean = strings.TrimPrefix(clean, "#")
		if clean == "" {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	sort.Strings(out)
	return out
}

func makePreview(plain string) string {
	fields := strings.Fields(plain)
	if len(fields) == 0 {
		return ""
	}
	joined := strings.Join(fields, " ")
	runes := []rune(joined)
	if len(runes) <= defaultPreviewLen {
		return joined
	}
	return strings.TrimSpace(string(runes[:defaultPreviewLen])) + "…"
}

func (s *Store) getTagsForDate(date string) ([]string, error) {
	rows, err := s.db.Query(`
		SELECT t.name
		FROM tags t
		JOIN entry_tags et ON et.tag_id = t.id
		WHERE et.entry_date = ?
		ORDER BY t.name ASC
	`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tags = append(tags, name)
	}
	return tags, rows.Err()
}

func (s *Store) getTagsForDates(dates []string) (map[string][]string, error) {
	res := make(map[string][]string, len(dates))
	if len(dates) == 0 {
		return res, nil
	}
	placeholders := make([]string, len(dates))
	args := make([]any, len(dates))
	for i, d := range dates {
		placeholders[i] = "?"
		args[i] = d
		res[d] = []string{}
	}
	query := fmt.Sprintf(`
		SELECT et.entry_date, t.name
		FROM entry_tags et
		JOIN tags t ON t.id = et.tag_id
		WHERE et.entry_date IN (%s)
		ORDER BY t.name ASC
	`, strings.Join(placeholders, ","))
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var date, name string
		if err := rows.Scan(&date, &name); err != nil {
			return nil, err
		}
		res[date] = append(res[date], name)
	}
	return res, rows.Err()
}

func getTagsForDateTx(tx *sql.Tx, date string) ([]string, error) {
	rows, err := tx.Query(`
		SELECT t.name
		FROM tags t
		JOIN entry_tags et ON et.tag_id = t.id
		WHERE et.entry_date = ?
		ORDER BY t.name ASC
	`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tags = append(tags, name)
	}
	return tags, rows.Err()
}

func pruneOrphanTagsTx(tx *sql.Tx) error {
	_, err := tx.Exec(`DELETE FROM tags WHERE id NOT IN (SELECT DISTINCT tag_id FROM entry_tags)`)
	return err
}

// GetEntry returns the journal entry for date, or an empty Entry shell with Exists=false.
func (s *Store) GetEntry(date string) (*Entry, error) {
	if err := validateDate(date); err != nil {
		return nil, err
	}
	var e Entry
	err := s.db.QueryRow(`
		SELECT date, title, content_json, content_html, plain_text, mood, word_count, created_at, updated_at
		FROM entries
		WHERE date = ?
	`, date).Scan(
		&e.Date, &e.Title, &e.ContentJSON, &e.ContentHTML, &e.PlainText,
		&e.Mood, &e.WordCount, &e.CreatedAt, &e.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return &Entry{
			Date:        date,
			ContentJSON: "{}",
			Tags:        []string{},
			Exists:      false,
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get entry %s: %w", date, err)
	}
	tags, err := s.getTagsForDate(date)
	if err != nil {
		return nil, fmt.Errorf("get tags for %s: %w", date, err)
	}
	e.Tags = tags
	e.Exists = true
	return &e, nil
}

// SaveEntry upserts an entry transactionally. If the entry is completely blank
// (no title, text, media, mood, or tags), any existing row is deleted cleanly.
func (s *Store) SaveEntry(req SaveEntryRequest) (*Entry, error) {
	if err := validateDate(req.Date); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(req.Title)
	mood := strings.TrimSpace(req.Mood)
	tags := normalizeTags(req.Tags)
	hasText := strings.TrimSpace(req.PlainText) != ""
	isEmpty := title == "" && !hasText && !req.HasMedia && mood == "" && len(tags) == 0

	if isEmpty {
		if err := s.DeleteEntry(req.Date); err != nil {
			return nil, err
		}
		return &Entry{
			Date:        req.Date,
			ContentJSON: "{}",
			Tags:        []string{},
			Exists:      false,
		}, nil
	}

	contentJSON := req.ContentJSON
	if strings.TrimSpace(contentJSON) == "" {
		contentJSON = "{}"
	}
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var prevTitle, prevPlainText string
	err = tx.QueryRow(`SELECT title, plain_text FROM entries WHERE date = ?`, req.Date).
		Scan(&prevTitle, &prevPlainText)
	isNew := errors.Is(err, sql.ErrNoRows)
	if err != nil && !isNew {
		return nil, fmt.Errorf("lookup existing entry: %w", err)
	}

	var existingTags []string
	if !isNew {
		existingTags, err = getTagsForDateTx(tx, req.Date)
		if err != nil {
			return nil, fmt.Errorf("lookup existing tags: %w", err)
		}
	}

	var rowID int64
	var createdAt string
	err = tx.QueryRow(`
		INSERT INTO entries (date, title, content_json, content_html, plain_text, mood, word_count, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(date) DO UPDATE SET
			title        = excluded.title,
			content_json = excluded.content_json,
			content_html = excluded.content_html,
			plain_text   = excluded.plain_text,
			mood         = excluded.mood,
			word_count   = excluded.word_count,
			updated_at   = excluded.updated_at
		RETURNING rowid, created_at
	`, req.Date, title, contentJSON, req.ContentHTML, req.PlainText, mood, req.WordCount, now, now).
		Scan(&rowID, &createdAt)
	if err != nil {
		return nil, fmt.Errorf("upsert entry: %w", err)
	}

	tagsChanged := isNew || !slices.Equal(existingTags, tags)
	if tagsChanged {
		if !isNew {
			if _, err := tx.Exec(`DELETE FROM entry_tags WHERE entry_date = ?`, req.Date); err != nil {
				return nil, fmt.Errorf("clear entry_tags: %w", err)
			}
		}
		for _, tag := range tags {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO tags (name) VALUES (?)`, tag); err != nil {
				return nil, fmt.Errorf("insert tag %q: %w", tag, err)
			}
			var tagID int64
			if err := tx.QueryRow(`SELECT id FROM tags WHERE name = ?`, tag).Scan(&tagID); err != nil {
				return nil, fmt.Errorf("lookup tag %q: %w", tag, err)
			}
			if _, err := tx.Exec(`INSERT OR IGNORE INTO entry_tags (entry_date, tag_id) VALUES (?, ?)`, req.Date, tagID); err != nil {
				return nil, fmt.Errorf("link tag %q: %w", tag, err)
			}
		}
		if !isNew && len(existingTags) > 0 {
			if err := pruneOrphanTagsTx(tx); err != nil {
				return nil, fmt.Errorf("prune orphan tags: %w", err)
			}
		}
	}

	ftsChanged := isNew || prevTitle != title || prevPlainText != req.PlainText || tagsChanged
	if ftsChanged {
		if !isNew {
			if _, err := tx.Exec(`DELETE FROM entries_fts WHERE rowid = ?`, rowID); err != nil {
				return nil, fmt.Errorf("delete fts row: %w", err)
			}
		}
		if _, err := tx.Exec(
			`INSERT INTO entries_fts (rowid, date, title, plain_text, tags_text) VALUES (?, ?, ?, ?, ?)`,
			rowID, req.Date, title, req.PlainText, strings.Join(tags, " "),
		); err != nil {
			return nil, fmt.Errorf("insert fts row: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit save entry: %w", err)
	}
	return &Entry{
		Date:        req.Date,
		Title:       title,
		ContentJSON: contentJSON,
		ContentHTML: req.ContentHTML,
		PlainText:   req.PlainText,
		Mood:        mood,
		Tags:        tags,
		WordCount:   req.WordCount,
		CreatedAt:   createdAt,
		UpdatedAt:   now,
		Exists:      true,
	}, nil
}

// DeleteEntry removes an entry, its FTS row, and any now-unused tags.
func (s *Store) DeleteEntry(date string) error {
	if err := validateDate(date); err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin delete tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var rowID int64
	err = tx.QueryRow(`SELECT rowid FROM entries WHERE date = ?`, date).Scan(&rowID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lookup entry rowid: %w", err)
	}

	if _, err := tx.Exec(`DELETE FROM entries WHERE date = ?`, date); err != nil {
		return fmt.Errorf("delete entry: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM entries_fts WHERE rowid = ?`, rowID); err != nil {
		return fmt.Errorf("delete fts row: %w", err)
	}
	if err := pruneOrphanTagsTx(tx); err != nil {
		return fmt.Errorf("prune orphan tags: %w", err)
	}
	return tx.Commit()
}

// GetMonthSummary returns summaries for every written entry in the given month.
func (s *Store) GetMonthSummary(year, month int) ([]DaySummary, error) {
	if month < 1 || month > 12 {
		return nil, fmt.Errorf("invalid month %d", month)
	}
	start := fmt.Sprintf("%04d-%02d-01", year, month)
	end := fmt.Sprintf("%04d-%02d-31", year, month)

	rows, err := s.db.Query(fmt.Sprintf(`
		SELECT date, title, %s, mood, word_count, updated_at
		FROM entries
		WHERE date >= ? AND date <= ?
		ORDER BY date ASC
	`, previewPlainSQL), start, end)
	if err != nil {
		return nil, fmt.Errorf("query month summary: %w", err)
	}
	defer rows.Close()

	summaries := []DaySummary{}
	dates := []string{}
	for rows.Next() {
		var ds DaySummary
		var plain string
		if err := rows.Scan(&ds.Date, &ds.Title, &plain, &ds.Mood, &ds.WordCount, &ds.UpdatedAt); err != nil {
			return nil, err
		}
		ds.Preview = makePreview(plain)
		ds.Tags = []string{}
		summaries = append(summaries, ds)
		dates = append(dates, ds.Date)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tagMap, err := s.getTagsForDates(dates)
	if err != nil {
		return nil, err
	}
	for i := range summaries {
		summaries[i].Tags = tagMap[summaries[i].Date]
	}
	return summaries, nil
}

// ListEntries returns entries in reverse chronological order with optional mood/tag filters.
func (s *Store) ListEntries(mood, tag string, limit, offset int) ([]DaySummary, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	mood = strings.TrimSpace(mood)
	tag = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(tag, "#")))

	var conds []string
	var args []any
	if mood != "" {
		conds = append(conds, "e.mood = ?")
		args = append(args, mood)
	}
	if tag != "" {
		conds = append(conds, `EXISTS (
			SELECT 1 FROM entry_tags et
			JOIN tags t ON t.id = et.tag_id
			WHERE et.entry_date = e.date AND t.name = ?
		)`)
		args = append(args, tag)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	args = append(args, limit, offset)

	query := fmt.Sprintf(`
		SELECT e.date, e.title, %s, e.mood, e.word_count, e.updated_at
		FROM entries e
		%s
		ORDER BY e.date DESC
		LIMIT ? OFFSET ?
	`, previewPlainAliasSQL, where)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	defer rows.Close()

	summaries := []DaySummary{}
	dates := []string{}
	for rows.Next() {
		var ds DaySummary
		var plain string
		if err := rows.Scan(&ds.Date, &ds.Title, &plain, &ds.Mood, &ds.WordCount, &ds.UpdatedAt); err != nil {
			return nil, err
		}
		ds.Preview = makePreview(plain)
		ds.Tags = []string{}
		summaries = append(summaries, ds)
		dates = append(dates, ds.Date)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tagMap, err := s.getTagsForDates(dates)
	if err != nil {
		return nil, err
	}
	for i := range summaries {
		summaries[i].Tags = tagMap[summaries[i].Date]
	}
	return summaries, nil
}

// buildFTSQuery converts user input into a safe prefix-matching FTS5 MATCH string.
func buildFTSQuery(raw string) string {
	var tokens []string
	var buf strings.Builder
	flush := func() {
		if buf.Len() > 0 {
			tokens = append(tokens, buf.String()+"*")
			buf.Reset()
		}
	}
	for _, r := range raw {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			buf.WriteRune(unicode.ToLower(r))
		} else {
			flush()
		}
	}
	flush()
	return strings.Join(tokens, " ")
}

// SearchEntries performs FTS5 search with optional tag and mood filters.
func (s *Store) SearchEntries(query, tag, mood string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = defaultSearchLim
	}
	mood = strings.TrimSpace(mood)
	tag = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(tag, "#")))
	trimmedQuery := strings.TrimSpace(query)

	if trimmedQuery == "" {
		entries, err := s.ListEntries(mood, tag, limit, 0)
		if err != nil {
			return nil, err
		}
		results := make([]SearchResult, 0, len(entries))
		for _, e := range entries {
			results = append(results, SearchResult{
				Date:      e.Date,
				Title:     e.Title,
				Snippet:   e.Preview,
				Mood:      e.Mood,
				Tags:      e.Tags,
				WordCount: e.WordCount,
			})
		}
		return results, nil
	}

	ftsExpr := buildFTSQuery(trimmedQuery)
	if ftsExpr == "" {
		return []SearchResult{}, nil
	}

	conds := []string{"entries_fts MATCH ?"}
	args := []any{ftsExpr}
	if mood != "" {
		conds = append(conds, "e.mood = ?")
		args = append(args, mood)
	}
	if tag != "" {
		conds = append(conds, `EXISTS (
			SELECT 1 FROM entry_tags et
			JOIN tags t ON t.id = et.tag_id
			WHERE et.entry_date = e.date AND t.name = ?
		)`)
		args = append(args, tag)
	}
	args = append(args, limit)

	sqlQuery := fmt.Sprintf(`
		SELECT e.date, e.title,
		       snippet(entries_fts, 2, '<mark>', '</mark>', '…', 24),
		       %s, e.mood, e.word_count
		FROM entries_fts
		JOIN entries e ON e.date = entries_fts.date
		WHERE %s
		ORDER BY bm25(entries_fts), e.date DESC
		LIMIT ?
	`, previewPlainAliasSQL, strings.Join(conds, " AND "))

	rows, err := s.db.Query(sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("search entries: %w", err)
	}
	defer rows.Close()

	results := []SearchResult{}
	dates := []string{}
	for rows.Next() {
		var sr SearchResult
		var plain string
		if err := rows.Scan(&sr.Date, &sr.Title, &sr.Snippet, &plain, &sr.Mood, &sr.WordCount); err != nil {
			return nil, err
		}
		if strings.TrimSpace(sr.Snippet) == "" {
			sr.Snippet = makePreview(plain)
		}
		sr.Tags = []string{}
		results = append(results, sr)
		dates = append(dates, sr.Date)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tagMap, err := s.getTagsForDates(dates)
	if err != nil {
		return nil, err
	}
	for i := range results {
		results[i].Tags = tagMap[results[i].Date]
	}
	return results, nil
}

// ListAllEntries returns every entry in chronological order with tags (for export/backup).
func (s *Store) ListAllEntries() ([]Entry, error) {
	rows, err := s.db.Query(`
		SELECT date, title, content_json, content_html, plain_text, mood, word_count, created_at, updated_at
		FROM entries
		ORDER BY date ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list all entries: %w", err)
	}
	defer rows.Close()

	entries := []Entry{}
	dates := []string{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(
			&e.Date, &e.Title, &e.ContentJSON, &e.ContentHTML, &e.PlainText,
			&e.Mood, &e.WordCount, &e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, err
		}
		e.Tags = []string{}
		e.Exists = true
		entries = append(entries, e)
		dates = append(dates, e.Date)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tagMap, err := s.getTagsForDates(dates)
	if err != nil {
		return nil, err
	}
	for i := range entries {
		entries[i].Tags = tagMap[entries[i].Date]
	}
	return entries, nil
}

// ListTags returns all tags ordered by usage count descending, then alphabetically.
func (s *Store) ListTags() ([]TagCount, error) {
	rows, err := s.db.Query(`
		SELECT t.name, COUNT(et.entry_date) AS cnt
		FROM tags t
		JOIN entry_tags et ON et.tag_id = t.id
		GROUP BY t.id, t.name
		ORDER BY cnt DESC, t.name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer rows.Close()

	out := []TagCount{}
	for rows.Next() {
		var tc TagCount
		if err := rows.Scan(&tc.Name, &tc.Count); err != nil {
			return nil, err
		}
		out = append(out, tc)
	}
	return out, rows.Err()
}

// GetStats computes total entries, total words, current streak, and longest streak.
func (s *Store) GetStats(today string) (*JournalStats, error) {
	if err := validateDate(today); err != nil {
		return nil, err
	}
	stats := &JournalStats{}
	if err := s.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(word_count), 0) FROM entries`).
		Scan(&stats.TotalEntries, &stats.TotalWords); err != nil {
		return nil, fmt.Errorf("query totals: %w", err)
	}

	rows, err := s.db.Query(`SELECT date FROM entries ORDER BY date ASC`)
	if err != nil {
		return nil, fmt.Errorf("query entry dates: %w", err)
	}
	defer rows.Close()

	dateSet := make(map[string]struct{})
	var parsed []time.Time
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		t, err := time.Parse("2006-01-02", d)
		if err != nil {
			continue
		}
		dateSet[d] = struct{}{}
		parsed = append(parsed, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Longest streak
	longest, run := 0, 0
	for i, t := range parsed {
		if i == 0 {
			run = 1
		} else {
			diff := int(t.Sub(parsed[i-1]).Hours() / 24)
			if diff == 1 {
				run++
			} else if diff > 1 {
				run = 1
			}
		}
		if run > longest {
			longest = run
		}
	}
	stats.LongestStreak = longest

	// Current streak (count back from today, or yesterday if today isn't written yet)
	todayTime, _ := time.Parse("2006-01-02", today)
	cursor := todayTime
	if _, ok := dateSet[cursor.Format("2006-01-02")]; !ok {
		cursor = cursor.AddDate(0, 0, -1)
	}
	current := 0
	for {
		if _, ok := dateSet[cursor.Format("2006-01-02")]; !ok {
			break
		}
		current++
		cursor = cursor.AddDate(0, 0, -1)
	}
	stats.CurrentStreak = current
	return stats, nil
}

// GetSettings returns the stored user settings, merged with defaults.
func (s *Store) GetSettings() (*Settings, error) {
	defaults := DefaultSettings()
	var raw string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, settingsKeyApp).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return &defaults, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get settings: %w", err)
	}
	if err := json.Unmarshal([]byte(raw), &defaults); err != nil {
		return nil, fmt.Errorf("decode settings: %w", err)
	}
	defaults.Language = normalizeLanguage(defaults.Language)
	defaults.CustomDictionary = normalizeCustomDictionary(defaults.CustomDictionary)
	return &defaults, nil
}

func normalizeLanguage(lang string) string {
	switch lang {
	case "en", "pt-BR":
		return lang
	default:
		return "en"
	}
}

func normalizeCustomDictionary(words []string) []string {
	out := []string{}
	seen := make(map[string]struct{}, len(words))
	for _, w := range words {
		trimmed := strings.TrimSpace(w)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func normalizeSettings(st Settings) Settings {
	if st.DefaultFontSize < 10 || st.DefaultFontSize > 48 {
		st.DefaultFontSize = 18
	}
	if st.LineHeight < 1.1 || st.LineHeight > 3.0 {
		st.LineHeight = 1.75
	}
	if st.TypewriterVolume < 0 {
		st.TypewriterVolume = 0
	}
	if st.TypewriterVolume > 1 {
		st.TypewriterVolume = 1
	}
	st.Language = normalizeLanguage(st.Language)
	st.CustomDictionary = normalizeCustomDictionary(st.CustomDictionary)
	return st
}

// SaveSettings persists user settings as JSON.
func (s *Store) SaveSettings(st Settings) error {
	st = normalizeSettings(st)
	data, err := json.Marshal(st)
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	_, err = s.db.Exec(`
		INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, settingsKeyApp, string(data))
	if err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	return nil
}

// ReplaceAll atomically replaces all entries, tags, FTS5 rows, and settings in a single transaction.
func (s *Store) ReplaceAll(entries []Entry, settings Settings) error {
	seenDates := make(map[string]struct{}, len(entries))
	for i, e := range entries {
		if err := validateDate(e.Date); err != nil {
			return fmt.Errorf("entry %d: %w", i, err)
		}
		if _, dup := seenDates[e.Date]; dup {
			return fmt.Errorf("duplicate entry date %q", e.Date)
		}
		seenDates[e.Date] = struct{}{}
	}

	settings = normalizeSettings(settings)
	settingsData, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin replace all tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, stmt := range []string{
		`DELETE FROM entry_tags`,
		`DELETE FROM tags`,
		`DELETE FROM entries_fts`,
		`DELETE FROM entries`,
		`DELETE FROM settings`,
	} {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("clear table (%s): %w", stmt, err)
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	for _, e := range entries {
		title := strings.TrimSpace(e.Title)
		mood := strings.TrimSpace(e.Mood)
		tags := normalizeTags(e.Tags)
		contentJSON := e.ContentJSON
		if strings.TrimSpace(contentJSON) == "" {
			contentJSON = "{}"
		}
		wordCount := e.WordCount
		if wordCount < 0 {
			wordCount = 0
		}
		createdAt := strings.TrimSpace(e.CreatedAt)
		if createdAt == "" {
			createdAt = now
		}
		updatedAt := strings.TrimSpace(e.UpdatedAt)
		if updatedAt == "" {
			updatedAt = createdAt
		}

		var rowID int64
		if err := tx.QueryRow(`
			INSERT INTO entries (date, title, content_json, content_html, plain_text, mood, word_count, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			RETURNING rowid
		`, e.Date, title, contentJSON, e.ContentHTML, e.PlainText, mood, wordCount, createdAt, updatedAt).
			Scan(&rowID); err != nil {
			return fmt.Errorf("insert entry %q: %w", e.Date, err)
		}

		for _, tag := range tags {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO tags (name) VALUES (?)`, tag); err != nil {
				return fmt.Errorf("insert tag %q: %w", tag, err)
			}
			var tagID int64
			if err := tx.QueryRow(`SELECT id FROM tags WHERE name = ?`, tag).Scan(&tagID); err != nil {
				return fmt.Errorf("lookup tag %q: %w", tag, err)
			}
			if _, err := tx.Exec(`INSERT OR IGNORE INTO entry_tags (entry_date, tag_id) VALUES (?, ?)`, e.Date, tagID); err != nil {
				return fmt.Errorf("link tag %q: %w", tag, err)
			}
		}

		if _, err := tx.Exec(
			`INSERT INTO entries_fts (rowid, date, title, plain_text, tags_text) VALUES (?, ?, ?, ?, ?)`,
			rowID, e.Date, title, e.PlainText, strings.Join(tags, " "),
		); err != nil {
			return fmt.Errorf("insert fts row %q: %w", e.Date, err)
		}
	}

	if _, err := tx.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?)`,
		settingsKeyApp, string(settingsData),
	); err != nil {
		return fmt.Errorf("insert settings: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit replace all: %w", err)
	}
	return nil
}
