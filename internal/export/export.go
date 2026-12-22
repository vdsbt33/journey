package export

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"golang.org/x/net/html"

	"journey/internal/db"
)

// BackupPayload is the versioned JSON backup format for Journey.
type BackupPayload struct {
	SchemaVersion int         `json:"schemaVersion"`
	App           string      `json:"app"`
	ExportedAt    string      `json:"exportedAt"`
	Settings      db.Settings `json:"settings"`
	Entries       []db.Entry  `json:"entries"`
}

func attrVal(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func renderChildren(n *html.Node, listDepth int) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(renderNode(c, listDepth))
	}
	return b.String()
}

func renderNode(n *html.Node, listDepth int) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	if n.Type != html.ElementNode {
		return renderChildren(n, listDepth)
	}

	switch n.Data {
	case "h1":
		return "\n# " + strings.TrimSpace(renderChildren(n, listDepth)) + "\n\n"
	case "h2":
		return "\n## " + strings.TrimSpace(renderChildren(n, listDepth)) + "\n\n"
	case "h3":
		return "\n### " + strings.TrimSpace(renderChildren(n, listDepth)) + "\n\n"
	case "p":
		text := renderChildren(n, listDepth)
		if listDepth > 0 {
			return text
		}
		if strings.TrimSpace(text) == "" {
			return "\n"
		}
		return text + "\n\n"
	case "br":
		return "  \n"
	case "hr":
		return "\n---\n\n"
	case "strong", "b":
		inner := renderChildren(n, listDepth)
		if strings.TrimSpace(inner) == "" {
			return inner
		}
		return "**" + inner + "**"
	case "em", "i":
		inner := renderChildren(n, listDepth)
		if strings.TrimSpace(inner) == "" {
			return inner
		}
		return "*" + inner + "*"
	case "u":
		inner := renderChildren(n, listDepth)
		if strings.TrimSpace(inner) == "" {
			return inner
		}
		return "<u>" + inner + "</u>"
	case "s", "del":
		inner := renderChildren(n, listDepth)
		if strings.TrimSpace(inner) == "" {
			return inner
		}
		return "~~" + inner + "~~"
	case "mark":
		inner := renderChildren(n, listDepth)
		if strings.TrimSpace(inner) == "" {
			return inner
		}
		return "==" + inner + "=="
	case "code":
		if n.Parent != nil && n.Parent.Type == html.ElementNode && n.Parent.Data == "pre" {
			return renderChildren(n, listDepth)
		}
		return "`" + renderChildren(n, listDepth) + "`"
	case "pre":
		inner := strings.TrimRight(renderChildren(n, listDepth), "\n")
		return "\n```\n" + inner + "\n```\n\n"
	case "blockquote":
		inner := strings.TrimSpace(renderChildren(n, listDepth))
		if inner == "" {
			return ""
		}
		lines := strings.Split(inner, "\n")
		for i, line := range lines {
			lines[i] = "> " + line
		}
		return strings.Join(lines, "\n") + "\n\n"
	case "a":
		href := attrVal(n, "href")
		label := strings.TrimSpace(renderChildren(n, listDepth))
		if href == "" {
			return label
		}
		if label == "" {
			label = href
		}
		return fmt.Sprintf("[%s](%s)", label, href)
	case "img":
		src := attrVal(n, "src")
		alt := attrVal(n, "data-caption")
		if alt == "" {
			alt = attrVal(n, "alt")
		}
		return fmt.Sprintf("\n![%s](%s)\n\n", alt, src)
	case "div":
		if attrVal(n, "data-type") == "journey-attachment" {
			name := attrVal(n, "data-original-name")
			url := attrVal(n, "data-url")
			if name == "" {
				name = attrVal(n, "data-filename")
			}
			return fmt.Sprintf("\n[Attachment: %s](%s)\n\n", name, url)
		}
		return renderChildren(n, listDepth)
	case "ul":
		var b strings.Builder
		indent := strings.Repeat("  ", listDepth)
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode || c.Data != "li" {
				continue
			}
			prefix := "- "
			if attrVal(c, "data-type") == "taskItem" {
				if attrVal(c, "data-checked") == "true" {
					prefix = "- [x] "
				} else {
					prefix = "- [ ] "
				}
			}
			itemText := strings.TrimSpace(renderChildren(c, listDepth+1))
			b.WriteString(indent + prefix + itemText + "\n")
		}
		if listDepth == 0 {
			b.WriteString("\n")
		}
		return b.String()
	case "ol":
		var b strings.Builder
		indent := strings.Repeat("  ", listDepth)
		idx := 1
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode || c.Data != "li" {
				continue
			}
			itemText := strings.TrimSpace(renderChildren(c, listDepth+1))
			b.WriteString(fmt.Sprintf("%s%d. %s\n", indent, idx, itemText))
			idx++
		}
		if listDepth == 0 {
			b.WriteString("\n")
		}
		return b.String()
	case "label":
		// Skip checkbox label markup emitted by Tiptap TaskItem
		if n.Parent != nil && attrVal(n.Parent, "data-type") == "taskItem" {
			return ""
		}
		return renderChildren(n, listDepth)
	default:
		return renderChildren(n, listDepth)
	}
}

