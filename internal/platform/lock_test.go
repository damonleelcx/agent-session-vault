package platform

import (
	"path/filepath"
	"testing"
)

func TestLockExcludesSecondHolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "asv.lock")
	a, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Lock(path); err == nil {
		t.Fatal("second lock succeeded")
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = b.Close()
}
