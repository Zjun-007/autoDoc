package writer

import (
	"path/filepath"
	"testing"

	"github.com/webnode/autodoc/internal/config"
	"github.com/webnode/autodoc/internal/source"
)

func TestSlugify(t *testing.T) {
	s := Slugify("Go 1.22: Range Over Int!")
	if s == "" || s == "article" {
		t.Fatalf("unexpected slug: %s", s)
	}
}

func TestGenerateMock(t *testing.T) {
	w := NewLLMWriter(config.LLMConfig{}, filepath.Join("..", "..", "prompts"))
	article, err := w.Generate(source.Topic{
		Title:    "Test Topic",
		URL:      "https://example.com",
		Summary:  "summary",
		Category: "go",
		Source:   "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if article.Title == "" || article.Body == "" {
		t.Fatal("expected mock article content")
	}
}
