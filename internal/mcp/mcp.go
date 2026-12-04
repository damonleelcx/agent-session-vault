package mcp

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/secret"
)

// Tool names the server exposes. All are read-only.
var Tools = []string{"search_sessions", "get_session", "get_handoff"}

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type Response struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Result  any    `json:"result,omitempty"`
	Error   any    `json:"error,omitempty"`
}

// Serve reads one JSON-RPC message per line and writes redacted results.
func Serve(r io.Reader, w io.Writer, search func(q string) string, get func(id string) string, handoff func(id string) string) error {
	sc := bufio.NewScanner(r)
	enc := json.NewEncoder(w)
	for sc.Scan() {
		var req Request
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			continue
		}
		var text string
		switch req.Method {
		case "search_sessions":
			text = search(arg(req.Params, "query"))
		case "get_session":
			text = get(arg(req.Params, "id"))
		case "get_handoff":
			text = handoff(arg(req.Params, "id"))
		default:
			_ = enc.Encode(Response{JSONRPC: "2.0", ID: req.ID, Error: "unknown method"})
			continue
		}
		text = secret.Redact(text)
		if len(text) > 2000 {
			text = text[:2000]
		}
		if err := enc.Encode(Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]string{"text": text}}); err != nil {
			return err
		}
	}
	return sc.Err()
}

func arg(raw json.RawMessage, key string) string {
	var m map[string]string
	_ = json.Unmarshal(raw, &m)
	return m[key]
}

func HasWriteTool(names []string) bool {
	for _, n := range names {
		if strings.Contains(n, "write") || strings.Contains(n, "restore") {
			return true
		}
	}
	return false
}
