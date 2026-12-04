package schedule

import "testing"

func TestPlanRegistersAndRemoves(t *testing.T) {
	for _, goos := range []string{"windows", "darwin", "linux"} {
		files, argv, err := Plan(goos, "install", "/usr/local/bin/asv")
		if err != nil || len(argv) == 0 || len(files) == 0 {
			t.Fatalf("%s install %v %v", goos, argv, err)
		}
		for _, body := range files {
			if !MissedRun(body) {
				t.Fatalf("%s no catch-up", goos)
			}
		}
		_, off, err := Plan(goos, "uninstall", "/usr/local/bin/asv")
		if err != nil || len(off) == 0 {
			t.Fatalf("%s uninstall %v", goos, err)
		}
	}
}
