package home

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/damonleelcx/agent-session-vault/internal/platform"
)

func TestEnsureLayoutPermissions(t *testing.T) {
	root := filepath.Join(t.TempDir(), ".asv")
	l := Layout{Root: root}
	if err := l.Ensure(); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{l.Root, l.Blobs(), l.RestoreBackups()} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if !info.IsDir() {
			t.Fatalf("%s is not a directory", dir)
		}
		ok, err := platform.OwnerOnly(dir)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		if !ok {
			t.Fatalf("%s is not restricted to the current user (goos=%s)", dir, runtime.GOOS)
		}
	}
}
