package export

import (
	"strings"
	"testing"

	"github.com/damonleelcx/agent-session-vault/internal/model"
	"github.com/damonleelcx/agent-session-vault/internal/secret"
)

func TestFormatsRedactAndEscape(t *testing.T) {
	s := model.Session{
		Title:    `<script>`,
		Messages: []model.Message{{Role: "user", Parts: []model.Part{{Text: "key AKIAIOSFODNN7EXAMPLE"}}}},
	}
	if strings.Contains(Markdown(s), "AKIA") || strings.Contains(HTML(s), "<script>") || strings.Contains(string(JSON(s)), "AKIA") {
		t.Fatal("secret or markup leaked")
	}
	if !strings.Contains(HTML(s), "&lt;script&gt;") {
		t.Fatal(HTML(s))
	}
}

func TestPrepareRedactsBeforeHash(t *testing.T) {
	raw := []byte("token AKIAIOSFODNN7EXAMPLE end")
	blobs, list := Prepare(map[string][]byte{"old": raw}, true)
	if len(list) != 1 {
		t.Fatal(len(list))
	}
	body := blobs[list[0].Hash]
	if strings.Contains(string(body), "AKIA") || secret.Redact(string(raw)) != string(body) {
		t.Fatalf("%s", body)
	}
	if _, _, err := RoundTrip(Manifest{Version: "1", Machine: "m", Blobs: list}, blobs); err != nil {
		t.Fatal(err)
	}
}

func TestExportRescanBlocks(t *testing.T) {
	if err := GateExport("AKIAIOSFODNN7EXAMPLE", []byte("k")); err == nil {
		t.Fatal("secret exported")
	}
	if err := GateExport("plain text here", []byte("k")); err != nil {
		t.Fatal(err)
	}
}
