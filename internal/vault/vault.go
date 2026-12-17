// Package vault only accepts native hybrid age keys. File policy is in safeio.
package vault

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"

	"axiom.local/vault/internal/safeio"
	"filippo.io/age"
)

var (
	ErrKey         = errors.New("select one canonical hybrid age key of the requested type")
	ErrFingerprint = errors.New("the full verified recipient fingerprint is required and must match")
	ErrCrypt       = errors.New("encryption did not finish")
	ErrRecovery    = errors.New("recovery failed: check the identity and the complete archive")
	ErrSource      = errors.New("choose a data file, never a recovery key")
)

func fingerprint(r *age.HybridRecipient) string {
	sum := sha256.Sum256([]byte(r.String()))
	return hex.EncodeToString(sum[:])
}

func Init(identity, public string) (string, error) {
	if safeio.SameName(identity, public) {
		return "", safeio.ErrPath
	}
	id, err := age.GenerateHybridIdentity()
	if err != nil {
		return "", ErrCrypt
	}
	rec := id.Recipient()
	// Prepare both before publishing. A public export failure may leave the
	// complete protected identity. Never roll back by deleting a published name.
	private, err := safeio.Stage(identity)
	if err != nil {
		return "", err
	}
	defer private.Abort() // A no-op after a checked commit or abort. Also covers a panic.
	pub, err := safeio.Stage(public)
	if err != nil {
		return "", errors.Join(err, private.Abort())
	}
	defer pub.Abort()
	if _, err = io.WriteString(private, id.String()+"\n"); err == nil {
		_, err = io.WriteString(pub, rec.String()+"\n")
	}
	if err != nil {
		return "", errors.Join(safeio.ErrWrite, private.Abort(), pub.Abort())
	}
	if err = private.Commit(); err != nil {
		return "", errors.Join(err, pub.Abort())
	}
	if err = pub.Commit(); err != nil {
		return "", errors.Join(errors.New("private key saved but public export failed"), err)
	}
	return fingerprint(rec), nil
}

func keyText(path string, private bool) (string, error) {
	f, err := safeio.Open(path, private)
	if err != nil {
		return "", err
	}
	const limit = 8192
	b, readErr := io.ReadAll(io.LimitReader(f, limit+1))
	closeErr := f.Close()
	if readErr != nil || closeErr != nil || len(b) > limit {
		return "", ErrKey
	}
	s := strings.TrimSuffix(string(b), "\n")
	if len(s) < len(b) {
		s = strings.TrimSuffix(s, "\r")
	}
	if s == "" || strings.ContainsAny(s, "\n\r\t ") {
		return "", ErrKey
	}
	return s, nil
}

func recipient(path string) (*age.HybridRecipient, error) {
	s, err := keyText(path, false)
	if err != nil {
		return nil, err
	}
	r, err := age.ParseHybridRecipient(s)
	if err != nil || r.String() != s {
		return nil, ErrKey
	}
	return r, nil
}

func Fingerprint(path string) (string, error) {
	r, err := recipient(path)
	if err != nil {
		return "", err
	}
	return fingerprint(r), nil
}

func Seal(input, public, verified, output string) error {
	if safeio.SameName(input, public) || safeio.SameName(output, public) {
		return safeio.ErrPath
	}
	r, err := recipient(public)
	if err != nil {
		return err
	}
	if fingerprint(r) != verified {
		return ErrFingerprint
	}
	return transform(input, output, func(dst io.Writer, src io.Reader) error {
		return encrypt(dst, src, r)
	})
}

func encrypt(dst io.Writer, src io.Reader, r *age.HybridRecipient) error {
	br := bufio.NewReader(src)
	prefix, err := br.Peek(len("AGE-SECRET-KEY-"))
	if err != nil && err != io.EOF {
		return ErrSource
	}
	if string(prefix) == "AGE-SECRET-KEY-" {
		return ErrSource
	}
	w, err := age.Encrypt(dst, r)
	if err != nil {
		return ErrCrypt
	}
	_, copyErr := io.Copy(w, br)
	closeErr := w.Close()
	if copyErr != nil || closeErr != nil {
		return ErrCrypt
	}
	return nil
}

func Open(archive, identity, output string) error {
	if safeio.SameName(archive, identity) || safeio.SameName(output, identity) {
		return safeio.ErrPath
	}
	s, err := keyText(identity, true)
	if err != nil {
		return err
	}
	id, err := age.ParseHybridIdentity(s)
	if err != nil || id.String() != s {
		return ErrKey
	}
	return transform(archive, output, func(dst io.Writer, src io.Reader) error {
		return decrypt(dst, src, id)
	})
}

func decrypt(dst io.Writer, src io.Reader, id *age.HybridIdentity) error {
	dec, err := age.Decrypt(src, id)
	if err != nil {
		return ErrRecovery
	}
	if _, err = io.Copy(dst, dec); err != nil {
		return ErrRecovery
	}
	return nil
}

// Unexpected library failures must follow the same close and abort path.
// Suppress panic text because it could include input data.
func runStream(run func(io.Writer, io.Reader) error, dst io.Writer, src io.Reader) (err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("stream processing stopped unexpectedly")
		}
	}()
	return run(dst, src)
}

func transform(input, output string, run func(io.Writer, io.Reader) error) error {
	if safeio.SameName(input, output) {
		return safeio.ErrPath
	}
	src, err := safeio.Open(input, false)
	if err != nil {
		return err
	}
	tmp, err := safeio.Stage(output)
	if err != nil {
		return errors.Join(err, src.Close())
	}
	err = errors.Join(runStream(run, tmp, src), src.Close())
	if err != nil {
		return errors.Join(err, tmp.Abort())
	}
	return tmp.Commit()
}
