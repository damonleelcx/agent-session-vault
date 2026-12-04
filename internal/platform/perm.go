package platform

import "os"

// SecureDir creates path so only the current user can read it.
// Failure is returned. Callers must refuse to start when this fails.
func SecureDir(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	return restrictToCurrentUser(path)
}

// SecureFile tightens an existing file the same way.
func SecureFile(path string) error {
	return restrictToCurrentUser(path)
}
