package mcp

import (
	"bytes"
	"strings"
	"testing"
)

func TestRedactsAndListsReadOnlyTools(t *testing.T) {
	if HasWriteTool(Tools) {
		t.Fatal("write tool exposed")
	}
	in := bytes.NewBufferString("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"get_session\",\"params\":{\"id\":\"s\"}}\n")
	var out bytes.Buffer
	err := Serve(in, &out, func(string) string { return "" }, func(string) string {
		return "token AKIAIOSFODNN7EXAMPLE end"
	}, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "AKIA") {
		t.Fatalf("secret leaked: %s", out.String())
	}
	if !strings.Contains(out.String(), "[redacted]") {
		t.Fatalf("not redacted: %s", out.String())
	}
}
