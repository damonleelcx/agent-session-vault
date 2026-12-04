package codex

import (
	"os"
	"path/filepath"
	"testing"
)

const wantSessions = 10

func TestListAndParse(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "sessions", "2026", "11", "24")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < wantSessions; i++ {
		ver := "0.171.0-alpha.13.2"
		if i == 1 {
			ver = "0.169.0-alpha.11.1"
		}
		id := "rollout-2026-11-24T00-00-0" + string(rune('0'+i)) + "-sid"
		body := `{"type":"session_meta","payload":{"session_id":"` + id + `","cwd":"D:\\work\\repo","cli_version":"` + ver + `","timestamp":"2026-11-24T00:00:00Z"}}` + "\n" +
			`{"type":"event_msg","payload":{"type":"user_message","message":"请用中文"}}` + "\n" +
			`{"type":"response_item","payload":{"type":"message","role":"assistant","item":{"content":[{"type":"output_text","text":"好"}]}}}` + "\n"
		if err := os.WriteFile(filepath.Join(dir, id+".jsonl"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	refs, err := Reader{}.List(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != wantSessions {
		t.Fatalf("list %d", len(refs))
	}
	raw, err := os.ReadFile(refs[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Reader{}.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if s.Version == "" || s.Project != `D:\work\repo` || len(s.Messages) < 2 {
		t.Fatalf("%+v", s)
	}
}
