package cli

import (
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/damonleelcx/agent-session-vault/internal/blob"
	"github.com/damonleelcx/agent-session-vault/internal/deny"
	"github.com/damonleelcx/agent-session-vault/internal/discover"
	"github.com/damonleelcx/agent-session-vault/internal/doctor"
	"github.com/damonleelcx/agent-session-vault/internal/home"
	"github.com/damonleelcx/agent-session-vault/internal/ingest"
	"github.com/damonleelcx/agent-session-vault/internal/mcp"
	"github.com/damonleelcx/agent-session-vault/internal/model"
	"github.com/damonleelcx/agent-session-vault/internal/platform"
	"github.com/damonleelcx/agent-session-vault/internal/reader/claude"
	"github.com/damonleelcx/agent-session-vault/internal/reader/codex"
	"github.com/damonleelcx/agent-session-vault/internal/reader/cursor"
	"github.com/damonleelcx/agent-session-vault/internal/reconcile"
	"github.com/damonleelcx/agent-session-vault/internal/restore"
	"github.com/damonleelcx/agent-session-vault/internal/search"
	"github.com/damonleelcx/agent-session-vault/internal/secret"
	"github.com/damonleelcx/agent-session-vault/internal/ui"
)

// Run is the asv command line. args does not include the program name.
func Run(args []string, getenv func(string) string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprintf(stderr, "usage: asv init|scan|doctor|search|show|restore|export|import|ui|mcp|schedule|--version\n")
		return errUsage{}
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Fprintln(stdout, versionText())
		return nil
	case "--help", "-h", "help":
		fmt.Fprintf(stderr, "usage: asv init|scan|doctor|search|show|restore|export|import|ui|mcp|schedule|--version\n")
		return nil
	case "init":
		return cmdInit(getenv, args[1:], stdout)
	case "scan":
		return cmdScan(getenv, stdout, stderr)
	case "doctor":
		return cmdDoctor(getenv, stdout)
	case "search":
		if len(args) < 2 {
			return fmt.Errorf("usage: asv search <query>")
		}
		return cmdSearch(getenv, strings.Join(args[1:], " "), stdout)
	case "show":
		if len(args) < 2 {
			return fmt.Errorf("usage: asv show <id> [--raw]")
		}
		return cmdShow(getenv, args[1], has(args, "--raw"), stdout)
	case "restore":
		return cmdRestore(getenv, args[1:], stdout)
	case "export":
		return cmdExport(getenv, args[1:], stdout)
	case "import":
		return cmdImport(getenv, args[1:], stdout)
	case "ui":
		return cmdUI(getenv, flag(args, "--addr"), stdout)
	case "mcp":
		if len(args) > 1 && args[1] == "install" {
			return cmdMCPInstall(args[2:], stdout)
		}
		return cmdMCP(getenv, os.Stdin, stdout)
	case "schedule":
		return cmdSchedule(args[1:], stdout)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		return errUsage{}
	}
}

type errUsage struct{}

func (errUsage) Error() string { return "usage" }

var version = "dev"

func versionText() string { return version }

func layoutOf(getenv func(string) string) (home.Layout, error) {
	if root := getenv("ASV_HOME"); root != "" {
		return home.Layout{Root: root}, nil
	}
	root, err := home.DefaultRoot()
	if err != nil {
		return home.Layout{}, err
	}
	return home.Layout{Root: root}, nil
}

func userHome(getenv func(string) string) string {
	if h := getenv("HOME"); h != "" {
		return h
	}
	return getenv("USERPROFILE")
}

