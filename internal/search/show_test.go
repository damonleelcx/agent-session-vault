package search

import (
	"testing"

	"github.com/damonleelcx/agent-session-vault/internal/model"
)

func TestShowRawAndTurns(t *testing.T) {
	s := model.Session{Messages: []model.Message{
		{Role: "user", Parts: []model.Part{{Text: "问"}}},
		{Role: "assistant", Parts: []model.Part{{Text: "答"}}},
	}}
	if got := Show(s, "RAW", false); got != "user: 问\nassistant: 答" {
		t.Fatalf("turns %q", got)
	}
	if got := Show(s, "RAW", true); got != "RAW" {
		t.Fatalf("raw %q", got)
	}
}
