package restore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeliverFileAndClipboard(t *testing.T) {
	dir := t.TempDir()
	path, err := DeliverFile(dir, "handoff.md", []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil || string(body) != "hello" || filepath.Base(path) != "handoff.md" {
		t.Fatal(err)
	}
	var got string
	if err := DeliverClipboard("hello", func(s string) error { got = s; return nil }); err != nil || got != "hello" {
		t.Fatal(err)
	}
}
