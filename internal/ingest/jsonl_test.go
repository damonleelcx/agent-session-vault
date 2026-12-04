package ingest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJSONLStopsAtPartialLineAndResumes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(path, []byte("{\"a\":1}\n{\"b\":"), 0o600); err != nil {
		t.Fatal(err)
	}
	fresh, cur, err := ReadJSONL(path, Cursor{})
	if err != nil {
		t.Fatal(err)
	}
	if string(fresh) != "{\"a\":1}\n" {
		t.Fatalf("fresh %q", fresh)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("2}\n"); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	fresh, _, err = ReadJSONL(path, cur)
	if err != nil {
		t.Fatal(err)
	}
	if string(fresh) != "{\"b\":2}\n" {
		t.Fatalf("resumed %q", fresh)
	}
}

func TestJSONLPrefixChangeRereads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(path, []byte("{\"a\":1}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, cur, err := ReadJSONL(path, Cursor{})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{\"a\":9}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fresh, _, err := ReadJSONL(path, cur)
	if err != nil {
		t.Fatal(err)
	}
	if string(fresh) != "{\"a\":9}\n" {
		t.Fatalf("reread %q", fresh)
	}
}

func TestStableJSONRejectsHashMismatch(t *testing.T) {
	if err := SameHash("abc", "abd"); err == nil {
		t.Fatal("mismatch was accepted")
	}
	path := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(path, []byte(`{"ok":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	body, err := ReadStableJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != `{"ok":true}` {
		t.Fatalf("body %s", body)
	}
}
