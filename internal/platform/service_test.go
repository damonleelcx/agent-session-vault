package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNotifyFailureIsLogged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alert.log")
	err := Notify("asv", "scan", path, func(string, string) error { return errors.New("no toast") })
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(body), "no toast") {
		t.Fatalf("%v %s", err, body)
	}
}

func TestAssumeRunningOnDetectError(t *testing.T) {
	if !AssumeRunning(false, errors.New("tasklist failed")) {
		t.Fatal("failure was treated as stopped")
	}
	if AssumeRunning(false, nil) {
		t.Fatal("stopped process looked running")
	}
}

func TestSecretFileFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(path, []byte("secret-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSecret("devin", path, func(string) (string, error) { return "", errors.New("no keychain") })
	if err != nil || got != "secret-key" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestOpenURLLoopbackOnly(t *testing.T) {
	if err := OpenURL("https://example.com", func(string) error { return nil }); err == nil {
		t.Fatal("opened a public url")
	}
	called := false
	if err := OpenURL("http://127.0.0.1:18765/", func(string) error { called = true; return nil }); err != nil || !called {
		t.Fatal(err)
	}
}

func TestPathFoldAndLongPrefix(t *testing.T) {
	if !MatchPath("windows", `D:\Repos`, `d:\repos`) {
		t.Fatal("windows case")
	}
	if MatchPath("linux", "/Repos", "/repos") {
		t.Fatal("linux case folded")
	}
	if !MatchPath("linux", "cafe\u0301", "café") {
		t.Fatal("nfc")
	}
	long := strings.Repeat("a", 240)
	if !strings.HasPrefix(LongPath(long), `\\?\`) {
		t.Fatal(LongPath(long))
	}
	paths := DedupeEval([]string{"link", "real"}, func(p string) (string, error) {
		return "same", nil
	})
	if len(paths) != 1 || paths[0] != "link" {
		t.Fatalf("%v", paths)
	}
}
