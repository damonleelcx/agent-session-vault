package blob

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPutGetRoundTripAndAddress(t *testing.T) {
	dir := t.TempDir()
	s := Store{Root: dir}
	body := []byte("原文优先\nline two\r\nstays\n")
	id1, err := s.Put(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	id2, err := s.Put(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if id1 != id2 {
		t.Fatalf("content address changed: %s vs %s", id1, id2)
	}
	got, err := s.Get(id1)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, body) {
		t.Fatalf("round trip changed bytes\n got %q\nwant %q", got, body)
	}
	matches, err := filepath.Glob(filepath.Join(dir, "*", "*", "*.zst"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("blob files = %d, want 1 (%v)", len(matches), matches)
	}
	parts, err := filepath.Glob(filepath.Join(dir, "*", "*", ".part-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 0 {
		t.Fatalf("temp files left behind: %v", parts)
	}
	onDisk, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(onDisk) < 4 || onDisk[0] != 0x28 || onDisk[1] != 0xB5 || onDisk[2] != 0x2F || onDisk[3] != 0xFD {
		t.Fatalf("on-disk blob is not a zstd frame: %x", onDisk[:min(8, len(onDisk))])
	}
	if !strings.HasSuffix(matches[0], id1+".zst") {
		t.Fatalf("path %s does not end with the content hash", matches[0])
	}

	big := bytes.Repeat([]byte("原文优先的长输出。"), 4000)
	bigID, err := s.Put(bytes.NewReader(big))
	if err != nil {
		t.Fatal(err)
	}
	bigPath, err := s.path(bigID)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(bigPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() >= int64(len(big)) {
		t.Fatalf("compressed size %d is not smaller than raw %d", info.Size(), len(big))
	}
	gotBig, err := s.Get(bigID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotBig, big) {
		t.Fatal("large blob round trip mismatch")
	}
}
