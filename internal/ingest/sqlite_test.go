package ingest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotDoesNotChangeSource(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "state.vscdb")
	payload := []byte("not-a-real-database-but-bytes")
	if err := os.WriteFile(src, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	dst, err := SnapshotSQLite(src, filepath.Join(dir, "snap"))
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	if before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("source metadata changed")
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("copy %q", got)
	}
	wal := src + "-wal"
	if _, err := os.Stat(wal); !os.IsNotExist(err) {
		t.Fatal("snapshot created a wal next to the source")
	}
}
