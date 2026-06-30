package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/webnode/autodoc/internal/source"
	"github.com/webnode/autodoc/internal/writer"
)

func TestWriteIncludesContentSummary(t *testing.T) {
	dir := t.TempDir()
	store := NewMarkdownStore(dir)
	article := &writer.Article{
		Title:   "Test Article",
		Slug:    "test-article",
		Tags:    []string{"go"},
		Summary: "这是一段用于验证的内容摘要，涵盖背景、要点与实践建议。",
		Body:    "## 背景\n\n正文内容。",
		SourceTopic: source.Topic{
			Title:    "Source",
			URL:      "https://example.com",
			Category: "go",
		},
	}

	path, err := store.Write(article, 1, time.Date(2026, 6, 28, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if !strings.Contains(content, "## 内容摘要") {
		t.Fatal("expected 内容摘要 section in markdown output")
	}
	if !strings.Contains(content, article.Summary) {
		t.Fatal("expected summary text in markdown output")
	}
	if strings.Count(content, article.Summary) != 2 {
		t.Fatalf("summary should appear in front matter and body, got %d", strings.Count(content, article.Summary))
	}
}

func TestStripLeadingSummarySection(t *testing.T) {
	body := "## 内容摘要\n\n重复摘要\n\n## 背景\n\n正文"
	got := stripLeadingSummarySection(body)
	if got != "## 背景\n\n正文" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestWriteIndex(t *testing.T) {
	dir := t.TempDir()
	store := NewMarkdownStore(dir)
	date := time.Date(2026, 6, 28, 0, 0, 0, 0, time.UTC)
	meta := []map[string]string{{"title": "t", "summary": "s", "file": "f.md"}}
	if err := store.WriteIndex(date, meta); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "2026-06-28", "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"summary"`) {
		t.Fatal("expected summary in index.json")
	}
}
