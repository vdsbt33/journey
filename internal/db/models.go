package db

// Entry represents a single day's continuous journal page.
type Entry struct {
	Date        string   `json:"date"`
	Title       string   `json:"title"`
	ContentJSON string   `json:"contentJson"`
	ContentHTML string   `json:"contentHtml"`
	PlainText   string   `json:"plainText"`
	Mood        string   `json:"mood"`
	Tags        []string `json:"tags"`
	WordCount   int      `json:"wordCount"`
	CreatedAt   string   `json:"createdAt"`
	UpdatedAt   string   `json:"updatedAt"`
	Exists      bool     `json:"exists"`
}

// SaveEntryRequest is the payload sent from the frontend to upsert a day's entry.
type SaveEntryRequest struct {
	Date        string   `json:"date"`
	Title       string   `json:"title"`
	ContentJSON string   `json:"contentJson"`
	ContentHTML string   `json:"contentHtml"`
	PlainText   string   `json:"plainText"`
	Mood        string   `json:"mood"`
	Tags        []string `json:"tags"`
	WordCount   int      `json:"wordCount"`
	HasMedia    bool     `json:"hasMedia"`
}

// DaySummary is a compact representation used by the calendar and archive list.
type DaySummary struct {
	Date      string   `json:"date"`
	Title     string   `json:"title"`
	Preview   string   `json:"preview"`
	Mood      string   `json:"mood"`
	Tags      []string `json:"tags"`
	WordCount int      `json:"wordCount"`
	UpdatedAt string   `json:"updatedAt"`
}

// SearchResult represents a full-text search hit with a highlighted snippet.
type SearchResult struct {
	Date      string   `json:"date"`
	Title     string   `json:"title"`
	Snippet   string   `json:"snippet"`
	Mood      string   `json:"mood"`
	Tags      []string `json:"tags"`
	WordCount int      `json:"wordCount"`
}

// TagCount summarizes how many entries use a given tag.
type TagCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// JournalStats holds aggregate statistics for the journal.
type JournalStats struct {
	TotalEntries  int `json:"totalEntries"`
	TotalWords    int `json:"totalWords"`
	CurrentStreak int `json:"currentStreak"`
	LongestStreak int `json:"longestStreak"`
}

// Settings holds persisted user preferences for Journey.
type Settings struct {
	Theme              string   `json:"theme"`
	DefaultFont        string   `json:"defaultFont"`
	DefaultFontSize    int      `json:"defaultFontSize"`
	LineHeight         float64  `json:"lineHeight"`
	TypewriterEnabled  bool     `json:"typewriterEnabled"`
	TypewriterProfile  string   `json:"typewriterProfile"`
	TypewriterVolume  float64  `json:"typewriterVolume"`
	SidebarOpen       bool     `json:"sidebarOpen"`
	Spellcheck         bool     `json:"spellcheck"`
	Language           string   `json:"language"`
	ShowRecentLogs     bool     `json:"showRecentLogs"`
	CustomDictionary   []string `json:"customDictionary"`
}

// DefaultSettings returns the Warm Paper & Ink defaults.
func DefaultSettings() Settings {
	return Settings{
		Theme:              "light",
		DefaultFont:        "Newsreader",
		DefaultFontSize:    18,
		LineHeight:         1.75,
		TypewriterEnabled:  true,
		TypewriterProfile:  "vintage",
		TypewriterVolume:  0.55,
		SidebarOpen:       true,
		Spellcheck:         true,
		Language:           "en",
		ShowRecentLogs:     true,
		CustomDictionary:   []string{},
	}
}
