package cloud

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/model"
)

const (
	DevinHost     = "api.devin.ai"
	OpenHandsHost = "app.all-hands.dev"
)

// KeyFile reads a connector key. The key is not logged by this function.
func KeyFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

// GetJSON calls one allowlisted host. Any other host is refused before the request.
func GetJSON(client *http.Client, host, allowed, key, path string) ([]byte, error) {
	if host != allowed {
		return nil, fmt.Errorf("host %s is not allowed", host)
	}
	if client == nil {
		client = http.DefaultClient
	}
	scheme := "https"
	if strings.Contains(host, ":") {
		scheme = "http"
	}
	req, err := http.NewRequest(http.MethodGet, scheme+"://"+host+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	return body, nil
}

// ImportReplit reads a hand-exported prompt file.
func ImportReplit(raw []byte) (model.Session, error) {
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return model.Session{}, fmt.Errorf("empty replit export")
	}
	return model.Session{
		NativeID: "replit-import",
		Title:    "replit export",
		Messages: []model.Message{{Role: "user", Parts: []model.Part{{Kind: "text", Text: text}}}},
	}, nil
}
