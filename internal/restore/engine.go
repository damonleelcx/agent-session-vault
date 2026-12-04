package restore

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/damonleelcx/agent-session-vault/internal/model"
)

var ErrVersionGate = errors.New("version is not in the verified set")
var ErrSecret = errors.New("secret hit blocks restore")
var ErrBusy = errors.New("target process is running")
var ErrContinued = errors.New("target file changed after restore")

// Gate is the set of tool versions that passed a round trip.
// Production starts empty: an unknown version falls through to R3.
type Gate map[string]map[string]bool

func (g Gate) Supports(tool, version string) bool {
	if g == nil {
		return false
	}
	return g[tool][version]
}

type File struct {
	Rel  string
	Body []byte
}

type Plan struct {
	Tier  string
	Files []File
	Loss  []string
	Note  string
}

type Journal struct {
	ID      string
	Pending bool
	Backup  map[string]string // rel -> absolute backup path
	Created []string
	Written map[string]string // rel -> sha256 of the bytes we wrote
	Target  string
}

// Engine plans and applies restores under a target root.
type Engine struct {
	Gate    Gate
	Running func(tool string) (bool, error)
}

// GateRestore stops a write when secrets were found or the target process is running.
func GateRestore(secretHits int, running bool, detectErr error) error {
	if secretHits > 0 {
		return ErrSecret
	}
	if detectErr != nil || running {
		return ErrBusy
	}
	return nil
}

func (e Engine) Tier(tool, version string) string {
	if e.Gate.Supports(tool, version) {
		if tool == "claude-code" || tool == "codex" {
			return "R1"
		}
		return "R2"
	}
	return "R3"
}

func (e Engine) Apply(target string, plan Plan, journalPath string) error {
	if plan.Tier == "R3" {
		return writeFiles(target, plan.Files)
	}
	j := Journal{ID: filepath.Base(journalPath), Pending: true, Target: target, Backup: map[string]string{}, Written: map[string]string{}}
	for _, file := range plan.Files {
		sum := sha256.Sum256(file.Body)
		j.Written[file.Rel] = hex.EncodeToString(sum[:])
	}
	backupDir := journalPath + ".bak"
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return err
	}
	for _, file := range plan.Files {
		dst := filepath.Join(target, filepath.FromSlash(file.Rel))
		if _, err := os.Stat(dst); err == nil {
			b := filepath.Join(backupDir, filepath.Base(file.Rel))
			body, err := os.ReadFile(dst)
			if err != nil {
				return err
			}
			if err := os.WriteFile(b, body, 0o600); err != nil {
				return err
			}
			j.Backup[file.Rel] = b
		} else {
			j.Created = append(j.Created, file.Rel)
		}
	}
	if err := writeJournal(journalPath, j); err != nil {
		return err
	}
	if err := writeFiles(target, plan.Files); err != nil {
		_ = Undo(journalPath)
		return err
	}
	j.Pending = false
	return writeJournal(journalPath, j)
}

func writeFiles(target string, files []File) error {
	for _, file := range files {
		dst := filepath.Join(target, filepath.FromSlash(file.Rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(dst, file.Body, 0o600); err != nil {
			return err
		}
	}
	return nil
}

func writeJournal(path string, j Journal) error {
	raw, err := json.Marshal(j)
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

// Recover undoes journals that were still pending.
func Recover(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var j Journal
	if err := json.Unmarshal(raw, &j); err != nil {
		return err
	}
	if !j.Pending {
		return nil
	}
	return undoJournal(j)
}

// Undo restores backups when the current bytes still match what we wrote.
// If a created file changed, it is left in place and the error is returned.
func Undo(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var j Journal
	if err := json.Unmarshal(raw, &j); err != nil {
		return err
	}
	return undoJournal(j)
}

func undoJournal(j Journal) error {
	continued := false
	for _, rel := range j.Created {
		dst := filepath.Join(j.Target, filepath.FromSlash(rel))
		if want := j.Written[rel]; want != "" {
			got, err := HashFile(dst)
			if err == nil && got != want {
				continued = true
				continue
			}
		}
		_ = os.Remove(dst)
	}
	for rel, backup := range j.Backup {
		body, err := os.ReadFile(backup)
		if err != nil {
			return err
		}
		dst := filepath.Join(j.Target, filepath.FromSlash(rel))
		if err := os.WriteFile(dst, body, 0o600); err != nil {
			return err
		}
	}
	if continued {
		return ErrContinued
	}
	return nil
}

// HashFile is the byte check used before undo of an existing file.
func HashFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// Handoff is the R3 body: metadata, touched paths, commands, last messages.
// Thinking is omitted. There is no model summary.
func Handoff(s model.Session, n int) string {
	var b []byte
	b = append(b, "# handoff "+s.NativeID+"\n\nproject: "+s.Project+"\n\n## files\n"...)
	for _, m := range s.Messages {
		for _, p := range m.Parts {
			if p.Kind == "file_ref" && p.Text != "" {
				b = append(b, p.Text...)
				b = append(b, '\n')
			}
		}
	}
	b = append(b, "\n## commands\n"...)
	for _, m := range s.Messages {
		for _, p := range m.Parts {
			if p.Kind != "tool_call" && p.Kind != "tool_result" {
				continue
			}
			b = append(b, p.Tool...)
			b = append(b, ' ')
			b = append(b, p.Text...)
			if p.JSON != "" {
				b = append(b, " exit "...)
				b = append(b, p.JSON...)
			}
			b = append(b, '\n')
		}
	}
	b = append(b, "\n## turns\n"...)
	msgs := s.Messages
	if n > 0 && len(msgs) > n {
		msgs = msgs[len(msgs)-n:]
	}
	for _, m := range msgs {
		for _, p := range m.Parts {
			if p.Kind == "thinking" || p.Kind == "file_ref" {
				continue
			}
			b = append(b, m.Role...)
			b = append(b, ": "...)
			b = append(b, p.Text...)
			b = append(b, '\n')
		}
	}
	return string(b)
}

// TranslateR2 renders foreign tool calls as text and drops thinking.
func TranslateR2(s model.Session, sameTool bool) (model.Session, []string) {
	out := s
	out.Messages = nil
	var loss []string
	for _, m := range s.Messages {
		nm := model.Message{Role: m.Role}
		for _, p := range m.Parts {
			switch p.Kind {
			case "thinking":
				loss = append(loss, "thinking dropped")
			case "tool_call", "tool_result":
				if sameTool {
					nm.Parts = append(nm.Parts, p)
					continue
				}
				nm.Parts = append(nm.Parts, model.Part{Kind: "text", Text: "[tool " + p.Tool + "] " + p.Text})
				loss = append(loss, "tool rendered as text")
			default:
				nm.Parts = append(nm.Parts, p)
			}
		}
		out.Messages = append(out.Messages, nm)
	}
	return out, loss
}

// Note is the source line inserted at the start of a written session.
func Note(from, restoreID string) string {
	return "asv restore " + restoreID + " from " + from + " at " + time.Now().UTC().Format(time.RFC3339)
}
