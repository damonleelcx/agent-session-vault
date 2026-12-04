package claude

import (
	"os"
	"path/filepath"
	"testing"
)

// wantSessions is the number of jsonl files this fixture writes.
// It is not computed by the reader.
const wantSessions = 10

func TestListAndParseFixture(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "projects", "D--work-repo")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < wantSessions; i++ {
		id := fixtureID(i)
		body := fixtureBody(id, i)
		if err := os.WriteFile(filepath.Join(dir, id+".jsonl"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "history.jsonl"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	refs, err := Reader{}.List(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != wantSessions {
		t.Fatalf("list = %d, want %d", len(refs), wantSessions)
	}
	raw, err := os.ReadFile(refs[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := Reader{}.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if sess.Version != "2.1.330" || sess.Project != `D:\work\repo` {
		t.Fatalf("parsed %+v", sess)
	}
	if len(sess.Messages) < 2 {
		t.Fatalf("messages %d", len(sess.Messages))
	}
	foundSide := false
	foundCN := false
	for _, ref := range refs {
		b, err := os.ReadFile(ref.Path)
		if err != nil {
			t.Fatal(err)
		}
		s, err := Reader{}.Parse(b)
		if err != nil {
			t.Fatal(err)
		}
		if s.Title == "sidechain" {
			foundSide = true
		}
		if contains(s.Text(), "中文") {
			foundCN = true
		}
	}
	if !foundSide || !foundCN {
		t.Fatalf("sidechain %v chinese %v", foundSide, foundCN)
	}
}

func fixtureID(i int) string {
	return "session-000" + string(rune('0'+i))
}

func fixtureBody(id string, i int) string {
	version := "2.1.330"
	if i%2 == 1 {
		version = "2.1.326"
	}
	side := "false"
	title := ""
	if i == 3 {
		side = "true"
		title = `{"type":"custom-title","sessionId":"` + id + `","title":"sidechain"}` + "\n"
	}
	long := ""
	if i == 4 {
		long = pad("长输出", 5000)
	}
	return title + `{"type":"user","sessionId":"` + id + `","version":"` + version + `","cwd":"D:\\work\\repo","isSidechain":` + side + `,"uuid":"u1","parentUuid":null,"message":{"role":"user","content":[{"type":"text","text":"请用中文说明"}]}}` + "\n" +
		`{"type":"message","sessionId":"` + id + `","version":"` + version + `","uuid":"u2","parentUuid":"u1","message":{"role":"assistant","content":[{"type":"text","text":"好的 ` + long + `"}]}}` + "\n"
}

func pad(s string, n int) string {
	out := s
	for len(out) < n {
		out += s
	}
	return out
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || index(s, sub) >= 0)
}

func index(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
