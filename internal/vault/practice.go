package vault

import (
	"bytes"
	"crypto/rand"
	"io"

	"filippo.io/age"
)

// Practice exercises the native format with an ephemeral in-memory identity.
// It neither exports a key nor certifies the user's own files or backup.
func Practice() error {
	id, err := age.GenerateHybridIdentity()
	if err != nil {
		return ErrCrypt
	}
	sample := make([]byte, 131073)
	copy(sample, "Fictional example")
	if _, err = rand.Read(sample[20:]); err != nil {
		return ErrCrypt
	}
	var archive bytes.Buffer
	if err = encrypt(&archive, bytes.NewReader(sample), id.Recipient()); err != nil {
		return err
	}
	recovered, err := age.Decrypt(&archive, id)
	if err != nil {
		return ErrRecovery
	}
	b, err := io.ReadAll(io.LimitReader(recovered, int64(len(sample)+1)))
	if err != nil || !bytes.Equal(b, sample) {
		return ErrRecovery
	}
	return nil
}
