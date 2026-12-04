package blob

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/klauspost/compress/zstd"
)

// Store is a content-addressed blob directory. Bytes are compressed with zstd
// and published by renaming a temp file in the same directory.
type Store struct {
	Root string
}

func (s Store) Put(r io.Reader) (string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	id := hex.EncodeToString(sum[:])
	final, err := s.path(id)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(final); err == nil {
		return id, nil
	}
	if err := os.MkdirAll(filepath.Dir(final), 0o700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(final), ".part-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	enc, err := zstd.NewWriter(tmp)
	if err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return "", err
	}
	if _, err := enc.Write(raw); err != nil {
		_ = enc.Close()
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return "", err
	}
	if err := enc.Close(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return "", err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return "", err
	}
	if err := os.Rename(tmpName, final); err != nil {
		_ = os.Remove(tmpName)
		return "", err
	}
	return id, nil
}

func (s Store) Get(id string) ([]byte, error) {
	if len(id) != 64 {
		return nil, fmt.Errorf("blob id %q is not a sha256 hex", id)
	}
	path, err := s.path(id)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dec, err := zstd.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer dec.Close()
	raw, err := io.ReadAll(dec)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(raw)
	if hex.EncodeToString(sum[:]) != id {
		return nil, fmt.Errorf("blob %s hash mismatch", id)
	}
	return raw, nil
}

func (s Store) path(id string) (string, error) {
	if len(id) < 4 {
		return "", fmt.Errorf("blob id too short")
	}
	return filepath.Join(s.Root, id[0:2], id[2:4], id+".zst"), nil
}
