package deny

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const marker = "ASV-DENY-MARKER-7f3a"

func TestBlockedPathIsNotOpened(t *testing.T) {
	root := t.TempDir()
	secret := filepath.Join(root, "auth.json")
	if err := os.WriteFile(secret, []byte(marker), 0o600); err != nil {
		t.Fatal(err)
	}
	allowed := filepath.Join(root, "session.jsonl")
	if err := os.WriteFile(allowed, []byte("hello\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Positive control: the marker is really on disk, so a later miss is meaningful.
	raw, err := os.ReadFile(secret)
	if err != nil || !strings.Contains(string(raw), marker) {
		t.Fatalf("positive control failed: %v", err)
	}

	f, err := Open(secret)
	if err == nil {
		f.Close()
		t.Fatal("Open(auth.json) succeeded")
	}
	got, err := Open(allowed)
	if err != nil {
		t.Fatal(err)
	}
	defer got.Close()
	buf := make([]byte, 32)
	n, err := got.Read(buf)
	if err != nil && n == 0 {
		t.Fatal(err)
	}
	if strings.Contains(string(buf[:n]), marker) {
		t.Fatal("allowed file contained the credential marker")
	}
}

func TestRules(t *testing.T) {
	cases := []struct {
		path    string
		blocked bool
	}{
		{`C:\Users\me\.codex\auth.json`, true},
		{`/home/me/.claude/sessions/1.abc.key`, true},
		{`/home/me/.claude/projects/x/session.jsonl`, false},
		{`/home/me/.gemini/Local State`, true},
		{`/home/me/app/Network/Cookies`, true},
		{`/home/me/docs/tokens.md`, false},
		{`/home/me/.claude/credentials.json`, true},
	}
	for _, tc := range cases {
		_, blocked := Check(tc.path)
		if blocked != tc.blocked {
			t.Errorf("Check(%s) blocked=%v, want %v", tc.path, blocked, tc.blocked)
		}
	}
	if _, blocked := KeyBlocked("secret://cursor"); !blocked {
		t.Fatal("secret:// key was allowed")
	}
	if _, blocked := KeyBlocked("composerData:abc"); blocked {
		t.Fatal("composerData key was blocked")
	}
}
