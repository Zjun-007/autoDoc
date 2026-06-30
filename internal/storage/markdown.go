package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/webnode/autodoc/internal/topic"
	"github.com/webnode/autodoc/internal/writer"
)

type HistoryEntry struct {
	Title    string    `json:"title"`
	URL      string    `json:"url"`
	Category string    `json:"category"`
	FilePath string    `json:"file_path"`
	WrittenAt time.Time `json:"written_at"`
}

type History struct {
	Entries []HistoryEntry `json:"entries"`
}

type HistoryStore struct {
	path string
}

func NewHistoryStore(path string) *HistoryStore {
	return &HistoryStore{path: path}
}

func (h *HistoryStore) Load() (*History, error) {
	data, err := os.ReadFile(h.path)
	if err != nil {
		if os.IsNotExist(err) {
			return &History{}, nil
		}
		return nil, err
	}
	var hist History
	if err := json.Unmarshal(data, &hist); err != nil {
		return nil, err
	}
	return &hist, nil
}

func (h *HistoryStore) Save(hist *History) error {
	if err := os.MkdirAll(filepath.Dir(h.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(hist, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(h.path, data, 0o644)
}

func (h *HistoryStore) UsedURLsWithin(days int) (map[string]bool, error) {
	hist, err := h.Load()
	if err != nil {
		return nil, err
	}
	cutoff := time.Now().AddDate(0, 0, -days)
	used := make(map[string]bool)
	for _, e := range hist.Entries {
		if e.WrittenAt.After(cutoff) {
			key := topic.NormalizeURL(e.URL)
			if key != "" {
				used[key] = true
			}
		}
	}
	return used, nil
}

func (h *HistoryStore) Add(entry HistoryEntry) error {
	hist, err := h.Load()
	if err != nil {
		return err
	}
	hist.Entries = append(hist.Entries, entry)
	return h.Save(hist)
}

type MarkdownStore struct {
	OutputDir string
}

func NewMarkdownStore(outputDir string) *MarkdownStore {
	return &MarkdownStore{OutputDir: outputDir}
}

func (m *MarkdownStore) Write(article *writer.Article, index int, date time.Time) (string, error) {
	dir := filepath.Join(m.OutputDir, date.Format("2006-01-02"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	filename := fmt.Sprintf("%02d-%s.md", index, article.Slug)
	path := filepath.Join(dir, filename)

	tagsLine := formatTags(article.Tags)
	body := stripLeadingSummarySection(article.Body)
	content := fmt.Sprintf(`---
title: "%s"
date: %s
tags: [%s]
category: %s
source_url: %s
summary: "%s"
status: draft
---

## 内容摘要

%s

%s

---

**参考来源：** [%s](%s)
`,
		escapeYAML(article.Title),
		date.Format("2006-01-02"),
		tagsLine,
		article.SourceTopic.Category,
		article.SourceTopic.URL,
		escapeYAML(article.Summary),
		article.Summary,
		body,
		article.SourceTopic.Title,
		article.SourceTopic.URL,
	)

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func (m *MarkdownStore) WriteIndex(date time.Time, meta []map[string]string) error {
	dir := filepath.Join(m.OutputDir, date.Format("2006-01-02"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "index.json"), data, 0o644)
}

func formatTags(tags []string) string {
	quoted := make([]string, len(tags))
	for i, t := range tags {
		quoted[i] = `"` + escapeYAML(t) + `"`
	}
	return strings.Join(quoted, ", ")
}

func escapeYAML(s string) string {
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

// stripLeadingSummarySection removes a leading 内容摘要/摘要 section from LLM body
// to avoid duplicating the summary block rendered from article.Summary.
func stripLeadingSummarySection(body string) string {
	body = strings.TrimSpace(body)
	for _, heading := range []string{"## 内容摘要", "## 摘要"} {
		if !strings.HasPrefix(body, heading) {
			continue
		}
		rest := body[len(heading):]
		if i := strings.Index(rest, "\n## "); i >= 0 {
			return strings.TrimSpace(rest[i+1:])
		}
		return ""
	}
	return body
}
