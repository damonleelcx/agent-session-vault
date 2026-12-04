package export

import (
	"bytes"
	"io"

	"filippo.io/age"
)

// Seal wraps bytes with an age passphrase.
func Seal(passphrase string, plain []byte) ([]byte, error) {
	recipient, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	w, err := age.Encrypt(&buf, recipient)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(plain); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Open reads a passphrase-sealed blob.
func Open(passphrase string, boxed []byte) ([]byte, error) {
	identity, err := age.NewScryptIdentity(passphrase)
	if err != nil {
		return nil, err
	}
	r, err := age.Decrypt(bytes.NewReader(boxed), identity)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(r)
}
