// The four operations take file paths, never key bytes.
package main

import (
	"axiom.local/vault/internal/vault"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

const usage = "Usage: axiom init PRIVATE PUBLIC | fingerprint PUBLIC | seal INPUT PUBLIC VERIFIED_SHA256 OUTPUT | open ARCHIVE PRIVATE OUTPUT"

func run(args []string) (string, error) {
	if len(args) > 0 {
		switch args[0] {
		case "init":
			if len(args) == 3 {
				return vault.Init(args[1], args[2])
			}
		case "fingerprint":
			if len(args) == 2 {
				return vault.Fingerprint(args[1])
			}
		case "seal":
			if len(args) == 5 {
				return "Encrypted successfully. Recovery has not been tested.", vault.Seal(args[1], args[2], args[3], args[4])
			}
		case "open":
			if len(args) == 4 {
				return "Recovered a new file. Origin and freshness are unverified.", vault.Open(args[1], args[2], args[3])
			}
		}
	}
	return "", errors.New(usage)
}

func execute(args []string, stdout, stderr io.Writer) (code int) {
	defer func() {
		if recover() != nil {
			code = 1
		}
	}()
	var result string
	var err error
	if len(args) == 1 && args[0] == "--desktop" {
		result, err = bridge(os.Stdin)
	} else {
		result, err = run(args)
	}
	if err != nil {
		if _, e := fmt.Fprintln(stderr, err); e != nil {
			return 2
		}
		return 1
	}
	if _, err = fmt.Fprintln(stdout, result); err != nil {
		return 2
	}
	return 0
}
func main() { debug.SetTraceback("none"); os.Exit(execute(os.Args[1:], os.Stdout, os.Stderr)) }
