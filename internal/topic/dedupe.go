package topic

import (
	"net/url"
	"strings"

	"github.com/webnode/autodoc/internal/source"
)

func NormalizeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return strings.ToLower(raw)
	}
	u.Fragment = ""
	u.RawQuery = ""
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	path := strings.TrimSuffix(u.Path, "/")
	return host + path
}

func DedupeTopics(topics []source.Topic, usedURLs map[string]bool) []source.Topic {
	seen := make(map[string]bool)
	var out []source.Topic
	for _, t := range topics {
		key := NormalizeURL(t.URL)
		if key == "" {
			key = strings.ToLower(strings.TrimSpace(t.Title))
		}
		if seen[key] {
			continue
		}
		if usedURLs != nil && usedURLs[key] {
			continue
		}
		seen[key] = true
		out = append(out, t)
	}
	return out
}

func TitleSimilar(a, b string) bool {
	a = strings.ToLower(strings.TrimSpace(a))
	b = strings.ToLower(strings.TrimSpace(b))
	if a == b {
		return true
	}
	if len(a) > 10 && len(b) > 10 {
		if strings.Contains(a, b) || strings.Contains(b, a) {
			return true
		}
	}
	return false
}
