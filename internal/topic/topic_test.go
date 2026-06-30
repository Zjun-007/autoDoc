package topic

import (
	"testing"

	"github.com/webnode/autodoc/internal/source"
)

func TestClassify(t *testing.T) {
	if got := Classify("Introduction to golang grpc server"); got != "go" {
		t.Fatalf("expected go, got %s", got)
	}
	if got := Classify("ethereum solidity smart contract"); got != "web3" {
		t.Fatalf("expected web3, got %s", got)
	}
}

func TestPickTopNDiversity(t *testing.T) {
	topics := []source.Topic{
		{Title: "a", Category: "go", Score: 10},
		{Title: "b", Category: "go", Score: 9},
		{Title: "c", Category: "linux", Score: 8},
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
