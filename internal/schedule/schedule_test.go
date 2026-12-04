package schedule

import "testing"

func TestEveryPlatformCatchesUp(t *testing.T) {
	for _, goos := range []string{"windows", "darwin", "linux"} {
		text := Render(goos, "/usr/local/bin/asv")
		if !MissedRun(text) {
			t.Fatalf("%s unit has no catch-up: %s", goos, text)
		}
		if !contains(text, "6") {
			t.Fatalf("%s missing interval", goos)
		}
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || index(s, sub) >= 0)
}

func index(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
