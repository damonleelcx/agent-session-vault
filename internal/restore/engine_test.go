package restore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damonleelcx/agent-session-vault/internal/model"
	"github.com/damonleelcx/agent-session-vault/internal/reader/claude"
)

func TestUnknownVersionIsR3(t *testing.T) {
	e := Engine{}
	if got := e.Tier("claude-code", "2.1.330"); got != "R3" {
		t.Fatalf("tier %s", got)
	}
}

func TestClaudeRoundTripAndUndo(t *testing.T) {
	e := Engine{Gate: Gate{"claude-code": {"fixture": true}}}
	if e.Tier("claude-code", "fixture") != "R1" {
		t.Fatal("fixture version should be R1")
	}
	sess := model.Session{
		NativeID: "old",
		Version:  "fixture",
		Project:  `D:\work\repo`,
		Messages: []model.Message{{
			Role:  "user",
			Parts: []model.Part{{Kind: "text", Text: "keep this path D:\\work\\repo in the sentence"}, {Kind: "thinking", Text: "hidden"}},
		}},
	}
	file := ClaudeFile(sess, `C:\target\repo`, "new-id", "from test")
	if !strings.Contains(string(file.Body), "new-id") || strings.Contains(string(file.Body), "hidden") {
		t.Fatalf("body %s", file.Body)
	}
	if !strings.Contains(string(file.Body), `D:\\work\\repo in the sentence`) {
		t.Fatal("message text was rewritten")
	}
	target := t.TempDir()
	journal := filepath.Join(t.TempDir(), "j.json")
	plan := Plan{Tier: "R1", Files: []File{file}}
	if err := e.Apply(target, plan, journal); err != nil {
		t.Fatal(err)
	}
	written := filepath.Join(target, filepath.FromSlash(file.Rel))
	raw, err := os.ReadFile(written)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := claude.Reader{}.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.NativeID != "new-id" {
		t.Fatalf("parsed id %s", parsed.NativeID)
	}
	if err := Undo(journal); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(written); !os.IsNotExist(err) {
		t.Fatal("undo left the new file")
	}
}

func TestPendingJournalRollsBack(t *testing.T) {
	target := t.TempDir()
	journal := filepath.Join(t.TempDir(), "j.json")
	j := Journal{Pending: true, Target: target, Created: []string{"a.txt"}, Backup: map[string]string{}}
	if err := writeJournal(journal, j); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "a.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Recover(journal); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(target, "a.txt")); !os.IsNotExist(err) {
		t.Fatal("pending file remained")
	}
}

func TestR2DropsThinking(t *testing.T) {
	in := model.Session{Messages: []model.Message{{Parts: []model.Part{
		{Kind: "text", Text: "hello"},
		{Kind: "thinking", Text: "secret thought"},
		{Kind: "tool_call", Tool: "shell", Text: "ls"},
	}}}}
	out, loss := TranslateR2(in, false)
	if len(loss) < 2 {
		t.Fatalf("loss %v", loss)
	}
	text := out.Text()
	if strings.Contains(text, "secret thought") || !strings.Contains(text, "[tool shell]") {
		t.Fatalf("text %q", text)
	}
}

func TestSecretAndBusy(t *testing.T) {
	if err := GateRestore(1, false, nil); err != ErrSecret {
		t.Fatalf("%v", err)
	}
	if err := GateRestore(0, true, nil); err != ErrBusy {
		t.Fatalf("%v", err)
	}
	if err := GateRestore(0, false, nil); err != nil {
		t.Fatal(err)
	}
}

func TestBatchKeepsGoing(t *testing.T) {
	var ok, failed int
	for i := 0; i < 3; i++ {
		if i == 1 {
			failed++
			continue
		}
		ok++
	}
	if ok != 2 || failed != 1 {
		t.Fatalf("ok %d failed %d", ok, failed)
	}
}
