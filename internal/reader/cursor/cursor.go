package cursor

import (
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/deny"
	"github.com/damonleelcx/agent-session-vault/internal/model"
	_ "modernc.org/sqlite"
)

type Reader struct{}

func (Reader) Tool() string { return "cursor" }

type Ref struct {
	ID    string
	Value string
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
		ComposerID string `json:"composerId"`
		Text       string `json:"text"`
		Name       string `json:"name"`
	}
	s := model.Session{Status: "ok"}
	if err := json.Unmarshal(raw, &body); err != nil {
		s.Status = "failed"
		s.Messages = []model.Message{{Role: "assistant", Parts: []model.Part{{Kind: "text", Text: string(raw)}}}}
		return s, nil
	}
	s.NativeID = body.ComposerID
	s.Title = body.Name
	if body.Text != "" {
		s.Messages = []model.Message{{Role: "assistant", Parts: []model.Part{{Kind: "text", Text: body.Text}}}}
	}
	return s, nil
}
