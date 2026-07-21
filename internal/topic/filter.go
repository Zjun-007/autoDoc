package topic

import (
	"strings"

	"github.com/webnode/autodoc/internal/source"
)

// categoryOrder is most-specific first so ties prefer narrower topics.
var categoryOrder = []string{"solidity", "smart-contract", "go", "web3", "blockchain"}

var categoryKeywords = map[string][]string{
	"go":             {"golang", "gin framework", "grpc", "go1.", "goroutine", "go module", "go modules"},
	"smart-contract": {"smart contract", "smart contracts", "智能合约", "reentrancy", "erc-20", "erc20", "erc-721", "erc721", "openzeppelin"},
	"solidity":       {"solidity", "solc", "hardhat", "foundry", "forge test", "remix ide"},
	"web3":           {"web3", "defi", "dapp", "dapps", "nft", "metamask", "ethers.js", "ethersjs", "viem", "wagmi"},
	"blockchain":     {"blockchain", "ethereum", "bitcoin", "layer2", "layer 2", "consensus", "rollup", "evm", "zk-rollup", "zk rollup"},
}

func Classify(text string) string {
	lower := strings.ToLower(text)
	// Bare "go" is noisy; only count when it looks like the Go language.
	if strings.Contains(lower, " golang") || strings.HasPrefix(lower, "golang") ||
		strings.Contains(lower, " go ") || strings.HasPrefix(lower, "go ") ||
		strings.Contains(lower, "/go/") || strings.HasSuffix(lower, " go") {
		lower = lower + " golang"
	}

	best := ""
	bestCount := 0
	for _, cat := range categoryOrder {
		keywords := categoryKeywords[cat]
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
		if cat == "" || !allowed[cat] {
			continue
		}
		t.Category = cat
		out = append(out, t)
	}
	return out
}
