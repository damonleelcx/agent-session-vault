package home

import (
	"os"
	"path/filepath"

	"github.com/damonleelcx/agent-session-vault/internal/platform"
)

// Layout is the on-disk archive. DefaultRoot is the only place that knows
// the platform default. Tests pass their own Root.
type Layout struct {
	Root string
}

func DefaultRoot() (string, error) {
	base, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, ".asv"), nil
}

func (l Layout) Ensure() error {
	for _, dir := range []string{
		l.Root,
		l.Blobs(),
		l.RestoreBackups(),
	} {
		if err := platform.SecureDir(dir); err != nil {
			return err
		}
	}
	return nil
}

func (l Layout) DB() string             { return filepath.Join(l.Root, "vault.db") }
func (l Layout) Blobs() string          { return filepath.Join(l.Root, "blobs") }
func (l Layout) RestoreBackups() string { return filepath.Join(l.Root, "restore-backups") }
func (l Layout) Config() string         { return filepath.Join(l.Root, "config.toml") }
func (l Layout) Alerts() string         { return filepath.Join(l.Root, "alerts.log") }
