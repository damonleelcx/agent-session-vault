package platform

import (
	"fmt"
	"net/url"
	"os"
	"runtime"
	"strings"
)

// OS is the only place business code should learn the operating system.
func OS() string { return runtime.GOOS }

// Notify delivers a message. A notifier error is appended to logPath.
func Notify(title, body, logPath string, notify func(title, body string) error) error {
	if notify == nil {
		notify = osNotify
	}
	if err := notify(title, body); err != nil {
		f, openErr := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if openErr != nil {
			return openErr
		}
		defer f.Close()
		_, writeErr := fmt.Fprintf(f, "%s %s notify failed: %s\n", title, body, err.Error())
		return writeErr
	}
	return nil
}

// AssumeRunning treats a detection failure as running.
func AssumeRunning(running bool, err error) bool {
	if err != nil {
		return true
	}
	return running
}

// LoadSecret uses the OS lookup and falls back to the key file.
func LoadSecret(name, path string, lookup func(name string) (string, error)) (string, error) {
	if lookup != nil {
		if v, err := lookup(name); err == nil && v != "" {
			return v, nil
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

// OpenURL refuses anything that is not loopback, then calls open.
func OpenURL(raw string, open func(string) error) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	host := u.Hostname()
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return fmt.Errorf("refuse non-loopback url")
	}
	if open == nil {
		return nil
	}
	return open(raw)
}

// MatchPath folds case on Windows and Darwin and composes a few NFC pairs.
func MatchPath(goos, a, b string) bool {
	if goos == "windows" || goos == "darwin" {
		a = strings.ToLower(a)
		b = strings.ToLower(b)
	}
	return compose(a) == compose(b)
}

func compose(s string) string {
	s = strings.ReplaceAll(s, "e\u0301", "é")
	s = strings.ReplaceAll(s, "E\u0301", "É")
	return s
}

// LongPath adds the Windows extended prefix once a path is long enough.
func LongPath(path string) string {
	if strings.HasPrefix(path, `\\?\`) {
		return path
	}
	if len(path) >= 240 {
		return `\\?\` + path
	}
	return path
}

// DedupeEval keeps the first path for each evaluated identity.
func DedupeEval(paths []string, eval func(string) (string, error)) []string {
	seen := map[string]bool{}
	var out []string
	for _, path := range paths {
		key := path
		if eval != nil {
			if id, err := eval(path); err == nil && id != "" {
				key = id
			}
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, path)
	}
	return out
}
