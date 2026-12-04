//go:build !windows

package platform

import "os"

// OwnerOnly reports whether path is mode 0700 (directory) or 0600 (file).
func OwnerOnly(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	want := os.FileMode(0o600)
	if info.IsDir() {
		want = 0o700
	}
	return info.Mode().Perm() == want, nil
}

func restrictToCurrentUser(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	mode := os.FileMode(0o600)
	if info.IsDir() {
		mode = 0o700
	}
	return os.Chmod(path, mode)
}