func cmdInit(getenv func(string) string, args []string, stdout io.Writer) error {
	l, err := layoutOf(getenv)
	if err != nil {
		return err
	}
	if err := l.Ensure(); err != nil {
		return err
	}
	cfg := discover.ScanHome(userHome(getenv), getenv)
	cfg.Roots = append(cfg.Roots, cursorRoot(getenv)...)
	if machine := flag(append([]string{"init"}, args...), "--machine"); machine != "" {
		cfg.MachineID = machine
	}
	if root := flag(append([]string{"init"}, args...), "--root"); root != "" {
		tool, path, ok := strings.Cut(root, "=")
		if !ok || tool == "" || path == "" {
			return fmt.Errorf("root must be tool=path")
		}
		cfg.Roots = append(cfg.Roots, discover.Root{Tool: tool, Path: path, Label: "manual"})
	}
	cfg.Roots = dedupe(cfg.Roots)
	if err := saveConfig(l.Config(), cfg); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "archive %s\n", l.Root)
	fmt.Fprintf(stdout, "roots %d\n", len(cfg.Roots))
	for _, r := range cfg.Roots {
		fmt.Fprintf(stdout, "%s\t%s\n", r.Tool, r.Path)
	}
	return nil
}

func cmdScan(getenv func(string) string, stdout, stderr io.Writer) error {
	l, err := layoutOf(getenv)
	if err != nil {
		return err
	}
	if err := l.Ensure(); err != nil {
		return err
	}
	cfg, err := loadConfig(l.Config())
	if err != nil || len(cfg.Roots) == 0 {
		cfg = discover.ScanHome(userHome(getenv), getenv)
		cfg.Roots = append(cfg.Roots, cursorRoot(getenv)...)
		cfg.Roots = dedupe(cfg.Roots)
		if err := saveConfig(l.Config(), cfg); err != nil {
			return err
		}
	}
	lock, err := platform.Lock(filepath.Join(l.Root, "scan.lock"))
	if err != nil {
		return fmt.Errorf("scan already running: %w", err)
	}
	defer lock.Close()
	db, err := search.Open(l.DB())
	if err != nil {
		return err
	}
	defer db.Close()
	store := blob.Store{Root: l.Blobs()}
	var sources, sessions, failed int
	worst := ""
	for _, root := range cfg.Roots {
		n, srcFailed, scanErr := scanRoot(db, store, root)
		sources++
		sessions += n
		failed += srcFailed
		status := reconcile.Status(reconcile.Counts{Src: n + srcFailed, Vault: n, ParseFailed: srcFailed})
		if scanErr != nil {
			fmt.Fprintf(stderr, "%s\t%s\t%s\n", root.Tool, root.Path, scanErr)
			status = "RED"
		}
		worst = worse(worst, status)
		fmt.Fprintf(stdout, "%s\t%s\t%d\t%s\n", status, root.Tool, n, root.Path)
	}
	worst = reconcile.RunStatus(sources, sessions, worst)
	fmt.Fprintf(stdout, "run\t%s\tsources %d\tsessions %d\n", worst, sources, sessions)
	if worst == "RED" {
		return fmt.Errorf("reconcile %s", worst)
	}
	return nil
}

func scanRoot(db *sql.DB, store blob.Store, root discover.Root) (int, int, error) {
	switch root.Tool {
	case "claude-code":
		return scanClaude(db, store, root)
	case "codex":
		return scanCodex(db, store, root)
	case "cursor":
		return scanCursor(db, store, root)
	default:
		return 0, 0, nil
	}
}

func cursorRoot(getenv func(string) string) []discover.Root {
	app := getenv("APPDATA")
	if app == "" {
		return nil
	}
	dir := filepath.Join(app, "Cursor", "User", "globalStorage")
	if _, err := os.Stat(filepath.Join(dir, "state.vscdb")); err != nil {
		return nil
	}
	return []discover.Root{{Tool: "cursor", Path: dir, Label: "Cursor"}}
}

func scanCursor(db *sql.DB, store blob.Store, root discover.Root) (int, int, error) {
	src := filepath.Join(root.Path, "state.vscdb")
	dir, err := os.MkdirTemp("", "asv-snap-")
	if err != nil {
		return 0, 0, err
	}
	defer os.RemoveAll(dir)
	snap, err := ingest.SnapshotSQLite(src, dir)
	if err != nil {
		return 0, 0, err
	}
	refs, err := cursor.Reader{}.List(snap)
	if err != nil {
		return 0, 0, err
	}
	return ingestRefs(db, store, root, len(refs), func(i int) (string, []byte, model.Session, error) {
		raw := []byte(refs[i].Value)
		sess, err := cursor.Assemble(raw, refs[i].Bubbles)
		if sess.NativeID == "" {
			sess.NativeID = refs[i].ID
		}
		return refs[i].ID, raw, sess, err
	})
}

