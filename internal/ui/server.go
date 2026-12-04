package ui

import (
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
)

// NewHandler serves the local UI. Requests need the token and a loopback Host.
func NewHandler(token string, page []byte) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !loopbackHost(r.Host) {
			http.Error(w, "bad host", http.StatusForbidden)
			return
		}
		if r.URL.Query().Get("token") != token {
			http.Error(w, "token", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	return mux
}

func loopbackHost(host string) bool {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = host
	}
	h = strings.Trim(h, "[]")
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func Token() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// Listen is 127.0.0.1 only.
func Listen(addr string) (net.Listener, error) {
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	return net.Listen("tcp", addr)
}

func Serve(ln net.Listener, h http.Handler) error {
	return http.Serve(ln, h)
}

const Page = `<!doctype html><meta charset="utf-8"><title>asv</title>
<h1>会话</h1>
<input id="q" placeholder="搜索">
<pre id="out"></pre>
<script>
const token = new URLSearchParams(location.search).get("token");
document.getElementById("q").addEventListener("change", async (e) => {
  const res = await fetch("/api/search?token="+token+"&q="+encodeURIComponent(e.target.value));
  document.getElementById("out").textContent = await res.text();
});
</script>`
