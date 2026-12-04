// Package jsonfile reads Cline, Copilot, Gemini CLI, and OpenHands fixtures.
// Shapes follow 技术方案 §5. They were not captured from this machine.
package jsonfile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/model"
)

type Ref struct {
	ID    string
	Path  string
	Extra string
	Tool  string
}

func ListCline(root string) ([]Ref, error) {
	var out []Ref
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if d.Name() != "api_conversation_history.json" {
			return nil
		}
		ui := filepath.Join(filepath.Dir(path), "ui_messages.json")
		out = append(out, Ref{ID: filepath.Base(filepath.Dir(path)), Path: path, Extra: ui, Tool: "cline"})
		return nil
	})
	return out, err
}

func ListCopilot(root string) ([]Ref, error) {
	dir := filepath.Join(root, "chatSessions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Ref
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		out = append(out, Ref{ID: strings.TrimSuffix(e.Name(), ".json"), Path: filepath.Join(dir, e.Name()), Tool: "copilot"})
	}
	return out, nil
}

func ListGemini(root string) ([]Ref, error) {
	var out []Ref
	base := filepath.Join(root, "tmp")
	err := filepath.WalkDir(base, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".json") {
			return nil
		}
		if filepath.Base(filepath.Dir(path)) != "chats" {
			return nil
		}
		out = append(out, Ref{ID: strings.TrimSuffix(d.Name(), ".json"), Path: path, Tool: "gemini-cli"})
		return nil
	})
	if os.IsNotExist(err) {
		return nil, nil
	}
	return out, err
}

func ListOpenHands(root string) ([]Ref, error) {
	dir := filepath.Join(root, "sessions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Ref
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		events := filepath.Join(dir, e.Name(), "events.jsonl")
		if _, err := os.Stat(events); err != nil {
			continue
		}
		out = append(out, Ref{ID: e.Name(), Path: events, Tool: "openhands"})
	}
	return out, nil
}

func ParseJSONMessages(raw []byte) (model.Session, error) {
	s := model.Session{Status: "ok"}
	var arr []map[string]any
	if err := json.Unmarshal(raw, &arr); err == nil {
		for _, row := range arr {
			role, _ := row["role"].(string)
			if role == "" {
				role = "assistant"
			}
			text, _ := row["content"].(string)
			if text == "" {
				text, _ = row["text"].(string)
			}
			if text != "" {
				s.Messages = append(s.Messages, model.Message{Role: role, Parts: []model.Part{{Kind: "text", Text: text}}})
			}
		}
		return s, nil
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		s.Status = "failed"
		return s, nil
	}
	if v, _ := obj["version"].(float64); v > 0 {
		s.Version = "copilot-object"
	}
	rows, _ := obj["requests"].([]any)
	if rows == nil {
		rows, _ = obj["messages"].([]any)
	}
	for _, item := range rows {
		m, _ := item.(map[string]any)
		if m == nil {
			continue
		}
		text, _ := m["message"].(string)
		if text == "" {
			text, _ = m["text"].(string)
		}
		role, _ := m["role"].(string)
		if role == "" {
			role = "user"
		}
		s.Messages = append(s.Messages, model.Message{Role: role, Parts: []model.Part{{Kind: "text", Text: text}}})
	}
	if len(s.Messages) == 0 {
		s.Status = "failed"
	}
	return s, nil
}
