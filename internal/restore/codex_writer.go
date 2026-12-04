package restore

import (
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/model"
)

// CodexFile writes a new rollout JSONL under sessions/YYYY/MM/DD.
func CodexFile(s model.Session, day, newID, cwd, note string) File {
	rel := "sessions/" + day + "/rollout-" + day + "T00-00-00-" + newID + ".jsonl"
	var b strings.Builder
	b.WriteString(`{"type":"session_meta","payload":{"session_id":"` + newID + `","cwd":"` + escape(cwd) + `","cli_version":"` + s.Version + `","note":"` + escape(note) + `"}}`)
	b.WriteByte('\n')
	for _, m := range s.Messages {
		text := ""
		for _, p := range m.Parts {
			if p.Kind == "thinking" {
				continue
			}
			text += p.Text
		}
		b.WriteString(`{"type":"response_item","payload":{"role":"` + m.Role + `","message":"` + escape(text) + `"}}`)
		b.WriteByte('\n')
	}
	return File{Rel: rel, Body: []byte(b.String())}
}
