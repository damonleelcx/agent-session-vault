package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTokenAndHost(t *testing.T) {
	h := NewHandler("secret-token", []byte(Page))
	req := httptest.NewRequest(http.MethodGet, "/?token=secret-token", nil)
	req.Host = "evil.example"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("host %d", rec.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "127.0.0.1:1"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("token %d", rec.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/?token=secret-token", nil)
	req.Host = "127.0.0.1:9"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Sessions") || !strings.Contains(rec.Body.String(), "Preview restore") {
		t.Fatalf("ok %d %s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/restore?token=secret-token&id=s1", nil)
	req.Host = "127.0.0.1:9"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"dry_run":true`) {
		t.Fatalf("restore %d %s", rec.Code, rec.Body.String())
	}
	ln, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if !strings.HasPrefix(ln.Addr().String(), "127.0.0.1:") {
		t.Fatalf("addr %s", ln.Addr())
	}
}
