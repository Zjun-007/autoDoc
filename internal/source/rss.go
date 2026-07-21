package source

import (
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"strings"
	"time"
)

var defaultFeeds = []string{
	"https://go.dev/blog/.feed",
	"https://blog.ethereum.org/en/feed.xml",
	"https://soliditylang.org/feed.xml",
}

type RSSFetcher struct {
	HTTPClient *http.Client
	Feeds      []string
}

func NewRSSFetcher() *RSSFetcher {
	return &RSSFetcher{
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
		Feeds:      defaultFeeds,
	}
}

func (r *RSSFetcher) Name() string { return "rss" }

type rssFeed struct {
	Channel struct {
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
}

func (r *RSSFetcher) Fetch(ctx context.Context) ([]Topic, error) {
	var topics []Topic
	for fi, feedURL := range r.Feeds {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
		if err != nil {
			continue
		}
		resp, err := r.HTTPClient.Do(req)
		if err != nil {
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			continue
		}

		var feed rssFeed
		if err := xml.Unmarshal(body, &feed); err != nil {
			continue
		}
		limit := 10
		if limit > len(feed.Channel.Items) {
			limit = len(feed.Channel.Items)
		}
		for j := 0; j < limit; j++ {
			item := feed.Channel.Items[j]
			link := strings.TrimSpace(item.Link)
			if link == "" {
				continue
			}
			summary := stripTags(item.Description)
			if len(summary) > 300 {
				summary = summary[:300] + "..."
			}
			topics = append(topics, Topic{
				Title:     strings.TrimSpace(item.Title),
				URL:       link,
				Summary:   summary,
				Source:    "rss",
				Score:     float64(20-fi) + float64(10-j)*0.5,
				FetchedAt: time.Now(),
			})
		}
	}
	return topics, nil
}

func stripTags(s string) string {
	s = strings.ReplaceAll(s, "<![CDATA[", "")
	s = strings.ReplaceAll(s, "]]>", "")
	var b strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}