func scanClaude(db *sql.DB, store blob.Store, root discover.Root) (int, int, error) {
	refs, err := claude.Reader{}.List(root.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, 0, nil
		}
		return 0, 0, err
	}
	return ingestRefs(db, store, root, len(refs), func(i int) (string, []byte, model.Session, error) {
		raw, err := readAllowed(refs[i].Path)
		if err != nil {
			return "", nil, model.Session{}, err
		}
		sess, err := claude.Reader{}.Parse(raw)
		if sess.NativeID == "" {
			sess.NativeID = refs[i].ID
		}
		return refs[i].ID, raw, sess, err
	})
}

func scanCodex(db *sql.DB, store blob.Store, root discover.Root) (int, int, error) {
	refs, err := codex.Reader{}.List(root.Path)
	if err != nil {
		return 0, 0, err
	}
	return ingestRefs(db, store, root, len(refs), func(i int) (string, []byte, model.Session, error) {
		raw, err := readAllowed(refs[i].Path)
		if err != nil {
			return "", nil, model.Session{}, err
		}
		sess, err := codex.Reader{}.Parse(raw)
		if sess.NativeID == "" {
			sess.NativeID = refs[i].ID
		}
		return refs[i].ID, raw, sess, err
	})
}

func ingestRefs(db *sql.DB, store blob.Store, root discover.Root, n int, one func(int) (string, []byte, model.Session, error)) (int, int, error) {
	ok, failed := 0, 0
	for i := 0; i < n; i++ {
		_, raw, sess, err := one(i)
		if err != nil {
			failed++
			continue
		}
		sum, err := store.Put(bytes.NewReader(raw))
		if err != nil {
			return ok, failed, err
		}
		if sess.Status == "" {
			sess.Status = "ok"
		}
		if err := search.Save(db, sourceID(root), root.Tool, root.Path, "A", sess, sum); err != nil {
			return ok, failed, err
		}
		sid := sourceID(root) + ":" + sess.NativeID
		for _, hit := range secret.Scan(sess.NativeID, sess.Text(), []byte("asv-local")) {
			if _, err := db.Exec(`INSERT INTO secret_hit(session_id, locator, rule, fingerprint) VALUES(?, ?, ?, ?)`,
				sid, hit.Locator, hit.Rule, hit.HMAC); err != nil {
				return ok, failed, err
			}
		}
		ok++
	}
	return ok, failed, nil
}

