package ingest

import "testing"

func TestChangedKeys(t *testing.T) {
	prev := map[string]string{"a": HashValue("one"), "b": HashValue("same")}
	next := map[string]string{"a": "two", "b": "same"}
	got := ChangedKeys(prev, next)
	if len(got) != 1 || got[0] != "a" {
		t.Fatalf("%v", got)
	}
}
