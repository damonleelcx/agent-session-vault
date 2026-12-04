package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestVersionFlag(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "asv")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", exe, "-ldflags", "-X github.com/damonleelcx/agent-session-vault/internal/cli.version=0.0.0-test", ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	got, err := exec.Command(exe, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("run: %v\n%s", err, got)
	}
	if string(got) != "0.0.0-test\n" && string(got) != "0.0.0-test\r\n" {
		t.Fatalf("version = %q", got)
	}
}
