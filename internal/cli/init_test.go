package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitManualRootAndMachine(t *testing.T) {
	home := t.TempDir()
	archive := t.TempDir()
	var stdout, stderr bytes.Buffer
	env := func(k string) string {
		switch k {
		case "HOME", "USERPROFILE":
			return home
		case "ASV_HOME":
			return archive
		default:
			return ""
		}
	}
	err := Run([]string{"init", "--machine", "box-1", "--root", "codex=/tmp/codex"}, env, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "codex\t/tmp/codex") {
		t.Fatal(stdout.String())
	}
	cfg, err := loadConfig(filepath.Join(archive, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MachineID != "box-1" {
		t.Fatalf("machine %s", cfg.MachineID)
	}
}
