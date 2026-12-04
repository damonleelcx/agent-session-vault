package export

import "testing"

func TestHashAndRejectTamper(t *testing.T) {
	body := []byte("session-bytes\n")
	hash := Hash(body)
	man := Manifest{Version: "1", Machine: "win", Sessions: []string{"s1"}, Blobs: []Blob{{Hash: hash, Size: len(body)}}}
	got, blobs, err := RoundTrip(man, map[string][]byte{hash: body})
	if err != nil {
		t.Fatal(err)
	}
	if got.Machine != "win" || string(blobs[hash]) != string(body) {
		t.Fatalf("%+v", got)
	}
	man.Blobs[0].Hash = Hash([]byte("other"))
	if _, _, err := RoundTrip(man, map[string][]byte{man.Blobs[0].Hash: body}); err == nil {
		t.Fatal("tampered blob was accepted")
	}
}

func TestImportDedupKey(t *testing.T) {
	a := Hash([]byte("same"))
	b := Hash([]byte("same"))
	if a != b {
		t.Fatal("same bytes produced two hashes")
	}
}
