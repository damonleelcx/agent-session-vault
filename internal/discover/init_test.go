package discover

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanHomeReadsEnvAndAliases(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, ".claude-work"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(home, ".codex"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := ScanHome(home, func(k string) string {
		if k == "CLAUDE_CONFIG_DIR" {
			return filepath.Join(home, "custom-claude")
		}
		return ""
	})
	if cfg.ClaudeConfigDir == "" {
		t.Fatal("env not captured")
	}
	var claude, codex int
	for _, r := range cfg.Roots {
		if r.Tool == "claude-code" {
			claude++
		}
		if r.Tool == "codex" {
			codex++
		}
	}
	if claude < 2 || codex != 1 {
		t.Fatalf("roots %+v", cfg.Roots)
	}
}

func TestWSLSkipsDockerDesktop(t *testing.T) {
	roots := WSLRoots("docker-desktop\nUbuntu\n")
	if len(roots) != 1 || roots[0].Label != "Ubuntu" {
		t.Fatalf("%+v", roots)
	}
}

func TestAccountHashUsesDirWhenHintEmpty(t *testing.T) {
	hash, alias := AccountHash("", `C:\Users\me\.claude-work`)
	if alias != ".claude-work" || len(hash) != 64 {
		t.Fatalf("alias %s hash %s", alias, hash)
	}
}
