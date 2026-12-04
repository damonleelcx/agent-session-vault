package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenReadAllowsRename(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "session.jsonl")
	if err := os.WriteFile(src, []byte("line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := OpenRead(src)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dst := filepath.Join(dir, "session-renamed.jsonl")
	if err := os.Rename(src, dst); err != nil {
		t.Fatalf("rename while read handle is open: %v", err)
	}
}
