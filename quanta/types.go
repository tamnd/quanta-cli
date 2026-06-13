package quanta

import (
	"strings"
	"time"
)

// Article is the record emitted for Quanta Magazine articles.
type Article struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Date    string `json:"date"`
	Excerpt string `json:"excerpt"`
	URL     string `json:"url"`
	Tags    string `json:"tags"`
}

// Tag is the record emitted for a Quanta Magazine topic/tag.
type Tag struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
	URL   string `json:"url"`
}

// ── wire types from WP REST API ───────────────────────────────────────────────

type wpPost struct {
	ID      int             `json:"id"`
	Date    string          `json:"date"`
	Title   wpRendered      `json:"title"`
	Excerpt wpRendered      `json:"excerpt"`
	Link    string          `json:"link"`
	Tags    []int           `json:"tags"`
}

type wpRendered struct {
	Rendered string `json:"rendered"`
}

type wpTag struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
	Link  string `json:"link"`
}

// ── helpers ───────────────────────────────────────────────────────────────────

func stripHTML(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	out := b.String()
	out = decodeEntities(out)
	return strings.TrimSpace(out)
}

func decodeEntities(s string) string {
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", `"`)
	s = strings.ReplaceAll(s, "&#8220;", "“")
	s = strings.ReplaceAll(s, "&#8221;", "”")
	s = strings.ReplaceAll(s, "&#8216;", "‘")
	s = strings.ReplaceAll(s, "&#8217;", "’")
	s = strings.ReplaceAll(s, "&#8230;", "…")
	s = strings.ReplaceAll(s, "&#39;", "'")
	s = strings.ReplaceAll(s, "&apos;", "'")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	s = strings.ReplaceAll(s, "&#8211;", "-")
	s = strings.ReplaceAll(s, "&#8212;", "-")
	return s
}

func truncate200(s string) string {
	rs := []rune(s)
	if len(rs) <= 200 {
		return s
	}
	return string(rs[:197]) + "..."
}

func parseDate(s string) string {
	t, err := time.Parse("2006-01-02T15:04:05", s)
	if err != nil {
		return s
	}
	return t.Format("2006-01-02")
}

func postToArticle(p wpPost) Article {
	excerpt := stripHTML(p.Excerpt.Rendered)
	excerpt = truncate200(excerpt)
	return Article{
		ID:      p.ID,
		Title:   stripHTML(p.Title.Rendered),
		Date:    parseDate(p.Date),
		Excerpt: excerpt,
		URL:     p.Link,
	}
}

func tagToTag(t wpTag) Tag {
	return Tag{
		ID:    t.ID,
		Name:  decodeEntities(t.Name),
		Count: t.Count,
		URL:   t.Link,
	}
}
