package jsonfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClineKeepsBothFiles(t *testing.T) {
	root := t.TempDir()
	task := filepath.Join(root, "tasks", "t1")
	if err := os.MkdirAll(task, 0o700); err != nil {
		t.Fatal(err)
	}
	api := `[{"role":"user","content":"运行测试"},{"role":"assistant","content":"好"}]`
	ui := `[{"role":"user","text":"运行测试"}]`
	if err := os.WriteFile(filepath.Join(task, "api_conversation_history.json"), []byte(api), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(task, "ui_messages.json"), []byte(ui), 0o600); err != nil {
		t.Fatal(err)
	}
	refs, err := ListCline(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 1 || refs[0].Extra == "" {
		t.Fatalf("%+v", refs)
	}
	if _, err := os.Stat(refs[0].Path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(refs[0].Extra); err != nil {
		t.Fatal("ui file missing")
	}
	s, err := ParseJSONMessages([]byte(api))
	if err != nil || len(s.Messages) != 2 {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestCopilotTwoShapes(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "chatSessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	old := `[{"role":"user","content":"old shape"}]`
	neu := `{"version":3,"requests":[{"role":"user","message":"new shape"}]}`
	if err := os.WriteFile(filepath.Join(dir, "a.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.json"), []byte(neu), 0o600); err != nil {
		t.Fatal(err)
	}
	refs, err := ListCopilot(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 2 {
		t.Fatalf("list %d", len(refs))
	}
	s, err := ParseJSONMessages([]byte(neu))
	if err != nil || s.Messages[0].Parts[0].Text != "new shape" {
		t.Fatalf("%+v", s)
	}
}

func TestGeminiAndOpenHandsCounts(t *testing.T) {
	gem := t.TempDir()
	chat := filepath.Join(gem, "tmp", "abc", "chats")
	if err := os.MkdirAll(chat, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(chat, "one.json"), []byte(`[{"role":"user","content":"hi"}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	refs, err := ListGemini(gem)
	if err != nil || len(refs) != 1 {
		t.Fatalf("%v %+v", err, refs)
	}
	oh := t.TempDir()
	ev := filepath.Join(oh, "sessions", "s1")
	if err := os.MkdirAll(ev, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ev, "events.jsonl"), []byte("{\"type\":\"message\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	orefs, err := ListOpenHands(oh)
	if err != nil || len(orefs) != 1 {
		t.Fatalf("%v %+v", err, orefs)
	}
}
