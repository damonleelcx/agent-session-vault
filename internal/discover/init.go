package discover

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
)

type Root struct {
	Tool  string
	Path  string
	Label string
}

type Config struct {
	MachineID       string
	ClaudeConfigDir string
	CodexHome       string
	Roots           []Root
}

// ScanHome records CLAUDE_CONFIG_DIR, CODEX_HOME, and ~/.claude* ~/.codex* directories.
func ScanHome(home string, env func(string) string) Config {
	cfg := Config{MachineID: "local"}
	cfg.ClaudeConfigDir = env("CLAUDE_CONFIG_DIR")
	cfg.CodexHome = env("CODEX_HOME")
	if cfg.ClaudeConfigDir != "" {
		cfg.Roots = append(cfg.Roots, Root{Tool: "claude-code", Path: cfg.ClaudeConfigDir, Label: label(cfg.ClaudeConfigDir)})
	}
	if cfg.CodexHome != "" {
		cfg.Roots = append(cfg.Roots, Root{Tool: "codex", Path: cfg.CodexHome, Label: label(cfg.CodexHome)})
	}
	entries, err := os.ReadDir(home)
	if err != nil {
		return cfg
	}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() {
			continue
		}
		switch {
		case strings.HasPrefix(name, ".claude"):
			cfg.Roots = append(cfg.Roots, Root{Tool: "claude-code", Path: filepath.Join(home, name), Label: name})
		case strings.HasPrefix(name, ".codex"):
			cfg.Roots = append(cfg.Roots, Root{Tool: "codex", Path: filepath.Join(home, name), Label: name})
		}
	}
	return cfg
}

func label(path string) string { return baseName(path) }

// AccountHash hashes a non-secret label. Empty input uses the directory name.
func AccountHash(hint, dir string) (hash, alias string) {
	alias = hint
	if alias == "" {
		alias = baseName(dir)
	}
	sum := sha256.Sum256([]byte(alias))
	return hex.EncodeToString(sum[:]), alias
}

// WSLRoots turns distro names into UNC roots. run is injected so tests do not call wsl.
func baseName(path string) string {
	path = strings.ReplaceAll(path, `\`, `/`)
	return filepath.Base(path)
}

func WSLRoots(out string) []Root {
	var roots []Root
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(strings.Trim(line, "\x00"))
		if name == "" || name == "docker-desktop" {
			continue
		}
		roots = append(roots, Root{Tool: "wsl", Path: `\\wsl$\` + name + `\home`, Label: name})
	}
	return roots
}
