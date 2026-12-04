package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/damonleelcx/agent-session-vault/internal/export"
	"github.com/damonleelcx/agent-session-vault/internal/mcp"
	"github.com/damonleelcx/agent-session-vault/internal/model"
	"github.com/damonleelcx/agent-session-vault/internal/platform"
	"github.com/damonleelcx/agent-session-vault/internal/schedule"
	"github.com/damonleelcx/agent-session-vault/internal/search"
)

func cmdSchedule(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		fmt.Fprintln(stdout, schedule.Render(platform.OS(), "asv"))
		return nil
	}
	files, argv, err := schedule.Plan(platform.OS(), args[0], "asv")
	if err != nil {
		return err
	}
	for name, body := range files {
		fmt.Fprintf(stdout, "file %s\n%s\n", name, body)
	}
	fmt.Fprintln(stdout, strings.Join(argv, " "))
	if !has(args, "--apply") {
		return nil
	}
	if len(argv) == 0 {
		return nil
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout = stdout
	cmd.Stderr = stdout
	return cmd.Run()
}

func cmdExport(getenv func(string) string, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: asv export <id> --format md|html|json|bundle [--to file] [--age pass]")
	}
	id := args[0]
	format := flag(append([]string{"export"}, args...), "--format")
	if format == "" {
		format = "md"
	}
	l, err := layoutOf(getenv)
	if err != nil {
		return err
	}
	db, err := search.Open(l.DB())
	if err != nil {
		return err
	}
	defer db.Close()
	sess, _, err := loadSession(db, id)
	if err != nil {
		return err
	}
	if err := export.GateExport(sess.Text(), []byte("asv-local")); err != nil {
		return err
	}
	body, err := renderExport(sess, format, flag(append([]string{"export"}, args...), "--age"))
	if err != nil {
		return err
	}
	out := flag(append([]string{"export"}, args...), "--to")
	if out == "" {
		_, err = stdout.Write(body)
		return err
	}
	return os.WriteFile(out, body, 0o600)
}

func renderExport(sess model.Session, format, pass string) ([]byte, error) {
	switch format {
	case "html":
		return []byte(export.HTML(sess)), nil
	case "json":
		return export.JSON(sess), nil
	case "bundle":
		blobs, list := export.Prepare(map[string][]byte{sess.NativeID: []byte(sess.Text())}, true)
		man := export.Manifest{Version: "1", Machine: "local", Sessions: []string{sess.NativeID}, Blobs: list}
		var buf bytes.Buffer
		if err := export.Write(&buf, man, blobs); err != nil {
			return nil, err
		}
		if pass == "" {
			return buf.Bytes(), nil
		}
		return export.Seal(pass, buf.Bytes())
	default:
		return []byte(export.Markdown(sess)), nil
	}
}

func cmdImport(getenv func(string) string, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: asv import <file> [--age pass]")
	}
	raw, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	if pass := flag(append([]string{"import"}, args...), "--age"); pass != "" {
		raw, err = export.Open(pass, raw)
		if err != nil {
			return err
		}
	}
	man, blobs, err := export.Read(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	var text strings.Builder
	for _, blob := range man.Blobs {
		text.Write(blobs[blob.Hash])
	}
	l, err := layoutOf(getenv)
	if err != nil {
		return err
	}
	db, err := search.Open(l.DB())
	if err != nil {
		return err
	}
	defer db.Close()
	n := 0
	for _, id := range man.Sessions {
		created, err := search.ImportSession(db, man.Machine, "bundle", model.Session{
			NativeID: id,
			Title:    id,
			Messages: []model.Message{{Role: "user", Parts: []model.Part{{Kind: "text", Text: text.String()}}}},
		})
		if err != nil {
			return err
		}
		if created {
			n++
		}
	}
	fmt.Fprintf(stdout, "imported %d\n", n)
	return nil
}

func cmdMCPInstall(args []string, stdout io.Writer) error {
	path := flag(append([]string{"mcp", "install"}, args...), "--config")
	if path == "" {
		return fmt.Errorf("usage: asv mcp install --config <file> [--command asv]")
	}
	exe := flag(append([]string{"mcp", "install"}, args...), "--command")
	if exe == "" {
		exe = "asv"
	}
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	out, err := mcp.MergeConfig(existing, exe)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, out, 0o600); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "mcp %s\n", path)
	return nil
}
