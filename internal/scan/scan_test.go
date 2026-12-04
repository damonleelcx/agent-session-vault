package scan

import (
	"errors"
	"testing"
)

func TestOneFailureDoesNotStopOthers(t *testing.T) {
	got, err := Run([]Source{
		{Name: "a", Present: true, List: func() (int, error) { return 0, errors.New("boom") }},
		{Name: "b", Present: true, List: func() (int, error) { return 4, nil }},
		{Name: "c", Present: false, List: func() (int, error) { return 9, nil }},
	}, 100, 10)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Status != "error" || got[1].Count != 4 || !got[2].Gone {
		t.Fatalf("%+v", got)
	}
	if got[2].Count != 0 {
		t.Fatal("gone source was still listed")
	}
}

func TestDiskPrecheck(t *testing.T) {
	_, err := Run(nil, 1, 10)
	if !errors.Is(err, ErrDisk) {
		t.Fatalf("%v", err)
	}
}

func TestNotifyFailureStillLogs(t *testing.T) {
	var logged string
	err := Notify(func(string) error { return errors.New("no toast") }, func(m string) error {
		logged = m
		return nil
	}, "RED claude")
	if err == nil || logged != "RED claude" {
		t.Fatalf("err %v logged %q", err, logged)
	}
}
