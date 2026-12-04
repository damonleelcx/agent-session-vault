package ingest

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"

	"github.com/damonleelcx/agent-session-vault/internal/platform"
)

// Cursor is the incremental position of an append-only JSONL file.
// Prefix is the sha256 hex of the bytes that were previously committed.
type Cursor struct {
	Size   int64
	Prefix string
}

// ReadJSONL reads only complete lines. A trailing partial line is left for
// the next round. If the bytes before Cursor.Size changed, the whole file is read.
func ReadJSONL(path string, prev Cursor) (fresh []byte, next Cursor, err error) {
	f, err := platform.OpenRead(path)
	if err != nil {
		return nil, Cursor{}, err
	}
	defer f.Close()
	all, err := io.ReadAll(f)
	if err != nil {
		return nil, Cursor{}, err
	}
	complete := all
	if i := lastNewline(all); i >= 0 {
		complete = all[:i+1]
	} else if len(all) > 0 && all[len(all)-1] != '\n' {
		complete = nil
	}
	if prev.Size > 0 && int64(len(all)) >= prev.Size {
		prefix := all[:prev.Size]
		if hex.EncodeToString(hash(prefix)) == prev.Prefix && int64(len(complete)) >= prev.Size {
			fresh = complete[prev.Size:]
			next = Cursor{Size: int64(len(complete)), Prefix: hex.EncodeToString(hash(complete))}
			return fresh, next, nil
		}
	}
	next = Cursor{Size: int64(len(complete)), Prefix: hex.EncodeToString(hash(complete))}
	return complete, next, nil
}

func lastNewline(b []byte) int {
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] == '\n' {
			return i
		}
	}
	return -1
}

func hash(b []byte) []byte {
	sum := sha256.Sum256(b)
	return sum[:]
}

// ReadStableJSON reads a whole JSON file twice and accepts it only when the
// hash does not change between the two reads.
func ReadStableJSON(path string) ([]byte, error) {
	first, err := hashFile(path)
	if err != nil {
		return nil, err
	}
	f, err := platform.OpenRead(path)
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(f)
	_ = f.Close()
	if err != nil {
		return nil, err
	}
	second, err := hashFile(path)
	if err != nil {
		return nil, err
	}
	if first != second {
		return nil, fmt.Errorf("file %s changed while reading", path)
	}
	return body, nil
}

func hashFile(path string) (string, error) {
	f, err := platform.OpenRead(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// HashMismatch is used by tests to prove the stable-read comparison fires.
func SameHash(a, b string) error {
	if a != b {
		return fmt.Errorf("hash mismatch")
	}
	return nil
}

// StatUnchanged reports whether size and mtime are still the values captured earlier.
func StatUnchanged(path string, size int64, mod os.FileInfo) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Size() == size && info.ModTime().Equal(mod.ModTime())
}
