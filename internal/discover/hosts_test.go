package discover

import (
	"path/filepath"
	"testing"
)

func TestHostUserDirsThreePlatforms(t *testing.T) {
	h := Host{Name: "Cursor"}
	got := h.UserDir(Env{GOOS: "windows", AppData: `C:\Users\me\AppData\Roaming`})
	want := filepath.Join(`C:\Users\me\AppData\Roaming`, "Cursor", "User")
	if got != want {
		t.Fatalf("windows: %s", got)
	}
	got = h.UserDir(Env{GOOS: "darwin", Home: "/Users/me"})
	want = filepath.Join("/Users/me", "Library", "Application Support", "Cursor", "User")
	if got != want {
		t.Fatalf("darwin: %s", got)
	}
	got = h.UserDir(Env{GOOS: "linux", Home: "/home/me"})
	want = filepath.Join("/home/me", ".config", "Cursor", "User")
	if got != want {
		t.Fatalf("linux default: %s", got)
	}
	got = h.UserDir(Env{GOOS: "linux", Home: "/home/me", XDGConfig: "/xdg"})
	want = filepath.Join("/xdg", "Cursor", "User")
	if got != want {
		t.Fatalf("linux xdg: %s", got)
	}
	if len(Hosts) < 9 {
		t.Fatalf("host table has %d rows", len(Hosts))
	}
}
