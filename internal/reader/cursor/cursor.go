package cursor

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/damonleelcx/agent-session-vault/internal/deny"
	"github.com/damonleelcx/agent-session-vault/internal/model"
	_ "modernc.org/sqlite"
)

type Reader struct{}

func (Reader) Tool() string { return "cursor" }

type Ref struct {
	ID      string
	Value   string
	Bubbles [][]byte
}

// List reads a snapshot database, never the live source file.
// secret:// keys are skipped. agentKv is not a session.
func (Reader) List(snapshotPath string) ([]Ref, error) {
	db, err := sql.Open("sqlite", snapshotPath+"?mode=ro&_pragma=query_only(1)")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	seen := map[string]Ref{}
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name='cursorDiskKV'`)
	if err != nil {
		return nil, err
	}
	hasKV := rows.Next()
	_ = rows.Close()
	if hasKV {
		krows, err := db.Query(`SELECT key, value FROM cursorDiskKV WHERE key LIKE 'composerData:%'`)
		if err != nil {
			return nil, err
		}
		for krows.Next() {
			var key string
			var val []byte
			if err := krows.Scan(&key, &val); err != nil {
				_ = krows.Close()
				return nil, err
			}
			if rule, blocked := deny.KeyBlocked(key); blocked {
				_ = rule
				continue
			}
			id := strings.TrimPrefix(key, "composerData:")
			seen[id] = Ref{ID: id, Value: string(val)}
		}
		_ = krows.Close()
		brows, err := db.Query(`SELECT key, value FROM cursorDiskKV WHERE key LIKE 'bubbleId:%'`)
		if err != nil {
			return nil, err
		}
		for brows.Next() {
			var key string
			var val []byte
			if err := brows.Scan(&key, &val); err != nil {
				_ = brows.Close()
				return nil, err
			}
			rest := strings.TrimPrefix(key, "bubbleId:")
			comp, _, ok := strings.Cut(rest, ":")
			ref, known := seen[comp]
			if !ok || !known {
				continue
			}
			buf := make([]byte, len(val))
			copy(buf, val)
			ref.Bubbles = append(ref.Bubbles, buf)
			seen[comp] = ref
		}
		_ = brows.Close()
	}
	hrows, err := db.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name='composerHeaders'`)
	if err != nil {
		return nil, err
	}
	if hrows.Next() {
		_ = hrows.Close()
		crows, err := db.Query(`SELECT composerId, IFNULL(value,'') FROM composerHeaders`)
		if err != nil {
			return nil, err
		}
		for crows.Next() {
			var id, val string
			if err := crows.Scan(&id, &val); err != nil {
				_ = crows.Close()
				return nil, err
			}
			if _, ok := seen[id]; !ok {
				seen[id] = Ref{ID: id, Value: val}
			}
		}
		_ = crows.Close()
	} else {
		_ = hrows.Close()
	}
	out := make([]Ref, 0, len(seen))
	for _, ref := range seen {
		out = append(out, ref)
	}
	return out, nil
}

func (Reader) Parse(raw []byte) (model.Session, error) {
	var body struct {
		ComposerID  string `json:"composerId"`
		Text        string `json:"text"`
		Name        string `json:"name"`
		CreatedAt   int64  `json:"createdAt"`
		LastUpdated int64  `json:"lastUpdatedAt"`
	}
	s := model.Session{Status: "ok"}
	if err := json.Unmarshal(raw, &body); err != nil {
		s.Status = "failed"
		s.Messages = []model.Message{{Role: "assistant", Parts: []model.Part{{Kind: "text", Text: string(raw)}}}}
		return s, nil
	}
	s.NativeID = body.ComposerID
	s.Title = body.Name
	when := body.LastUpdated
	if when == 0 {
		when = body.CreatedAt
	}
	if when > 0 && when < 10_000_000_000 {
		when *= 1000
	}
	if when > 0 {
		s.Started = time.UnixMilli(when).UTC().Format(time.RFC3339)
	}
	if body.Text != "" {
		s.Messages = []model.Message{{Role: "assistant", Parts: []model.Part{{Kind: "text", Text: body.Text}}}}
	}
	return s, nil
}

// Assemble builds a session from a composer row plus its bubbleId rows.
func Assemble(composer []byte, bubbles [][]byte) (model.Session, error) {
	s, err := Reader{}.Parse(composer)
	if len(bubbles) == 0 {
		return s, err
	}
	type bubble struct {
		Type      int             `json:"type"`
		Text      string          `json:"text"`
		Thinking  json.RawMessage `json:"thinking"`
		CreatedAt json.RawMessage `json:"createdAt"`
		Tool      struct {
			Name   string `json:"name"`
			Result string `json:"result"`
		} `json:"toolFormerData"`
	}
	type ordered struct {
		at  string
		msg model.Message
	}
	var items []ordered
	for _, raw := range bubbles {
		var b bubble
		if json.Unmarshal(raw, &b) != nil {
			continue
		}
		role := "assistant"
		if b.Type == 1 {
			role = "user"
		}
		var parts []model.Part
		if strings.TrimSpace(b.Text) != "" {
			parts = append(parts, model.Part{Kind: "text", Text: b.Text})
		}
		if think := thinkingText(b.Thinking); think != "" && strings.TrimSpace(b.Text) == "" {
			parts = append(parts, model.Part{Kind: "thinking", Text: think})
		}
		if b.Tool.Name != "" {
			result := b.Tool.Result
			if len([]rune(result)) > 2000 {
				result = string([]rune(result)[:2000])
			}
			parts = append(parts, model.Part{Kind: "tool_call", Tool: b.Tool.Name, Text: b.Tool.Name + "\n" + result})
		}
		if len(parts) == 0 {
			continue
		}
		items = append(items, ordered{at: bubbleStamp(b.CreatedAt), msg: model.Message{Role: role, Parts: parts}})
	}
	for i := 1; i < len(items); i++ {
		j := i
		for j > 0 && items[j].at < items[j-1].at {
			items[j], items[j-1] = items[j-1], items[j]
			j--
		}
	}
	s.Messages = nil
	for _, item := range items {
		s.Messages = append(s.Messages, item.msg)
	}
	return s, err
}

func thinkingText(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var obj map[string]any
	if json.Unmarshal(raw, &obj) == nil {
		if text, _ := obj["text"].(string); text != "" {
			return text
		}
	}
	return ""
}

func bubbleStamp(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var n float64
	if json.Unmarshal(raw, &n) == nil && n > 0 {
		if n < 10_000_000_000 {
			n *= 1000
		}
		return time.UnixMilli(int64(n)).UTC().Format(time.RFC3339Nano)
	}
	return ""
}
