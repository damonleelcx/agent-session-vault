package encode

import "testing"

func TestClaudeProjectDirWindowsSamples(t *testing.T) {
	samples := []struct{ cwd, dir string }{
		{`D:\repos`, `D--repos`},
		{`D:\repos\roadmap`, `D--repos-roadmap`},
		{`D:\repos\Law-Med-agent`, `D--repos-Law-Med-agent`},
	}
	for _, s := range samples {
		if got := ClaudeProjectDir(s.cwd); got != s.dir {
			t.Fatalf("ClaudeProjectDir(%q)=%q, want %q", s.cwd, got, s.dir)
		}
	}
}

func TestClaudeProjectDirPOSIXRule(t *testing.T) {
	// Same character rule, not a measured macOS or Linux directory listing.
	if got := ClaudeProjectDir("/home/me/repo"); got != "-home-me-repo" {
		t.Fatalf("got %q", got)
	}
}
