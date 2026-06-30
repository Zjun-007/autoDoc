package source

import (
	"context"
	"time"
)

type Topic struct {
	Title     string    `json:"title"`
	URL       string    `json:"url"`
	Summary   string    `json:"summary"`
	Source    string    `json:"source"`
	Category  string    `json:"category"`
	Score     float64   `json:"score"`
	FetchedAt time.Time `json:"fetched_at"`
}

type Fetcher interface {
	Name() string
	Fetch(ctx context.Context) ([]Topic, error)
}

func FetchAll(ctx context.Context, fetchers ...Fetcher) ([]Topic, error) {
	var all []Topic
	for _, f := range fetchers {
		topics, err := f.Fetch(ctx)
		if err != nil {
			return nil, err
		}
		all = append(all, topics...)
	}
	return all, nil
}
