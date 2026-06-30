package source

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type GitHubTrendingFetcher struct {
	HTTPClient *http.Client
	Languages  []string
}

func NewGitHubTrendingFetcher() *GitHubTrendingFetcher {
	return &GitHubTrendingFetcher{
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
		Languages:  []string{"go", "rust", "shell"},
	}
}

func (g *GitHubTrendingFetcher) Name() string { return "github" }

var repoLinkRe = regexp.MustCompile(`href="/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)"`)

func (g *GitHubTrendingFetcher) Fetch(ctx context.Context) ([]Topic, error) {
	var topics []Topic
	seen := make(map[string]bool)

	urls := []string{"https://github.com/trending?since=daily"}
	for _, lang := range g.Languages {
		urls = append(urls, fmt.Sprintf("https://github.com/trending/%s?since=daily", lang))
	}

	for _, pageURL := range urls {
		batch, err := g.fetchPage(ctx, pageURL)
		if err != nil {
			continue
		}
		for _, t := range batch {
			if seen[t.URL] {
				continue
			}
			seen[t.URL] = true
			topics = append(topics, t)
		}
	}

	if len(topics) == 0 {
		return nil, fmt.Errorf("github trending: no topics fetched")
	}
	return topics, nil
}

func (g *GitHubTrendingFetcher) fetchPage(ctx context.Context, pageURL string) ([]Topic, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "autoDoc/1.0")

	resp, err := g.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github trending status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	html := string(body)

	var topics []Topic
	matches := repoLinkRe.FindAllStringSubmatch(html, -1)
	for i, m := range matches {
		if len(m) < 2 {
			continue
		}
		repo := m[1]
		if strings.Contains(repo, "trending") || strings.Count(repo, "/") != 1 {
			continue
		}
		fullURL := "https://github.com/" + repo
		topics = append(topics, Topic{
			Title:     repo,
			URL:       fullURL,
			Summary:   fmt.Sprintf("GitHub Trending repository: %s", repo),
			Source:    "github",
			Score:     float64(30 - i%30),
			FetchedAt: time.Now(),
		})
		if len(topics) >= 25 {
			break
		}
	}
	return topics, nil
}
