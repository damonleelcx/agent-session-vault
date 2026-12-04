package restore

import (
	"database/sql"
	"encoding/json"

	"github.com/damonleelcx/agent-session-vault/internal/model"
	_ "modernc.org/sqlite"
)

// GeminiFile is a checkpoint the Gemini CLI layout can resume from.
// Thinking is dropped, same as the other writers.
func GeminiFile(s model.Session, newID, cwd string) (File, error) {
	type msg struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	body := struct {
		SessionID string `json:"sessionId"`
		Cwd       string `json:"cwd"`
		Messages  []msg  `json:"messages"`
	}{SessionID: newID, Cwd: cwd}
	for _, m := range s.Messages {
		text := ""
		for _, p := range m.Parts {
			if p.Kind == "thinking" {
				continue
			}
			text += p.Text
		}
		body.Messages = append(body.Messages, msg{Role: m.Role, Content: text})
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return File{}, err
	}
	return File{Rel: "checkpoints/" + newID + ".json", Body: raw}, nil
}

// ClineFiles writes the two JSON files a Cline task directory keeps.
func ClineFiles(s model.Session, taskID string) ([]File, error) {
	raw, err := json.Marshal(s.Messages)
	if err != nil {
		return nil, err
	}
	return []File{
		{Rel: "tasks/" + taskID + "/api_conversation_history.json", Body: raw},
		{Rel: "tasks/" + taskID + "/ui_messages.json", Body: raw},
	}, nil
}

// CopilotFile writes one JSON transcript.
func CopilotFile(s model.Session, name string) (File, error) {
	raw, err := json.Marshal(s)
	if err != nil {
		return File{}, err
	}
	return File{Rel: "copilot/" + name + ".json", Body: raw}, nil
}

// CursorAppend inserts one bubble into a copy of cursorDiskKV.
// It refuses when Cursor is running. The live database is not a parameter here;
// callers pass a snapshot path.
func CursorAppend(dbPath, composerID, text string, running bool) error {
	if running {
		return ErrBusy
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	key := "bubbleId:" + composerID + ":asv"
	value := `{"type":1,"text":` + jsonString(text) + `}`
	_, err = db.Exec(`INSERT INTO cursorDiskKV(key, value) VALUES(?, ?)`, key, value)
	return err
}

func jsonString(s string) string {
	raw, _ := json.Marshal(s)
	return string(raw)
}

// TierFor reports the restore tier. Writers that have not passed a round trip
// in the target tool stay at R3.
func TierFor(tool string, roundTrip bool) string {
	if !roundTrip {
		return "R3"
	}
	switch tool {
	case "claude-code", "codex":
		return "R1"
	case "gemini-cli":
		return "R2"
	default:
		return "R3"
	}
}
