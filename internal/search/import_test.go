package search

import (
	"path/filepath"
	"testing"

	"github.com/damonleelcx/agent-session-vault/internal/model"
)

func TestImportKeepsMachineAndDedupes(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "vault.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := model.Session{NativeID: "n1", Title: "t", Messages: []model.Message{{Role: "user", Parts: []model.Part{{Text: "hello bundle"}}}}}
	created, err := ImportSession(db, "machine-a", "codex", s)
	if err != nil || !created {
		t.Fatal(err)
	}
	again, err := ImportSession(db, "machine-a", "codex", s)
	if err != nil || again {
		t.Fatalf("dup created=%v %v", again, err)
	}
	other, err := ImportSession(db, "machine-b", "codex", s)
	if err != nil || !other {
		t.Fatal(err)
	}
	var n int
	var machine, origin string
	if err := db.QueryRow(`SELECT COUNT(*), MIN(src.machine_id), MIN(s.origin) FROM session s JOIN source src ON src.id = s.source_id WHERE s.native_id = 'n1'`).Scan(&n, &machine, &origin); err != nil {
		t.Fatal(err)
	}
	if n != 2 || origin != "imported" {
		t.Fatalf("n=%d origin=%s machine=%s", n, origin, machine)
	}
}
