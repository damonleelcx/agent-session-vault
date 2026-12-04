package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHintDoesNotChangeSettings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	body := []byte(`{"cleanupPeriodDays":30}`)
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	days := CleanupDays(before)
	report := Report(nil, days)
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("settings were modified")
	}
	if !strings.Contains(report, "30") || !strings.Contains(report, "不会改") {
		t.Fatalf("report %s", report)
	}
	if !strings.Contains(report, "R3\tcursor\t") {
		t.Fatalf("missing R3 reason %s", report)
	}
}
