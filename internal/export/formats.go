package export

import (
	"encoding/json"
	"html"
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/model"
	"github.com/damonleelcx/agent-session-vault/internal/secret"
)

func Markdown(s model.Session) string {
	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(s.Title)
	b.WriteString("\n\n")
	for _, m := range s.Messages {
		for _, p := range m.Parts {
			b.WriteString("**")
			b.WriteString(m.Role)
			b.WriteString(":** ")
			b.WriteString(secret.Redact(p.Text))
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func HTML(s model.Session) string {
	var b strings.Builder
	b.WriteString("<article><h1>")
	b.WriteString(html.EscapeString(s.Title))
	b.WriteString("</h1>")
	for _, m := range s.Messages {
		for _, p := range m.Parts {
			b.WriteString("<p>")
			b.WriteString(html.EscapeString(secret.Redact(p.Text)))
			b.WriteString("</p>")
		}
	}
	b.WriteString("</article>")
	return b.String()
}

func JSON(s model.Session) []byte {
	out := s
	out.Messages = nil
	for _, m := range s.Messages {
		nm := m
		nm.Parts = nil
		for _, p := range m.Parts {
			p.Text = secret.Redact(p.Text)
			nm.Parts = append(nm.Parts, p)
		}
		out.Messages = append(out.Messages, nm)
	}
	raw, _ := json.Marshal(out)
	return raw
}

// Prepare optionally redacts blob bytes and rehashes them.
func Prepare(blobs map[string][]byte, redact bool) (map[string][]byte, []Blob) {
	out := map[string][]byte{}
	var list []Blob
	for _, body := range blobs {
		if redact {
			body = []byte(secret.Redact(string(body)))
		}
		sum := Hash(body)
		out[sum] = body
		list = append(list, Blob{Hash: sum, Size: len(body)})
	}
	return out, list
}
