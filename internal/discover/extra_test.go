package discover

import (
	"strings"
	"testing"
)

func TestVariantDirsAndWSLDedupe(t *testing.T) {
	host := Host{Name: "Cursor"}
	flatpak := VariantDirs(Env{GOOS: "linux", Home: "/home/me"}, host)
	if len(flatpak) != 2 || !strings.Contains(flatpak[0], ".var") || !strings.Contains(flatpak[1], "snap") {
		t.Fatalf("%v", flatpak)
	}
	portable := VariantDirs(Env{GOOS: "windows", Home: `C:\Users\me`}, host)
	if len(portable) != 1 || !strings.Contains(portable[0], "portable") {
		t.Fatalf("%v", portable)
	}
	roots := DedupeWSL(append(WSLPair("Ubuntu"), WSLPair("Debian")...))
	if len(roots) != 2 {
		t.Fatalf("%d", len(roots))
	}
}
