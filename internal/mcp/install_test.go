package mcp

import (
	"strings"
	"testing"
)

func TestMergeKeepsOtherServers(t *testing.T) {
	out, err := MergeConfig([]byte(`{"mcpServers":{"other":{"command":"x"}}}`), "asv")
	if err != nil {
		t.Fatal(err)
	}
	text := string(out)
	if !strings.Contains(text, `"other"`) || !strings.Contains(text, `"asv"`) {
		t.Fatal(text)
	}
}
