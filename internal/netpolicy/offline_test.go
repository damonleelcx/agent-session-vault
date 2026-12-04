package netpolicy

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoNetworkImportsInTheModule(t *testing.T) {
	root := moduleRoot(t)
	banned := map[string]bool{
		"net": true, "net/http": true, "net/http/httptest": false,
	}
	var hits []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			base := d.Name()
			if base == ".git" || base == "testdata" || base == "research" || base == ".gotmp" || base == ".gocache" || base == "build" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		allowed := strings.HasPrefix(rel, "internal/ui/") || strings.HasPrefix(rel, "internal/cloud/")
		for _, imp := range file.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if banned[p] && !allowed {
				hits = append(hits, path+" imports "+p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) > 0 {
		t.Fatalf("default build must stay offline:\n%s", strings.Join(hits, "\n"))
	}
	if len(Allowlist) != 0 {
		t.Fatalf("allowlist = %v, want empty until a connector is explicitly enabled", Allowlist)
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
