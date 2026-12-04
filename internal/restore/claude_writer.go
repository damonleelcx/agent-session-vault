package restore

import (
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/encode"
	"github.com/damonleelcx/agent-session-vault/internal/model"
)

// ClaudeFile builds one new JSONL session. It rewrites sessionId and cwd.
// Message text is not rewritten.
func ClaudeFile(s model.Session, targetCwd, newID, note string) File {
	rel := "projects/" + encode.ClaudeProjectDir(targetCwd) + "/" + newID + ".jsonl"
	var b strings.Builder
	b.WriteString(`{"type":"system","sessionId":"` + newID + `","message":{"role":"system","content":[{"type":"text","text":"` + escape(note) + `"}]}}`)
	b.WriteByte('\n')
	for _, m := range s.Messages {
		text := ""
		for _, p := range m.Parts {
			if p.Kind == "thinking" {
				continue
			}
			text += p.Text
		}
		b.WriteString(`{"type":"message","sessionId":"` + newID + `","cwd":"` + escape(targetCwd) + `","message":{"role":"` + m.Role + `","content":[{"type":"text","text":"` + escape(text) + `"}]}}`)
		b.WriteByte('\n')
	}
	return File{Rel: rel, Body: []byte(b.String())}
}

func escape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}
