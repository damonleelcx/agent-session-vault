package codex

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/model"
)

type Reader struct{}

func (Reader) Tool() string { return "codex" }

type Ref struct {
	ID   string
	Path string
}

func (Reader) List(root string) ([]Ref, error) {
	var out []Ref
	sessions := filepath.Join(root, "sessions")
	err := walk(sessions, func(path string) {
		base := filepath.Base(path)
		if strings.HasPrefix(base, "rollout-") && strings.HasSuffix(base, ".jsonl") {
			out = append(out, Ref{ID: strings.TrimSuffix(base, ".jsonl"), Path: path})
		}
	})
	return out, err
}

func (Reader) Parse(raw []byte) (model.Session, error) {
	s := model.Session{Status: "ok"}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var row map[string]any
		if err := json.Unmarshal(line, &row); err != nil {
			s.Status = "partial"
			continue
		}
		payload, _ := row["payload"].(map[string]any)
		switch row["type"] {
		case "session_meta":
			if payload == nil {
				continue
			}
			s.NativeID, _ = payload["session_id"].(string)
			s.Project, _ = payload["cwd"].(string)
			s.Version, _ = payload["cli_version"].(string)
			if s.Started == "" {
				s.Started, _ = payload["timestamp"].(string)
			}
		case "event_msg", "response_item":
			if payload == nil {
				continue
			}
			text := textOf(payload)
			role := "assistant"
			if t, _ := payload["type"].(string); strings.Contains(t, "user") {
				role = "user"
			}
			if r, _ := payload["role"].(string); r != "" {
				role = r
			}
			if text != "" {
				s.Messages = append(s.Messages, model.Message{Role: role, Parts: []model.Part{{Kind: "text", Text: text}}})
			}
		}
	}
	if s.NativeID == "" && len(bytes.TrimSpace(raw)) > 0 && s.Status == "ok" {
		s.Status = "failed"
	}
	return s, nil
}

func textOf(payload map[string]any) string {
	if m, _ := payload["message"].(string); m != "" {
		return m
	}
	item, _ := payload["item"].(map[string]any)
	if item == nil {
		return ""
	}
	switch c := item["content"].(type) {
	case string:
		return c
	case []any:
		var b strings.Builder
		for _, el := range c {
			m, _ := el.(map[string]any)
			if m == nil {
				continue
			}
			if text, _ := m["text"].(string); text != "" {
				b.WriteString(text)
			}
		}
		return b.String()
	default:
		return ""
	}
}

func walk(root string, fn func(string)) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		if entry.IsDir() {
			if err := walk(path, fn); err != nil {
				return err
			}
			continue
		}
		fn(path)
	}
	return nil
}
