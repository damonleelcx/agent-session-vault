package main

import (
	"bufio"
	"database/sql"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestBinaryFlow(t *testing.T) {
	exe := buildASV(t)
	root := t.TempDir()
	userHome := filepath.Join(root, "home")
	archive := filepath.Join(root, "archive")
	sessionDir := filepath.Join(userHome, ".claude", "projects", "D--work-repo")
	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	body := "{\"type\":\"user\",\"sessionId\":\"session-1\",\"version\":\"2.1.330\",\"cwd\":\"D:\\\\work\\\\repo\",\"isSidechain\":false,\"message\":{\"role\":\"user\",\"content\":[{\"type\":\"text\",\"text\":\"请用中文说明这段\"}]}}\n"
	if err := os.WriteFile(filepath.Join(sessionDir, "session-1.jsonl"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	const marker = "ASV-DENY-MARKER-7f3a"
	if err := os.WriteFile(filepath.Join(userHome, ".claude", "auth.json"), []byte(marker), 0o600); err != nil {
		t.Fatal(err)
	}
	appData := filepath.Join(root, "appdata")
	cursorDB := filepath.Join(appData, "Cursor", "User", "globalStorage", "state.vscdb")
	if err := os.MkdirAll(filepath.Dir(cursorDB), 0o700); err != nil {
		t.Fatal(err)
	}
	cdb, err := sql.Open("sqlite", cursorDB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cdb.Exec(`CREATE TABLE cursorDiskKV (key TEXT, value BLOB);
		INSERT INTO cursorDiskKV(key, value) VALUES ('composerData:cursor-1', '{"composerId":"cursor-1","text":"光标会话中文说明","name":"c"}');
		INSERT INTO cursorDiskKV(key, value) VALUES ('secret://token', 'MUST_NOT_READ');`); err != nil {
		t.Fatal(err)
	}
	if err := cdb.Close(); err != nil {
		t.Fatal(err)
	}

	env := cleanEnv(userHome, archive)
	env = append(env, "APPDATA="+appData)
	mustRun(t, exe, env, "init")
	scanOut := mustRun(t, exe, env, "scan")
	if !strings.Contains(scanOut, "GREEN") || !strings.Contains(scanOut, "sessions 2") || strings.Contains(scanOut, "MUST_NOT_READ") {
		t.Fatalf("scan\n%s", scanOut)
	}
	doc := mustRun(t, exe, env, "doctor")
	if !strings.Contains(doc, "claude-code") || strings.Contains(doc, "没有来源") {
		t.Fatalf("doctor\n%s", doc)
	}
	found := mustRun(t, exe, env, "search", "中文说明")
	if !strings.Contains(found, "session-1") {
		t.Fatalf("search\n%s", found)
	}
	shown := mustRun(t, exe, env, "show", "session-1")
	if !strings.Contains(shown, "中文说明") {
		t.Fatalf("show\n%s", shown)
	}
	raw := mustRun(t, exe, env, "show", "session-1", "--raw")
	if !strings.Contains(raw, "session-1") || strings.Contains(raw, marker) {
		t.Fatalf("raw leaked or lost id\n%s", raw)
	}

	handoffDir := filepath.Join(root, "handoff")
	dry := mustRun(t, exe, env, "restore", "session-1", "--to", handoffDir)
	if !strings.Contains(dry, "dry-run") || !strings.Contains(dry, "tier R3") {
		t.Fatalf("dry-run\n%s", dry)
	}
	if _, err := os.Stat(filepath.Join(handoffDir, "handoff-session-1.md")); !os.IsNotExist(err) {
		t.Fatal("dry-run wrote a file")
	}
	mustRun(t, exe, env, "restore", "session-1", "--to", handoffDir, "--apply")
	handoff, err := os.ReadFile(filepath.Join(handoffDir, "handoff-session-1.md"))
	if err != nil || !strings.Contains(string(handoff), "中文说明") {
		t.Fatalf("handoff %v %q", err, handoff)
	}

	forced := filepath.Join(root, "forced")
	mustRun(t, exe, env, "restore", "session-1", "--to", forced, "--apply", "--force")
	matches, err := filepath.Glob(filepath.Join(forced, "projects", "*", "asv-session-1.jsonl"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("native restore %v %v", err, matches)
	}
	native, err := os.ReadFile(matches[0])
	if err != nil || !strings.Contains(string(native), "asv-session-1") || !strings.Contains(string(native), "中文说明") {
		t.Fatalf("native file %v %q", err, native)
	}

	if err := filepath.WalkDir(archive, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(b), marker) {
			t.Fatalf("credential marker stored in %s", path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	ui := exec.Command(exe, "ui", "--addr", "127.0.0.1:0")
	ui.Env = env
	pipe, err := ui.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	ui.Stderr = os.Stderr
	if err := ui.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = ui.Process.Kill()
		_, _ = ui.Process.Wait()
	})
	line, err := bufio.NewReader(pipe).ReadString('\n')
	if err != nil && err != io.EOF {
		t.Fatal(err)
	}
	line = strings.TrimSpace(line)
	if !strings.Contains(line, "token=") {
		t.Fatalf("ui url %q", line)
	}
	deadline := time.Now().Add(5 * time.Second)
	var page *http.Response
	for {
		page, err = http.Get(line)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	defer page.Body.Close()
	pageBody, _ := io.ReadAll(page.Body)
	if page.StatusCode != 200 || !strings.Contains(string(pageBody), "Sessions") {
		t.Fatalf("ui page %d %s", page.StatusCode, pageBody)
	}
	api := strings.Replace(line, "/?", "/api/sessions?", 1)
	res, err := http.Get(api)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	apiBody, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(apiBody), "session-1") || !strings.Contains(string(apiBody), "cursor-1") || strings.Contains(string(apiBody), "MUST_NOT_READ") {
		t.Fatalf("api %s", apiBody)
	}
	req, _ := http.NewRequest(http.MethodGet, line, nil)
	req.Host = "evil.example"
	bad, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer bad.Body.Close()
	if bad.StatusCode != http.StatusForbidden {
		t.Fatalf("evil host %d", bad.StatusCode)
	}
}

func buildASV(t *testing.T) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "asv")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", exe, ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return exe
}

func cleanEnv(userHome, archive string) []string {
	var env []string
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "HOME=") || strings.HasPrefix(e, "USERPROFILE=") || strings.HasPrefix(e, "ASV_HOME=") || strings.HasPrefix(e, "APPDATA=") || strings.HasPrefix(e, "CLAUDE_CONFIG_DIR=") || strings.HasPrefix(e, "CODEX_HOME=") {
			continue
		}
		env = append(env, e)
	}
	return append(env, "HOME="+userHome, "USERPROFILE="+userHome, "ASV_HOME="+archive)
}

func mustRun(t *testing.T, exe string, env []string, args ...string) string {
	t.Helper()
	cmd := exec.Command(exe, args...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}
