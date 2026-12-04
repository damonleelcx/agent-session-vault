package claude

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

func (Reader) Tool() string { return "claude-code" }

type Ref struct {
	ID   string
	Path string
}

func (Reader) List(root string) ([]Ref, error) {
	projects := filepath.Join(root, "projects")
	dirs, err := os.ReadDir(projects)
	if err != nil {
		return nil, err
	}
	var out []Ref
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		files, err := os.ReadDir(filepath.Join(projects, dir.Name()))
		if err != nil {
			continue
		}
		for _, file := range files {
			base := file.Name()
			if file.IsDir() || !strings.HasSuffix(base, ".jsonl") || base == "history.jsonl" {
				continue
			}
			out = append(out, Ref{ID: strings.TrimSuffix(base, ".jsonl"), Path: filepath.Join(projects, dir.Name(), base)})
		}
	}
	return out, nil
}

func (Reader) Parse(raw []byte) (model.Session, error) {
	s := model.Session{Status: "ok"}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	var failed bool
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var row map[string]any
		if err := json.Unmarshal(line, &row); err != nil {
			failed = true
			continue
		}
		if s.NativeID == "" {
			s.NativeID, _ = row["sessionId"].(string)
		}
		if v, _ := row["version"].(string); v != "" && s.Version == "" {
			s.Version = v
		}
		if cwd, _ := row["cwd"].(string); cwd != "" && s.Project == "" {
			s.Project = cwd
		}
		if ts, _ := row["timestamp"].(string); ts != "" && (s.Started == "" || ts > s.Started) {
			s.Started = ts
		}
		switch row["type"] {
		case "custom-title", "summary":
			if title, _ := row["title"].(string); title != "" {
				s.Title = title
			}
			if sum, _ := row["summary"].(string); sum != "" && s.Title == "" {
				s.Title = sum
			}
		case "user", "message", "assistant", "system":
			msg := messageFrom(row)
			if len(msg.Parts) > 0 {
				s.Messages = append(s.Messages, msg)
			}
		}
		if side, _ := row["isSidechain"].(bool); side && !strings.Contains(s.Title, "sidechain") {
			if s.Title == "" {
				s.Title = "sidechain"
			}
		}
	}
	if failed {
		s.Status = "partial"
	}
	if s.Status == "ok" && len(s.Messages) == 0 && len(bytes.TrimSpace(raw)) > 0 {
		s.Status = "failed"
	}
	return s, nil
}

func messageFrom(row map[string]any) model.Message {
	role := "assistant"
	if row["type"] == "user" {
		role = "user"
	}
	if row["type"] == "system" {
		role = "system"
	}
	msg, _ := row["message"].(map[string]any)
	if msg == nil {
		return model.Message{}
	}
	if r, _ := msg["role"].(string); r != "" {
		role = r
	}
	var parts []model.Part
	switch content := msg["content"].(type) {
	case string:
		parts = append(parts, model.Part{Kind: "text", Text: content})
	case []any:
		for _, item := range content {
			m, _ := item.(map[string]any)
			if m == nil {
				continue
			}
			kind, _ := m["type"].(string)
			switch kind {
			case "text":
				text, _ := m["text"].(string)
				parts = append(parts, model.Part{Kind: "text", Text: text})
			case "thinking":
				text, _ := m["thinking"].(string)
				parts = append(parts, model.Part{Kind: "thinking", Text: text})
			case "tool_use":
				name, _ := m["name"].(string)
				raw, _ := json.Marshal(m["input"])
				parts = append(parts, model.Part{Kind: "tool_call", Tool: name, JSON: string(raw), Text: name})
			case "tool_result":
				text, _ := m["content"].(string)
				parts = append(parts, model.Part{Kind: "tool_result", Text: text})
			default:
				text, _ := m["text"].(string)
				if text != "" {
					parts = append(parts, model.Part{Kind: "text", Text: text})
				}
			}
		}
	}
	return model.Message{Role: role, Parts: parts}
}
