package source

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type HackerNewsFetcher struct {
	HTTPClient *http.Client
	Limit      int
}

func NewHackerNewsFetcher() *HackerNewsFetcher {
	return &HackerNewsFetcher{
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
		Limit:      30,
	}
}

func (h *HackerNewsFetcher) Name() string { return "hackernews" }

func (h *HackerNewsFetcher) Fetch(ctx context.Context) ([]Topic, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://hacker-news.firebaseio.com/v0/topstories.json", nil)
	if err != nil {
		return nil, err
	}

	resp, err := h.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var ids []int
	if err := json.NewDecoder(resp.Body).Decode(&ids); err != nil {
		return nil, err
	}

	limit := h.Limit
	if limit > len(ids) {
		limit = len(ids)
	}

	var topics []Topic
	for i, id := range ids[:limit] {
		topic, err := h.fetchItem(ctx, id, float64(limit-i))
		if err != nil {
			continue
		}
		topics = append(topics, topic)
	}

	if len(topics) == 0 {
		return nil, fmt.Errorf("hackernews: no topics fetched")
	}
	return topics, nil
}

type hnItem struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Score int    `json:"score"`
	Text  string `json:"text"`
	ID    int    `json:"id"`
}

func (h *HackerNewsFetcher) fetchItem(ctx context.Context, id int, rankScore float64) (Topic, error) {
	url := fmt.Sprintf("https://hacker-news.firebaseio.com/v0/item/%d.json", id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Topic{}, err
	}

	resp, err := h.HTTPClient.Do(req)
	if err != nil {
		return Topic{}, err
	}
	defer resp.Body.Close()

	var item hnItem
	if err := json.NewDecoder(resp.Body).Decode(&item); err != nil {
		return Topic{}, err
	}

	link := item.URL
	if link == "" {
		link = fmt.Sprintf("https://news.ycombinator.com/item?id=%d", item.ID)
	}

	summary := item.Text
	if len(summary) > 300 {
		summary = summary[:300] + "..."
	}

	score := rankScore + float64(item.Score)/50.0

	return Topic{
		Title:     item.Title,
		URL:       link,
		Summary:   summary,
		Source:    "hackernews",
		Score:     score,
		FetchedAt: time.Now(),
	}, nil
}
