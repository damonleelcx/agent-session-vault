package restore

import (
	"bytes"
	"os"
	"path/filepath"
)

// Item is one session in a batch restore.
type Item struct {
	ID   string
	Plan Plan
}

// ItemResult is the per-session verification.
type ItemResult struct {
	ID     string
	OK     bool
	Detail string
}

// ApplyEach writes every item and checks the bytes before moving on.
// One failure does not stop the rest.
func (e Engine) ApplyEach(target, journalDir string, items []Item) []ItemResult {
	out := make([]ItemResult, 0, len(items))
	for _, item := range items {
		res := ItemResult{ID: item.ID}
		journal := filepath.Join(journalDir, "journal-"+item.ID+".json")
		if err := e.Apply(target, item.Plan, journal); err != nil {
			res.Detail = err.Error()
			out = append(out, res)
			continue
		}
		if err := Verify(target, item.Plan); err != nil {
			res.Detail = err.Error()
			out = append(out, res)
			continue
		}
		res.OK = true
		out = append(out, res)
	}
	return out
}

// Verify reads each planned file and compares it to the bytes we meant to write.
func Verify(target string, plan Plan) error {
	for _, file := range plan.Files {
		body, err := os.ReadFile(filepath.Join(target, filepath.FromSlash(file.Rel)))
		if err != nil {
			return err
		}
		if !bytes.Equal(body, file.Body) {
			return os.ErrInvalid
		}
	}
	return nil
}
