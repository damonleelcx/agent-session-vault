package export

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/klauspost/compress/zstd"
)

type Manifest struct {
	Version  string   `json:"version"`
	Machine  string   `json:"machine"`
	Sessions []string `json:"sessions"`
	Blobs    []Blob   `json:"blobs"`
}

type Blob struct {
	Hash string `json:"hash"`
	Size int    `json:"size"`
}

func Write(w io.Writer, man Manifest, blobs map[string][]byte) error {
	zw, err := zstd.NewWriter(w)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(zw)
	raw, err := json.Marshal(man)
	if err != nil {
		return err
	}
	if err := writeTar(tw, "manifest.json", raw); err != nil {
		return err
	}
	for hash, body := range blobs {
		if err := writeTar(tw, "blobs/"+hash, body); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return zw.Close()
}

func Read(r io.Reader) (Manifest, map[string][]byte, error) {
	zr, err := zstd.NewReader(r)
	if err != nil {
		return Manifest{}, nil, err
	}
	defer zr.Close()
	tr := tar.NewReader(zr)
	var man Manifest
	blobs := map[string][]byte{}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Manifest{}, nil, err
		}
		body, err := io.ReadAll(tr)
		if err != nil {
			return Manifest{}, nil, err
		}
		if hdr.Name == "manifest.json" {
			if err := json.Unmarshal(body, &man); err != nil {
				return Manifest{}, nil, err
			}
			continue
		}
		blobs[trimPrefix(hdr.Name, "blobs/")] = body
	}
	for _, blob := range man.Blobs {
		body, ok := blobs[blob.Hash]
		if !ok {
			return Manifest{}, nil, fmt.Errorf("missing blob %s", blob.Hash)
		}
		sum := sha256.Sum256(body)
		if hex.EncodeToString(sum[:]) != blob.Hash {
			return Manifest{}, nil, fmt.Errorf("hash mismatch %s", blob.Hash)
		}
	}
	return man, blobs, nil
}

func Hash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func writeTar(tw *tar.Writer, name string, body []byte) error {
	hdr := &tar.Header{Name: name, Mode: 0o600, Size: int64(len(body)), ModTime: time.Unix(0, 0)}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	_, err := tw.Write(body)
	return err
}

func trimPrefix(s, prefix string) string {
	if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
		return s[len(prefix):]
	}
	return s
}

// RoundTrip is a helper for tests.
func RoundTrip(man Manifest, blobs map[string][]byte) (Manifest, map[string][]byte, error) {
	var buf bytes.Buffer
	if err := Write(&buf, man, blobs); err != nil {
		return Manifest{}, nil, err
	}
	return Read(&buf)
}
