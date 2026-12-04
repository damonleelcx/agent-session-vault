package restore

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damonleelcx/agent-session-vault/internal/model"
	_ "modernc.org/sqlite"
)

func sample() model.Session {
	return model.Session{
		NativeID: "s1",
		Project:  `D:\repos\demo`,
		Messages: []model.Message{{
			Role: "user",
			Parts: []model.Part{
				{Kind: "thinking", Text: "hidden"},
				{Kind: "text", Text: "hello"},
				{Kind: "file_ref", Text: "main.go"},
				{Kind: "tool_call", Tool: "shell", Text: "go test", JSON: "0"},
			},
		}},
	}
}

func TestHandoffIncludesFilesAndCommands(t *testing.T) {
	body := Handoff(sample(), 20)
	if !strings.Contains(body, "main.go") || !strings.Contains(body, "go test") || !strings.Contains(body, "exit 0") {
		t.Fatalf("%s", body)
	}
	if strings.Contains(body, "hidden") {
		t.Fatal("thinking leaked")
	}
}

func TestGeminiDropsThinking(t *testing.T) {
	file, err := GeminiFile(sample(), "new", "/work")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(file.Body), "hidden") || !strings.Contains(string(file.Body), "hello") {
		t.Fatalf("%s", file.Body)
	}
	if file.Rel != "checkpoints/new.json" {
		t.Fatal(file.Rel)
	}
}

func TestClineAndCopilotFiles(t *testing.T) {
	files, err := ClineFiles(sample(), "task-1")
	if err != nil || len(files) != 2 {
		t.Fatal(err)
	}
	copilot, err := CopilotFile(sample(), "chat")
	if err != nil || !strings.Contains(copilot.Rel, "copilot/chat.json") {
		t.Fatal(err)
	}
}

func TestCursorAppendRefusesWhileRunning(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.vscdb")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE cursorDiskKV(key TEXT, value TEXT)`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if err := CursorAppend(path, "c1", "hello", true); !errors.Is(err, ErrBusy) {
		t.Fatalf("running %v", err)
	}
	if err := CursorAppend(path, "c1", "hello", false); err != nil {
		t.Fatal(err)
	}
	if TierFor("cursor", false) != "R3" || TierFor("claude-code", true) != "R1" {
		t.Fatal("tier")
	}
}

func TestEveryToolHasHandoff(t *testing.T) {
	if len(ToolNames) != 21 {
		t.Fatalf("tools %d", len(ToolNames))
	}
	for _, tool := range ToolNames {
		plan := RestorePath(tool)
		if !strings.Contains(plan, "R3") {
			t.Fatalf("%s %s", tool, plan)
		}
	}
}
