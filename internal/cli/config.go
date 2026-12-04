package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/discover"
)

func saveConfig(path string, cfg discover.Config) error {
	var b strings.Builder
	fmt.Fprintf(&b, "machine_id = %q\n", cfg.MachineID)
	for _, r := range cfg.Roots {
		b.WriteString("\n[[roots]]\n")
		fmt.Fprintf(&b, "tool = %q\npath = %q\nlabel = %q\n", r.Tool, r.Path, r.Label)
	}
	return os.WriteFile(path, []byte(b.String()), 0o600)
}

func loadConfig(path string) (discover.Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return discover.Config{}, err
	}
	defer f.Close()
	var cfg discover.Config
	var cur *discover.Root
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if line == "[[roots]]" {
			if cur != nil {
				cfg.Roots = append(cfg.Roots, *cur)
			}
			cur = &discover.Root{}
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = unquote(strings.TrimSpace(val))
		switch key {
		case "machine_id":
			cfg.MachineID = val
		case "tool":
			if cur != nil {
				cur.Tool = val
			}
		case "path":
			if cur != nil {
				cur.Path = val
			}
		case "label":
			if cur != nil {
				cur.Label = val
			}
		}
	}
	if cur != nil {
		cfg.Roots = append(cfg.Roots, *cur)
	}
	return cfg, sc.Err()
}

func unquote(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
		s = strings.ReplaceAll(s, `\"`, `"`)
		s = strings.ReplaceAll(s, `\\`, `\`)
	}
	return s
}
