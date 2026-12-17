// Package safeio is the only production layer that opens filesystem objects.
package safeio

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrPath    = errors.New("use distinct regular files in your own local NTFS folders, without links")
	ErrAccess  = errors.New("cannot read the file or verify its owner and permissions")
	ErrWrite   = errors.New("cannot save a new file: check free space, permissions and destination name")
	ErrPublish = errors.New("could not publish a new file: choose an unused destination")
	ErrClose   = errors.New("a file handle did not close cleanly, check the result")
	ErrCleanup = errors.New("temporary file cleanup was incomplete, check the selected folder")
)

func SameName(a, b string) bool {
	x, e := filepath.Abs(a)
	y, f := filepath.Abs(b)
	return e != nil || f != nil || strings.EqualFold(x, y)
}

type Input struct{ file *os.File }

func (f *Input) Read(b []byte) (int, error) { return f.file.Read(b) }
func (f *Input) Close() error {
	if f.file.Close() != nil {
		return ErrClose
	}
	return nil
}
