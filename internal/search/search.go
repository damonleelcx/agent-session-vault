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
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`INSERT INTO source(id, tool, install_root, machine_id, reader, tier)
		VALUES(?, 'fixture', 'root', 'm', 'test', 'A')
		ON CONFLICT(id) DO NOTHING`, sourceID); err != nil {
		return err
	}
	sid := sourceID + ":" + s.NativeID
	if _, err := tx.Exec(`INSERT INTO session(id, source_id, native_id, project_path, title, parse_status, origin)
		VALUES(?, ?, ?, ?, ?, 'ok', 'collected')
		ON CONFLICT(source_id, native_id) DO UPDATE SET title=excluded.title`,
		sid, sourceID, s.NativeID, s.Project, s.Title); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM message WHERE session_id=?`, sid); err != nil {
		return err
	}
	text := s.Text()
	if _, err := tx.Exec(`INSERT INTO message(session_id, seq, role) VALUES(?, 0, 'user')`, sid); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO fts_message(text) VALUES(?)`, text); err != nil {
		return err
	}
	return tx.Commit()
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
