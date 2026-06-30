package topic

import (
	"sort"

	"github.com/webnode/autodoc/internal/source"
)

func Rank(topics []source.Topic, weights map[string]float64) []source.Topic {
	out := make([]source.Topic, len(topics))
	copy(out, topics)

	for i := range out {
		w := weights[out[i].Category]
		if w == 0 {
			w = 1.0
		}
		sourceBoost := 1.0
		switch out[i].Source {
		case "hackernews":
			sourceBoost = 1.2
		case "github":
			sourceBoost = 1.15
		case "rss":
			sourceBoost = 1.05
		}
		out[i].Score = out[i].Score * w * sourceBoost
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].Score > out[j].Score
	})
	return out
}
