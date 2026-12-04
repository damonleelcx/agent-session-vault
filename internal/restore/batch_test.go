package restore

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestUndoLeavesContinuedFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatal(err)
	}
	plan := Plan{Tier: "R1", Files: []File{{Rel: "a.txt", Body: []byte("new")}}}
	journal := filepath.Join(dir, "j.json")
	if err := (Engine{}).Apply(target, plan, journal); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "a.txt"), []byte("user kept going"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := Undo(journal)
	if !errors.Is(err, ErrContinued) {
		t.Fatalf("undo %v", err)
	}
	body, err := os.ReadFile(filepath.Join(target, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "user kept going" {
		t.Fatalf("body %s", body)
	}
}

func TestUndoRemovesUnchangedCreatedFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatal(err)
	}
	plan := Plan{Tier: "R1", Files: []File{{Rel: "a.txt", Body: []byte("new")}}}
	journal := filepath.Join(dir, "j.json")
	if err := (Engine{}).Apply(target, plan, journal); err != nil {
		t.Fatal(err)
	}
	if err := Undo(journal); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(target, "a.txt")); !os.IsNotExist(err) {
		t.Fatal("unchanged file was kept")
	}
}

func TestApplyEachVerifiesEveryItem(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatal(err)
	}
	items := []Item{
		{ID: "one", Plan: Plan{Tier: "R3", Files: []File{{Rel: "one.md", Body: []byte("one")}}}},
		{ID: "two", Plan: Plan{Tier: "R3", Files: []File{{Rel: "two.md", Body: []byte("two")}}}},
	}
	got := (Engine{}).ApplyEach(target, dir, items)
	if len(got) != 2 || !got[0].OK || !got[1].OK {
		t.Fatalf("%+v", got)
	}
	if err := os.WriteFile(filepath.Join(target, "two.md"), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Verify(target, items[1].Plan); err == nil {
		t.Fatal("changed file verified")
	}
}
