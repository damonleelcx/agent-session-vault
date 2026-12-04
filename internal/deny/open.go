package deny

import "os"

// Open opens path read-only after the credential check.
// A blocked path returns an error and does not call os.Open.
func Open(path string) (*os.File, error) {
	if rule, blocked := Check(path); blocked {
		return nil, Refuse(path, rule)
	}
	return os.Open(path)
}
