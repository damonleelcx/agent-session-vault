package ingest

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/damonleelcx/agent-session-vault/internal/platform"
)

// SnapshotSQLite copies db, -wal and -shm into dir and returns the copy path.
// It retries when the source size or mtime changes during the copy.
// The source database is never opened with SQLite.
func SnapshotSQLite(src, dir string) (string, error) {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		before, err := os.Stat(src)
		if err != nil {
			return "", err
		}
		dst, err := copySet(src, dir)
		if err != nil {
			last = err
			continue
		}
		after, err := os.Stat(src)
		if err != nil {
			last = err
			continue
		}
		if before.Size() == after.Size() && before.ModTime().Equal(after.ModTime()) {
			return dst, nil
		}
		last = fmt.Errorf("source changed during copy")
		time.Sleep(10 * time.Millisecond)
	}
	if last == nil {
		last = fmt.Errorf("snapshot failed")
	}
	return "", last
}

func copySet(src, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	base := filepath.Base(src)
	dst := filepath.Join(dir, base)
	if err := copyFile(src, dst); err != nil {
		return "", err
	}
	for _, suf := range []string{"-wal", "-shm"} {
		from := src + suf
		if _, err := os.Stat(from); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return "", err
		}
		if err := copyFile(from, dst+suf); err != nil {
			return "", err
		}
	}
	return dst, nil
}

func copyFile(src, dst string) error {
	in, err := platform.OpenRead(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