func htmlToMarkdown(rawHTML, plainFallback string) string {
	if strings.TrimSpace(rawHTML) == "" {
		return strings.TrimSpace(plainFallback)
	}
	doc, err := html.Parse(strings.NewReader(rawHTML))
	if err != nil {
		return strings.TrimSpace(plainFallback)
	}
	md := renderNode(doc, 0)
	// Collapse excessive blank lines while preserving paragraph breaks.
	lines := strings.Split(md, "\n")
	var out []string
	blankRun := 0
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			blankRun++
			if blankRun <= 1 {
				out = append(out, "")
			}
			continue
		}
		blankRun = 0
		out = append(out, strings.TrimRight(line, " \t"))
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func yamlQuote(s string) string {
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

// EntryToMarkdown formats a single journal entry as Markdown with YAML frontmatter.
func EntryToMarkdown(entry db.Entry) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("date: " + entry.Date + "\n")
	if entry.Title != "" {
		b.WriteString("title: " + yamlQuote(entry.Title) + "\n")
	}
	if entry.Mood != "" {
		b.WriteString("mood: " + yamlQuote(entry.Mood) + "\n")
	}
	if len(entry.Tags) > 0 {
		quoted := make([]string, len(entry.Tags))
		for i, t := range entry.Tags {
			quoted[i] = yamlQuote(t)
		}
		b.WriteString("tags: [" + strings.Join(quoted, ", ") + "]\n")
	}
	b.WriteString(fmt.Sprintf("words: %d\n", entry.WordCount))
	b.WriteString("---\n\n")

	if entry.Title != "" {
		b.WriteString("# " + entry.Title + "\n\n")
	} else {
		b.WriteString("# " + entry.Date + "\n\n")
	}
	body := htmlToMarkdown(entry.ContentHTML, entry.PlainText)
	if body != "" {
		b.WriteString(body + "\n")
	}
	return b.String()
}

// JournalToMarkdown exports all entries chronologically into a single Markdown document.
func JournalToMarkdown(entries []db.Entry) string {
	var b strings.Builder
	b.WriteString("# Journey — Journal Export\n\n")
	b.WriteString(fmt.Sprintf("Exported on %s · %d entries\n\n", time.Now().Format("2006-01-02 15:04"), len(entries)))

	for _, e := range entries {
		b.WriteString("---\n\n")
		heading := e.Date
		if e.Title != "" {
			heading = fmt.Sprintf("%s — %s", e.Date, e.Title)
		}
		b.WriteString("## " + heading + "\n\n")

		var meta []string
		if e.Mood != "" {
			meta = append(meta, "Mood: "+e.Mood)
		}
		if len(e.Tags) > 0 {
			meta = append(meta, "Tags: "+strings.Join(e.Tags, ", "))
		}
		meta = append(meta, fmt.Sprintf("%d words", e.WordCount))
		b.WriteString("*" + strings.Join(meta, " · ") + "*\n\n")

		body := htmlToMarkdown(e.ContentHTML, e.PlainText)
		if body != "" {
			b.WriteString(body + "\n\n")
		}
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// JournalToJSON serializes all entries and settings into a versioned JSON backup.
func JournalToJSON(entries []db.Entry, settings db.Settings) ([]byte, error) {
	payload := BackupPayload{
		SchemaVersion: 1,
		App:           "journey",
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Settings:      settings,
		Entries:       entries,
	}
	if payload.Entries == nil {
		payload.Entries = []db.Entry{}
	}
	return json.MarshalIndent(payload, "", "  ")
}
