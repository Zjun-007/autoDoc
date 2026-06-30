package app

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/webnode/autodoc/internal/config"
	"github.com/webnode/autodoc/internal/source"
	"github.com/webnode/autodoc/internal/storage"
	"github.com/webnode/autodoc/internal/topic"
	"github.com/webnode/autodoc/internal/writer"
)

type Runner struct {
	cfg *config.Config
}

func NewRunner(cfg *config.Config) *Runner {
	return &Runner{cfg: cfg}
}

func (r *Runner) CollectTopics(ctx context.Context) ([]source.Topic, error) {
	fetchers := []source.Fetcher{
		source.NewHackerNewsFetcher(),
		source.NewGitHubTrendingFetcher(),
		source.NewRSSFetcher(),
	}

	var all []source.Topic
	for _, f := range fetchers {
		topics, err := f.Fetch(ctx)
		if err != nil {
			log.Printf("warn: fetch %s: %v", f.Name(), err)
			continue
		}
		all = append(all, topics...)
	}

	if len(all) == 0 {
		log.Printf("warn: no topics from remote sources, using fallback only")
		fallback, err := topic.LoadFallback(r.cfg.FallbackTopics)
		if err != nil {
			return nil, fmt.Errorf("no topics from any source and fallback failed: %w", err)
		}
		all = fallback
	}

	filtered := topic.Filter(all, r.cfg.Categories)
	ranked := topic.Rank(filtered, r.cfg.CategoryWeights)

	histStore := storage.NewHistoryStore(r.cfg.HistoryFile)
	used, err := histStore.UsedURLsWithin(r.cfg.DedupeDays)
	if err != nil {
		return nil, err
	}

	deduped := topic.DedupeTopics(ranked, used)

	if len(deduped) < r.cfg.ArticlesPerDay {
		fallback, err := topic.LoadFallback(r.cfg.FallbackTopics)
		if err != nil {
			log.Printf("warn: load fallback: %v", err)
		} else {
			fb := topic.Filter(fallback, r.cfg.Categories)
			fb = topic.DedupeTopics(fb, used)
			deduped = append(deduped, fb...)
			deduped = topic.DedupeTopics(deduped, used)
		}
	}

	return deduped, nil
}

func (r *Runner) SelectTopics(topics []source.Topic, count int) []source.Topic {
	if count <= 0 {
		count = r.cfg.ArticlesPerDay
	}
	ranked := topic.Rank(topics, r.cfg.CategoryWeights)
	return topic.PickTopN(ranked, count, r.cfg.Diversity)
}

func (r *Runner) DryRun(ctx context.Context) error {
	topics, err := r.CollectTopics(ctx)
	if err != nil {
		return err
	}
	selected := r.SelectTopics(topics, r.cfg.ArticlesPerDay)

	fmt.Printf("Collected %d candidates, selected %d:\n\n", len(topics), len(selected))
	for i, t := range selected {
		fmt.Printf("%d. [%s/%s] score=%.1f\n   %s\n   %s\n\n", i+1, t.Category, t.Source, t.Score, t.Title, t.URL)
	}
	return nil
}

func (r *Runner) Run(ctx context.Context, count int) error {
	if count <= 0 {
		count = r.cfg.ArticlesPerDay
	}

	topics, err := r.CollectTopics(ctx)
	if err != nil {
		return err
	}
	selected := r.SelectTopics(topics, count)
	if len(selected) == 0 {
		return fmt.Errorf("no topics selected")
	}

	llm := writer.NewLLMWriter(r.cfg.LLM, r.cfg.PromptsDir)
	mdStore := storage.NewMarkdownStore(r.cfg.OutputDir)
	histStore := storage.NewHistoryStore(r.cfg.HistoryFile)
	now := time.Now()

	var indexMeta []map[string]string
	for i, t := range selected {
		log.Printf("generating article %d/%d: %s", i+1, len(selected), t.Title)
		article, err := llm.Generate(t)
		if err != nil {
			return fmt.Errorf("generate article %q: %w", t.Title, err)
		}

		path, err := mdStore.Write(article, i+1, now)
		if err != nil {
			return err
		}
		log.Printf("written: %s", path)

		entry := storage.HistoryEntry{
			Title:     article.Title,
			URL:       t.URL,
			Category:  t.Category,
			FilePath:  path,
			WrittenAt: now,
		}
		if err := histStore.Add(entry); err != nil {
			return err
		}

		indexMeta = append(indexMeta, map[string]string{
			"title":    article.Title,
			"summary":  article.Summary,
			"file":     path,
			"category": t.Category,
			"source":   t.Source,
			"url":      t.URL,
		})
	}

	if err := mdStore.WriteIndex(now, indexMeta); err != nil {
		return err
	}

	fmt.Printf("Generated %d articles in %s/%s\n", len(selected), r.cfg.OutputDir, now.Format("2006-01-02"))
	return nil
}

func (r *Runner) Status() error {
	histStore := storage.NewHistoryStore(r.cfg.HistoryFile)
	hist, err := histStore.Load()
	if err != nil {
		return err
	}

	fmt.Printf("Total history entries: %d\n\n", len(hist.Entries))
	start := len(hist.Entries) - 20
	if start < 0 {
		start = 0
	}
	for _, e := range hist.Entries[start:] {
		fmt.Printf("- [%s] %s\n  %s\n  %s\n\n",
			e.WrittenAt.Format("2006-01-02 15:04"), e.Category, e.Title, e.FilePath)
	}
	return nil
}
