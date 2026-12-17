package main

import (
	"axiom.local/vault/internal/vault"
	"bytes"
	"errors"
	"io"
	"unicode/utf8"
)

// One request per child. UTF-8 fields are separated by NUL, impossible in
// Windows filenames. No path is passed through the command line or a shell.
func bridge(input io.Reader) (string, error) {
	const limit = 128 * 1024
	invalid := errors.New("invalid desktop request")
	b, err := io.ReadAll(io.LimitReader(input, limit+1))
	if err != nil || len(b) > limit || !utf8.Valid(b) {
		return "", invalid
	}
	fields := bytes.SplitN(b, []byte{0}, 6)
	if len(fields) > 5 {
		return "", invalid
	}
	args := make([]string, len(fields))
	for i, f := range fields {
		if len(f) == 0 {
			return "", invalid
		}
		args[i] = string(f)
	}
	if len(args) == 1 && args[0] == "practice" {
		return "Recovery tested on the generated sample only.", vault.Practice()
	}
	return run(args)
}
