package topic

import (
	"strings"

	"github.com/webnode/autodoc/internal/source"
)

var categoryKeywords = map[string][]string{
	"go":      {"go", "golang", "gin", "grpc", "go1.", "goroutine", "go module"},
	"linux":   {"linux", "kernel", "systemd", "ubuntu", "debian", "shell", "bash", "docker"},
	"server":  {"server", "nginx", "k8s", "kubernetes", "devops", "cloud", "aws", "deploy", "microservice"},
	"storage": {"storage", "s3", "ceph", "nfs", "redis", "database", "postgres", "mysql", "etcd", "minio"},
	"web3":    {"web3", "ethereum", "solidity", "defi", "blockchain", "smart contract", "crypto", "evm"},
	"github":  {"github", "open source", "git", "ci/cd", "actions", "repository", "trending"},
	"it":      {"software", "tech", "programming", "developer", "api", "framework", "tool"},
}

func Classify(text string) string {
	lower := strings.ToLower(text)
	best := "it"
	bestCount := 0
	for cat, keywords := range categoryKeywords {
		count := 0
		for _, kw := range keywords {
			if strings.Contains(lower, kw) {
				count++
			}
		}
		if count > bestCount {
			bestCount = count
			best = cat
		}
	}
	return best
}

func Filter(topics []source.Topic, allowedCategories []string) []source.Topic {
	allowed := make(map[string]bool, len(allowedCategories))
	for _, c := range allowedCategories {
		allowed[c] = true
	}

	var out []source.Topic
	for _, t := range topics {
		text := t.Title + " " + t.Summary
		cat := Classify(text)
		if !allowed[cat] {
			continue
		}
		t.Category = cat
		out = append(out, t)
	}
	return out
}
