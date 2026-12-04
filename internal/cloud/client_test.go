package cloud

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConnectorStaysOnDeclaredHost(t *testing.T) {
	var gotHost, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHost = r.Host
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	host := strings.TrimPrefix(srv.URL, "http://")
	keyPath := filepath.Join(t.TempDir(), "devin.key")
	if err := os.WriteFile(keyPath, []byte("devin-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	key, err := KeyFile(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := GetJSON(srv.Client(), "evil.example", host, key, "/v1/sessions"); err == nil {
		t.Fatal("other host was called")
	}
	body, err := GetJSON(srv.Client(), host, host, key, "/v1/sessions")
	if err != nil {
		t.Fatal(err)
	}
	if gotHost != host || gotAuth != "Bearer devin-key" || !strings.Contains(string(body), "ok") {
		t.Fatalf("host %s auth %s body %s", gotHost, gotAuth, body)
	}
	if DevinHost != "api.devin.ai" || OpenHandsHost != "app.all-hands.dev" {
		t.Fatal("allowlist changed")
	}
}

func TestReplitImport(t *testing.T) {
	s, err := ImportReplit([]byte("user: fix the test"))
	if err != nil || !strings.Contains(s.Messages[0].Parts[0].Text, "fix the test") {
		t.Fatal(err)
	}
}
