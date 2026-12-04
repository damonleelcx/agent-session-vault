package export

import "testing"

func TestSealRoundTrip(t *testing.T) {
	boxed, err := Seal("correct horse", []byte("session"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Open("correct horse", boxed)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "session" {
		t.Fatalf("%s", plain)
	}
	if _, err := Open("wrong", boxed); err == nil {
		t.Fatal("wrong passphrase opened the blob")
	}
}
