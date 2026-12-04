package search

import (
	"database/sql"
	"strings"
	"time"

	"github.com/damonleelcx/agent-session-vault/internal/model"
	"github.com/damonleelcx/agent-session-vault/internal/vault"
)

type Hit struct {
	SessionID string
	NativeID  string
	Snippet   string
}

func Open(path string) (*sql.DB, error) { return vault.Open(path) }

func Insert(db *sql.DB, sourceID string, s model.Session) error {
	return Save(db, sourceID, "fixture", "root", "A", s, "")
}

// Save writes one parsed session and its searchable text.
func Save(db *sql.DB, sourceID, tool, root, tier string, s model.Session, blobHash string) error {
	return persist(db, sourceID, tool, root, tier, "local", "collected", s, blobHash)
}

// ImportSession stores a bundle session under its source machine.
// A second import of the same native id and machine is a no-op.
func ImportSession(db *sql.DB, machine, tool string, s model.Session) (bool, error) {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM session s JOIN source src ON src.id = s.source_id WHERE src.machine_id = ? AND s.native_id = ?`, machine, s.NativeID).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return false, nil
	}
	return true, persist(db, "import|"+machine+"|"+tool, tool, "import", "R3", machine, "imported", s, "")
}

func persist(db *sql.DB, sourceID, tool, root, tier, machine, origin string, s model.Session, blobHash string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	status := s.Status
	if status == "" {
		status = "ok"
	}
	if _, err := tx.Exec(`INSERT INTO source(id, tool, install_root, machine_id, reader, version_fingerprint, tier)
		VALUES(?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
		  tool=excluded.tool,
		  install_root=excluded.install_root,
		  version_fingerprint=excluded.version_fingerprint,
		  tier=excluded.tier`,
		sourceID, tool, root, machine, tool, s.Version, tier); err != nil {
		return err
	}
	sid := sourceID + ":" + s.NativeID
	if _, err := tx.Exec(`INSERT INTO session(id, source_id, native_id, project_path, title, parse_status, origin, model, started_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''))
		ON CONFLICT(source_id, native_id) DO UPDATE SET
		  title=CASE WHEN excluded.title != '' THEN excluded.title ELSE session.title END,
		  parse_status=excluded.parse_status,
		  project_path=excluded.project_path,
		  started_at=COALESCE(NULLIF(excluded.started_at, ''), session.started_at)`,
		sid, sourceID, s.NativeID, s.Project, s.Title, status, origin, s.Model, s.Started); err != nil {
		return err
	}
	rows, err := tx.Query(`SELECT p.text FROM part p JOIN message m ON m.id = p.message_id WHERE m.session_id = ?`, sid)
	if err != nil {
		return err
	}
	var old []string
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			_ = rows.Close()
			return err
		}
		old = append(old, text)
	}
	_ = rows.Close()
	for _, text := range old {
		if _, err := tx.Exec(`DELETE FROM fts_message WHERE text = ?`, text); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM part WHERE message_id IN (SELECT id FROM message WHERE session_id = ?)`, sid); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM message WHERE session_id = ?`, sid); err != nil {
		return err
	}
	seq := 0
	for _, msg := range s.Messages {
		role := msg.Role
		if role == "" {
			role = "assistant"
		}
		for _, part := range msg.Parts {
			if strings.TrimSpace(part.Text) == "" {
				continue
			}
			res, err := tx.Exec(`INSERT INTO message(session_id, seq, role) VALUES(?, ?, ?)`, sid, seq, role)
			if err != nil {
				return err
			}
			mid, err := res.LastInsertId()
			if err != nil {
				return err
			}
			kind := part.Kind
			if kind == "" {
				kind = "text"
			}
			if _, err := tx.Exec(`INSERT INTO part(message_id, kind, tool_name, text) VALUES(?, ?, ?, ?)`, mid, kind, part.Tool, part.Text); err != nil {
				return err
			}
			if _, err := tx.Exec(`INSERT INTO fts_message(text) VALUES(?)`, part.Text); err != nil {
				return err
			}
			seq++
		}
	}
	if blobHash != "" {
		if _, err := tx.Exec(`DELETE FROM raw_segment WHERE session_id = ?`, sid); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO raw_segment(session_id, blob_hash, kind, locator, captured_at)
			VALUES(?, ?, 'file', ?, datetime('now'))`, sid, blobHash, s.NativeID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Find returns native ids for sessions whose text matches.
func Find(db *sql.DB, q string) ([]Hit, error) {
	q = strings.ReplaceAll(q, `"`, ``)
	rows, err := db.Query(`
		SELECT s.native_id, substr(p.text, 1, 80)
		FROM fts_message
		JOIN part p ON p.text = fts_message.text
		JOIN message m ON m.id = p.message_id
		JOIN session s ON s.id = m.session_id
		WHERE fts_message MATCH ?
		LIMIT 20`, `"`+q+`"`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Hit
	seen := map[string]bool{}
	for rows.Next() {
		var hit Hit
		if err := rows.Scan(&hit.NativeID, &hit.Snippet); err != nil {
			return nil, err
		}
		if seen[hit.NativeID] {
			continue
		}
		seen[hit.NativeID] = true
		hit.SessionID = hit.NativeID
		out = append(out, hit)
	}
	return out, rows.Err()
}

func Query(db *sql.DB, q string) ([]Hit, error) {
	q = strings.ReplaceAll(q, `"`, ``)
	rows, err := db.Query(`SELECT rowid, text FROM fts_message WHERE fts_message MATCH ? LIMIT 20`, `"`+q+`"`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Hit
	for rows.Next() {
		var id int64
		var text string
		if err := rows.Scan(&id, &text); err != nil {
			return nil, err
		}
		snip := text
		if len(snip) > 80 {
			snip = snip[:80]
		}
		out = append(out, Hit{SessionID: itoa(id), Snippet: snip})
	}
	return out, rows.Err()
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// SeedMany inserts n short rows and returns how long the following query took.
func SeedMany(db *sql.DB, n int) (time.Duration, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	stmt, err := tx.Prepare(`INSERT INTO fts_message(text) VALUES(?)`)
	if err != nil {
		return 0, err
	}
	for i := 0; i < n; i++ {
		if _, err := stmt.Exec("row about 中文说明 and build " + itoa(int64(i))); err != nil {
			_ = stmt.Close()
			return 0, err
		}
	}
	_ = stmt.Close()
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	start := time.Now()
	hits, err := Query(db, "中文说明")
	if err != nil {
		return 0, err
	}
	if len(hits) == 0 {
		return 0, sql.ErrNoRows
	}
	return time.Since(start), nil
}
