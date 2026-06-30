package topic

import (
	"encoding/json"
	"os"

	"github.com/webnode/autodoc/internal/source"
)

type FallbackEntry struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Summary  string `json:"summary"`
	Category string `json:"category"`
}

type FallbackFile struct {
	Topics []FallbackEntry `json:"topics"`
}

func LoadFallback(path string) ([]source.Topic, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f FallbackFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	var topics []source.Topic
	for _, e := range f.Topics {
		cat := e.Category
		if cat == "" {
			cat = Classify(e.Title + " " + e.Summary)
		}
		topics = append(topics, source.Topic{
			Title:    e.Title,
			URL:      e.URL,
			Summary:  e.Summary,
			Source:   "fallback",
			Category: cat,
			Score:    5,
		})
	}
	return topics, nil
}

func PickTopN(topics []source.Topic, n int, diversity bool) []source.Topic {
	if n <= 0 || len(topics) == 0 {
		return nil
	}
	if !diversity {
		if len(topics) < n {
			return topics
		}
		return topics[:n]
	}

	usedCat := make(map[string]bool)
	var picked []source.Topic
	usedIdx := make(map[int]bool)

	for i, t := range topics {
		if len(picked) >= n {
			break
		}
		if usedCat[t.Category] {
			continue
		}
		picked = append(picked, t)
		usedCat[t.Category] = true
		usedIdx[i] = true
	}

	for i, t := range topics {
		if len(picked) >= n {
			break
		}
		if usedIdx[i] {
			continue
		}
		picked = append(picked, t)
		usedIdx[i] = true
	}

	return picked
}
