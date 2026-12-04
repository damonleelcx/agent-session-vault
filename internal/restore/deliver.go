package restore

import (
	"os"
	"path/filepath"
)

// DeliverFile writes a handoff into a project directory.
func DeliverFile(dir, name string, body []byte) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, body, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

// DeliverClipboard hands the text to the caller-supplied clipboard.
func DeliverClipboard(text string, write func(string) error) error {
	if write == nil {
		return os.ErrInvalid
	}
	return write(text)
}
