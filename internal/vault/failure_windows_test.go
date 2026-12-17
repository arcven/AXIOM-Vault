package vault

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"filippo.io/age"
	"golang.org/x/sys/windows"
)

// Fault injection is only at the I/O boundary. All age operations are real.
type quota struct {
	w    io.Writer
	left int
	hit  bool
}

func (q *quota) Write(p []byte) (int, error) {
	if len(p) <= q.left {
		q.left -= len(p)
		return q.w.Write(p)
	}
	n, e := q.w.Write(p[:q.left])
	if e != nil {
		return n, e
	}
	q.hit = true
	q.left = 0
	return n, windows.ERROR_DISK_FULL
}

func TestWriteFailures(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "in")
	dst := filepath.Join(d, "out")
	if os.WriteFile(src, bytes.Repeat([]byte{7}, 200000), 0600) != nil {
		t.Fatal("fixture")
	}
	id, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"interrupted", "disk-full", "finalization"} {
		t.Run(kind, func(t *testing.T) {
			var hit bool
			err := transform(src, dst, func(w io.Writer, r io.Reader) error {
				if kind == "interrupted" {
					if _, e := io.CopyN(w, r, 91); e != nil {
						return e
					}
					hit = true
					return io.ErrUnexpectedEOF
				}
				q := &quota{w: w, left: 72000}
				if kind == "finalization" {
					// Measure header+nonce for this actual encryption, then reject the last chunk.
					aw, e := age.Encrypt(q, id.Recipient())
					if e != nil {
						return e
					}
					if _, e = aw.Write([]byte{1}); e != nil {
						return e
					}
					q.left = 0
					e = aw.Close()
					hit = q.hit
					return e
				}
				e := encrypt(q, r, id.Recipient())
				hit = q.hit
				return e
			})
			if err == nil || !hit {
				t.Fatal("fault was not propagated")
			}
			entries, e := os.ReadDir(d)
			if e != nil || len(entries) != 1 || entries[0].Name() != "in" {
				t.Fatal("partial output leaked")
			}
		})
	}
}
