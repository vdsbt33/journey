package export

import (
	"encoding/json"
	"strings"
	"testing"

	"journey/internal/db"
)

func TestEntryToMarkdown(t *testing.T) {
	entry := db.Entry{
		Date:      "2026-12-21",
		Title:     "Winter Solstice",
		Mood:      "cozy",
		Tags:      []string{"reflection", "winter"},
		WordCount: 18,
		ContentHTML: `<h2>Morning</h2><p>Tea with <strong>honey</strong> and <em>cinnamon</em>.</p>` +
			`<blockquote>Quiet pages heal the mind.</blockquote>` +
			`<ul data-type="taskList"><li data-type="taskItem" data-checked="true"><label><input type="checkbox"></label><div><p>Write entry</p></div></li>` +
			`<li data-type="taskItem" data-checked="false"><label><input type="checkbox"></label><div><p>Go for a walk</p></div></li></ul>` +
			`<img src="/attachments/abc.png" data-caption="Window view" />` +
			`<div data-type="journey-attachment" data-original-name="notes.pdf" data-url="/attachments/def.pdf"></div>`,
	}

	md := EntryToMarkdown(entry)
	for _, want := range []string{
		`date: 2026-12-21`,
		`title: "Winter Solstice"`,
		`mood: "cozy"`,
		`tags: ["reflection", "winter"]`,
		`## Morning`,
		`**honey**`,
		`*cinnamon*`,
		`> Quiet pages heal the mind.`,
		`- [x] Write entry`,
		`- [ ] Go for a walk`,
		`![Window view](/attachments/abc.png)`,
		`[Attachment: notes.pdf](/attachments/def.pdf)`,
	} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown missing %q\nfull output:\n%s", want, md)
		}
	}
}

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
