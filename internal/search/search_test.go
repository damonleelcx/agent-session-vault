package search

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/damonleelcx/agent-session-vault/internal/model"
)

func TestTrigramFindsChinese(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "vault.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	err = Insert(db, "src", model.Session{
		NativeID: "n1",
		Title:    "t",
		Messages: []model.Message{{Role: "user", Parts: []model.Part{{Kind: "text", Text: "请用中文说明这段路径"}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	hits, err := Query(db, "中文说明")
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("hits %d", len(hits))
	}
}

func TestHalfMillion(t *testing.T) {
	if os.Getenv("ASV_PERF") != "1" {
		t.Skip("set ASV_PERF=1")
	}
	db, err := Open(filepath.Join(t.TempDir(), "vault.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	elapsed, err := SeedMany(db, 500000)
	if err != nil {
		t.Fatal(err)
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("query %s", elapsed)
	}
	t.Logf("500k query %s", elapsed)
}
