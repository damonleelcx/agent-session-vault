package reconcile

import "testing"

func TestStatus(t *testing.T) {
	cases := []struct {
		name string
		in   Counts
		want string
	}{
		{"missing", Counts{Src: 3, Vault: 2}, "RED"},
		{"drop", Counts{Src: 4, Vault: 4, PrevSrc: 10, HasPrev: true}, "RED"},
		{"zeroed", Counts{Src: 0, Vault: 0, PrevSrc: 5, HasPrev: true}, "RED"},
		{"parse", Counts{Src: 2, Vault: 2, ParseFailed: 1}, "AMBER"},
		{"ok", Counts{Src: 2, Vault: 2, PrevSrc: 2, HasPrev: true}, "GREEN"},
	}
	for _, tc := range cases {
		if got := Status(tc.in); got != tc.want {
			t.Fatalf("%s: got %s want %s", tc.name, got, tc.want)
		}
	}
}

func TestEmptyRunIsRed(t *testing.T) {
	if got := RunStatus(0, 0, "GREEN"); got != "RED" {
		t.Fatalf("zero sources: %s", got)
	}
	if got := RunStatus(1, 0, "GREEN"); got != "RED" {
		t.Fatalf("zero sessions: %s", got)
	}
	if got := RunStatus(1, 3, "GREEN"); got != "GREEN" {
		t.Fatalf("real green: %s", got)
	}
}
