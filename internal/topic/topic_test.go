package topic

import (
	"testing"

	"github.com/webnode/autodoc/internal/source"
)

func TestClassify(t *testing.T) {
	if got := Classify("Introduction to golang grpc server"); got != "go" {
		t.Fatalf("expected go, got %s", got)
	}
	if got := Classify("ethereum solidity hardhat tutorial"); got != "solidity" {
		t.Fatalf("expected solidity, got %s", got)
	}
	if got := Classify("ERC-20 smart contract allowance pitfalls"); got != "smart-contract" {
		t.Fatalf("expected smart-contract, got %s", got)
	}
	if got := Classify("build a defi dapp with wagmi and viem"); got != "web3" {
		t.Fatalf("expected web3, got %s", got)
	}
	if got := Classify("ethereum layer2 zk-rollup consensus"); got != "blockchain" {
		t.Fatalf("expected blockchain, got %s", got)
	}
	if got := Classify("kubernetes nginx redis devops"); got != "" {
		t.Fatalf("expected empty for out-of-scope topic, got %s", got)
	}
}

func TestPickTopNDiversity(t *testing.T) {
	topics := []source.Topic{
		{Title: "a", Category: "go", Score: 10},
		{Title: "b", Category: "go", Score: 9},
		{Title: "c", Category: "solidity", Score: 8},
		{Title: "d", Category: "web3", Score: 7},
	}
	picked := PickTopN(topics, 3, true)
	if len(picked) != 3 {
		t.Fatalf("expected 3, got %d", len(picked))
	}
	cats := map[string]bool{}
	for _, p := range picked {
		cats[p.Category] = true
	}
	if len(cats) < 2 {
		t.Fatalf("expected diversity, got categories %v", cats)
	}
}

func TestDedupeTopics(t *testing.T) {
	topics := []source.Topic{
		{Title: "a", URL: "https://example.com/a"},
		{Title: "b", URL: "https://www.example.com/a/"},
	}
	out := DedupeTopics(topics, nil)
	if len(out) != 1 {
		t.Fatalf("expected 1 after dedupe, got %d", len(out))
	}
}

func TestFilterAllowedCategories(t *testing.T) {
	topics := []source.Topic{
		{Title: "golang modules guide", Summary: "go modules"},
		{Title: "linux systemd restart", Summary: "ubuntu"},
		{Title: "solidity reentrancy", Summary: "hardhat"},
	}
	out := Filter(topics, []string{"go", "smart-contract", "solidity", "web3", "blockchain"})
	if len(out) != 2 {
		t.Fatalf("expected 2 in-scope topics, got %d", len(out))
	}
}
