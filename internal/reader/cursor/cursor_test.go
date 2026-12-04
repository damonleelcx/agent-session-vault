package cursor

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/damonleelcx/agent-session-vault/internal/ingest"
	_ "modernc.org/sqlite"
)

const wantSessions = 10

func TestListSkipsSecrets(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "state.vscdb")
	db, err := sql.Open("sqlite", src)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE cursorDiskKV (key TEXT, value BLOB);
		CREATE TABLE composerHeaders (composerId TEXT, value TEXT);
		CREATE TABLE ItemTable (key TEXT, value BLOB);`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < wantSessions; i++ {
		id := "c" + string(rune('a'+i))
		val := `{"composerId":"` + id + `","text":"会话 ` + id + ` 中文","name":"t"}`
		if _, err := db.Exec(`INSERT INTO cursorDiskKV(key, value) VALUES (?, ?)`, "composerData:"+id, val); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO composerHeaders(composerId, value) VALUES (?, ?)`, id, val); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO cursorDiskKV(key, value) VALUES ('agentKv:not-a-session', 'x')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO ItemTable(key, value) VALUES ('secret://token', 'MUST_NOT_READ')`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := ingest.SnapshotSQLite(src, filepath.Join(dir, "snap"))
	if err != nil {
		t.Fatal(err)
	}
	refs, err := Reader{}.List(snap)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != wantSessions {
		t.Fatalf("list %d", len(refs))
	}
	for _, ref := range refs {
		if stringsContains(ref.Value, "MUST_NOT_READ") || stringsContains(ref.ID, "secret") {
			t.Fatal("secret value was read")
		}
	}
	after, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("source bytes changed")
	}
}

func TestAssembleReadsBubblesInOrder(t *testing.T) {
	composer := []byte(`{"composerId":"c1","name":"Title","createdAt":1794204322950}`)
	user := []byte(`{"type":1,"text":"please look","createdAt":"2026-01-01T00:00:01Z"}`)
	assistant := []byte(`{"type":2,"text":"done","createdAt":"2026-01-01T00:00:02Z","toolFormerData":{"name":"shell","result":"ok"}}`)
	early := []byte(`{"type":1,"text":"first","createdAt":"2026-01-01T00:00:00Z"}`)
	s, err := Assemble(composer, [][]byte{user, assistant, early})
	if err != nil {
		t.Fatal(err)
	}
	if s.Title != "Title" || len(s.Messages) != 3 {
		t.Fatalf("%d messages title %q", len(s.Messages), s.Title)
	}
	if s.Messages[0].Parts[0].Text != "first" || s.Messages[1].Role != "user" || s.Messages[2].Role != "assistant" {
		t.Fatalf("%+v", s.Messages)
	}
	if s.Messages[2].Parts[1].Tool != "shell" {
		t.Fatalf("tool %+v", s.Messages[2].Parts)
	}
}

func stringsContains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0))
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