func readAllowed(path string) ([]byte, error) {
	if rule, blocked := deny.Check(path); blocked {
		return nil, deny.Refuse(path, rule)
	}
	f, err := platform.OpenRead(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

func cmdDoctor(getenv func(string) string, stdout io.Writer) error {
	l, err := layoutOf(getenv)
	if err != nil {
		return err
	}
	db, err := search.Open(l.DB())
	if err != nil {
		return err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT tool, install_root, version_fingerprint, tier,
		(SELECT COUNT(*) FROM session WHERE session.source_id = source.id)
		FROM source ORDER BY tool, install_root`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var sources []doctor.Source
	for rows.Next() {
		var s doctor.Source
		var n int
		if err := rows.Scan(&s.Tool, &s.Path, &s.Version, &s.Tier, &n); err != nil {
			return err
		}
		s.Status = "GREEN"
		if n == 0 {
			s.Status = "RED"
		}
		sources = append(sources, s)
	}
	days := 0
	for _, s := range sources {
		if s.Tool != "claude-code" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(s.Path, "settings.json"))
		if err == nil {
			days = doctor.CleanupDays(b)
		}
	}
	fmt.Fprint(stdout, doctor.Report(sources, days))
	return nil
}

func cmdSearch(getenv func(string) string, q string, stdout io.Writer) error {
	l, err := layoutOf(getenv)
	if err != nil {
		return err
	}
	db, err := search.Open(l.DB())
	if err != nil {
		return err
	}
	defer db.Close()
	hits, err := search.Find(db, q)
	if err != nil {
		return err
	}
	if len(hits) == 0 {
		fmt.Fprintln(stdout, "0")
		return nil
	}
	for _, hit := range hits {
		fmt.Fprintf(stdout, "%s\t%s\n", hit.NativeID, strings.ReplaceAll(hit.Snippet, "\n", " "))
	}
	return nil
}

func cmdShow(getenv func(string) string, id string, raw bool, stdout io.Writer) error {
	l, err := layoutOf(getenv)
	if err != nil {
		return err
	}
	db, err := search.Open(l.DB())
	if err != nil {
		return err
	}
	defer db.Close()
	if raw {
		var hash string
		err := db.QueryRow(`SELECT rs.blob_hash FROM raw_segment rs
			JOIN session s ON s.id = rs.session_id WHERE s.native_id = ?`, id).Scan(&hash)
		if err != nil {
			return err
		}
		body, err := (blob.Store{Root: l.Blobs()}).Get(hash)
		if err != nil {
			return err
		}
		_, err = stdout.Write(body)
		return err
	}
	rows, err := db.Query(`SELECT m.role, p.text FROM part p
		JOIN message m ON m.id = p.message_id
		JOIN session s ON s.id = m.session_id
		WHERE s.native_id = ? ORDER BY m.seq, p.id`, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var role, text string
		if err := rows.Scan(&role, &text); err != nil {
			return err
		}
		if n > 0 {
			fmt.Fprintln(stdout)
		}
		fmt.Fprintf(stdout, "%s: %s", role, text)
		n++
	}
	if n == 0 {
		return fmt.Errorf("session %s not found", id)
	}
	fmt.Fprintln(stdout)
	return rows.Err()
}

func cmdRestore(getenv func(string) string, args []string, stdout io.Writer) error {
	if has(args, "--undo") {
		id := flag(append([]string{"restore"}, args...), "--undo")
		if id == "" && len(args) > 0 && args[0] != "--undo" {
			id = args[0]
		}
		if id == "" {
			return fmt.Errorf("usage: asv restore --undo <id>")
		}
		l, err := layoutOf(getenv)
		if err != nil {
			return err
		}
		return restore.Undo(filepath.Join(l.RestoreBackups(), "journal-"+id+".json"))
	}
	if len(args) == 0 {
		return fmt.Errorf("usage: asv restore <id> --to <dir> [--apply] [--force]")
	}
	id := args[0]
	dir := flag(append([]string{"restore"}, args...), "--to")
	if dir == "" {
		return fmt.Errorf("restore needs --to <dir>")
	}
	apply := has(args, "--apply")
	force := has(args, "--force")
	l, err := layoutOf(getenv)
	if err != nil {
		return err
	}
	db, err := search.Open(l.DB())
	if err != nil {
		return err
	}
	defer db.Close()
	sess, tool, err := loadSession(db, id)
	if err != nil {
		return err
	}
	var hits int
	_ = db.QueryRow(`SELECT COUNT(*) FROM secret_hit sh JOIN session s ON s.id = sh.session_id WHERE s.native_id = ?`, id).Scan(&hits)
	if err := restore.GateRestore(hits, false, nil); err != nil {
		return err
	}
	note := restore.Note(tool, id)
	var file restore.File
	tier := "R3"
	if force && tool == "claude-code" {
		tier = "R1"
		file = restore.ClaudeFile(sess, sess.Project, "asv-"+id, note)
	} else if force && tool == "codex" {
		tier = "R1"
		file = restore.CodexFile(sess, time.Now().UTC().Format("2006/01/02"), "asv-"+id, sess.Project, note)
	} else {
		body := restore.Handoff(sess, 20)
		file = restore.File{Rel: "handoff-" + id + ".md", Body: []byte(body)}
	}
	fmt.Fprintf(stdout, "tier %s\nfile %s\nbytes %d\n", tier, file.Rel, len(file.Body))
	if !apply {
		fmt.Fprintln(stdout, "dry-run")
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.MkdirAll(l.RestoreBackups(), 0o700); err != nil {
		return err
	}
	return restore.Engine{}.Apply(dir, restore.Plan{Tier: tier, Files: []restore.File{file}}, filepath.Join(l.RestoreBackups(), "journal-"+id+".json"))
}

func cmdMCP(getenv func(string) string, in io.Reader, stdout io.Writer) error {
	l, err := layoutOf(getenv)
	if err != nil {
		return err
	}
	db, err := search.Open(l.DB())
	if err != nil {
		return err
	}
	defer db.Close()
	return mcp.Serve(in, stdout,
		func(q string) string {
			hits, err := search.Find(db, q)
			if err != nil {
				return err.Error()
			}
			var b strings.Builder
			for _, h := range hits {
				fmt.Fprintf(&b, "%s\n", h.NativeID)
			}
			return b.String()
		},
		func(id string) string {
			text := ""
			_ = db.QueryRow(`SELECT p.text FROM part p JOIN message m ON m.id = p.message_id JOIN session s ON s.id = m.session_id WHERE s.native_id = ?`, id).Scan(&text)
			return text
		},
		func(id string) string {
			sess, _, err := loadSession(db, id)
			if err != nil {
				return err.Error()
			}
			return restore.Handoff(sess, 20)
		},
	)
}

func loadSession(db *sql.DB, id string) (model.Session, string, error) {
	var tool, project, title, version string
	err := db.QueryRow(`SELECT src.tool, s.project_path, s.title, src.version_fingerprint
		FROM session s JOIN source src ON src.id = s.source_id WHERE s.native_id = ?`, id).Scan(&tool, &project, &title, &version)
	if err != nil {
		return model.Session{}, "", err
	}
	text := ""
	_ = db.QueryRow(`SELECT p.text FROM part p JOIN message m ON m.id = p.message_id JOIN session s ON s.id = m.session_id WHERE s.native_id = ?`, id).Scan(&text)
	sess := model.Session{
		NativeID: id,
		Project:  project,
		Title:    title,
		Version:  version,
		Messages: []model.Message{{Role: "user", Parts: []model.Part{{Kind: "text", Text: text}}}},
	}
	return sess, tool, nil
}

func cmdUI(getenv func(string) string, addr string, stdout io.Writer) error {
	l, err := layoutOf(getenv)
	if err != nil {
		return err
	}
	db, err := search.Open(l.DB())
	if err != nil {
		return err
	}
	defer db.Close()
	token, err := ui.Token()
	if err != nil {
		return err
	}
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	ln, err := ui.Listen(addr)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("http://%s/?token=%s\n", ln.Addr().String(), token)
	fmt.Fprint(stdout, line)
	if f, ok := stdout.(*os.File); ok {
		_ = f.Sync()
	}
	_ = os.WriteFile(filepath.Join(l.Root, "ui.url"), []byte(strings.TrimSpace(line)), 0o600)
	return ui.Serve(ln, ui.Handler(token, []byte(ui.Page), db))
}

func worse(a, b string) string {
	rank := map[string]int{"": 0, "GREEN": 1, "AMBER": 2, "RED": 3}
	if rank[b] > rank[a] {
		return b
	}
	return a
}

func sourceID(root discover.Root) string {
	return root.Tool + "|" + root.Path
}

func dedupe(in []discover.Root) []discover.Root {
	seen := map[string]bool{}
	var out []discover.Root
	for _, r := range in {
		if seen[r.Path] {
			continue
		}
		seen[r.Path] = true
		out = append(out, r)
	}
	return out
}

func has(args []string, flagName string) bool {
	for _, a := range args {
		if a == flagName {
			return true
		}
	}
	return false
}

func flag(args []string, name string) string {
	for i := 0; i < len(args)-1; i++ {
		if args[i] == name {
			return args[i+1]
		}
	}
	return ""
}
