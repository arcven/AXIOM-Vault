//go:build windows

package integration

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"axiom.local/vault/internal/vault"
	"filippo.io/age"
)

var join = filepath.Join

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func put(t *testing.T, p string, b []byte) { t.Helper(); check(t, os.WriteFile(p, b, 0600)) }
func read(t *testing.T, p string) []byte   { t.Helper(); b, e := os.ReadFile(p); check(t, e); return b }
func equal(t *testing.T, a, b []byte) {
	t.Helper()
	if !bytes.Equal(a, b) {
		t.Fatal("byte mismatch")
	}
}
func missing(t *testing.T, p string) {
	t.Helper()
	if _, err := os.Lstat(p); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("output unexpectedly present")
	}
}
func deny(t *testing.T, err error, p string) {
	t.Helper()
	if err == nil {
		t.Fatal("accepted invalid request")
	}
	missing(t, p)
	items, err := os.ReadDir(filepath.Dir(p))
	check(t, err)
	for _, item := range items {
		if strings.HasPrefix(item.Name(), ".axiom-") {
			t.Fatal("staging leak")
		}
	}
}
func cli(t *testing.T) string {
	t.Helper()
	if path := os.Getenv("AXIOM_CLI"); path != "" {
		return path
	}
	path := join(t.TempDir(), "axiom.exe")
	cmd := exec.Command("go", "build", "-trimpath", "-o", path, "../cmd/axiom")
	if err := cmd.Run(); err != nil {
		t.Fatal("could not build CLI")
	}
	return path
}
func TestRecoveryLab(t *testing.T) {
	root := t.TempDir()
	r, s, o := join(root, "recovery"), join(root, "sender"), join(root, "observer")
	for _, folder := range []string{r, s, o} {
		check(t, os.Mkdir(folder, 0700))
	}
	exe := cli(t)
	var log bytes.Buffer
	invoke := func(binary string, ok bool, args ...string) string {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Dir = root
		b, err := cmd.CombinedOutput()
		log.Write(b)
		if (err == nil) != ok {
			t.Fatal("unexpected CLI exit", args[0])
		}
		if !ok {
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 {
				t.Fatal("process did not reject normally")
			}
		}
		return strings.TrimSpace(string(b))
	}
	key, pub := join(r, "intended.key"), join(r, "public.txt")
	wrong, wrongpub := join(r, "other.key"), join(r, "other.txt")
	fp := invoke(exe, true, "init", key, pub)
	if fp == invoke(exe, true, "init", wrong, wrongpub) {
		t.Fatal("identities agree")
	}
	public := join(s, "public.txt")
	put(t, public, read(t, pub))
	if invoke(exe, true, "fingerprint", public) != fp {
		t.Fatal("fingerprint mismatch")
	}
	sum := sha256.Sum256(bytes.TrimSpace(read(t, pub)))
	if hex.EncodeToString(sum[:]) != fp {
		t.Fatal("fingerprint encoding")
	}
	plain, cipher := join(s, "notes.bin"), join(s, "notes.age")
	marker := make([]byte, 40)
	_, err := rand.Read(marker)
	check(t, err)
	data := bytes.Repeat(marker, 5000)
	put(t, plain, data)
	invoke(exe, true, "seal", plain, public, fp, cipher)
	senderFiles, e := os.ReadDir(s)
	check(t, e)
	if len(senderFiles) != 3 {
		t.Fatal("unexpected sender file")
	}
	archived := join(r, "copy.age")
	put(t, archived, read(t, cipher))
	recovered := join(r, "recovered")
	invoke(exe, true, "open", archived, key, recovered)
	equal(t, data, read(t, recovered))
	equal(t, data, read(t, plain))
	t.Run("Observer", func(t *testing.T) {
		copyExe, copyArchive, copyPub := join(o, "axiom.exe"), join(o, "seen.age"), join(o, "public.txt")
		for dst, src := range map[string]string{copyExe: exe, copyArchive: cipher, copyPub: public} {
			put(t, dst, read(t, src))
		}
		// Give the observer all production and test source, never fixture keys.
		check(t, filepath.WalkDir("..", func(path string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				if d.Name() == ".git" || d.Name() == "bin" {
					return filepath.SkipDir
				}
				return nil
			}
			if filepath.Ext(path) != ".go" && filepath.Ext(path) != ".cs" && d.Name() != "go.mod" && d.Name() != "go.sum" {
				return nil
			}
			rel, e := filepath.Rel("..", path)
			if e != nil {
				return e
			}
			dst := join(o, "source", rel)
			if e = os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
				return e
			}
			put(t, dst, read(t, path))
			return nil
		}))
		missingKey, out := join(o, "absent.key"), join(o, "leak")
		for _, k := range []string{missingKey, wrong, copyPub} {
			invoke(copyExe, false, "open", copyArchive, k, out)
			missing(t, out)
			deny(t, vault.Open(copyArchive, k, out), out)
			// The lock exists only in this test. Removing it exposes the same core.
			lock := func(locked bool) error {
				if locked {
					return errors.New("locked")
				}
				return vault.Open(copyArchive, k, out)
			}
			deny(t, lock(true), out)
			deny(t, lock(false), out)
		}
	})
	t.Run("Redaction", func(t *testing.T) {
		for _, secret := range [][]byte{marker, bytes.TrimSpace(read(t, key)), bytes.TrimSpace(read(t, wrong))} {
			samples := [][]byte{log.Bytes(), read(t, cipher), read(t, exe), read(t, pub)}
			for _, folder := range []string{r, s, o} {
				items, e := os.ReadDir(folder)
				check(t, e)
				for _, item := range items {
					n := item.Name()
					if strings.HasSuffix(n, ".log") || strings.HasSuffix(n, ".json") || strings.HasSuffix(n, ".config") {
						samples = append(samples, read(t, join(folder, n)))
					}
				}
			}
			for _, artifact := range samples {
				if bytes.Contains(artifact, secret) {
					t.Fatal("marker found")
				}
			}
		}
		if bytes.Contains(log.Bytes(), []byte(root)) || bytes.Contains(log.Bytes(), []byte("intended.key")) {
			t.Fatal("path in output")
		}
	})
	t.Run("UpstreamAge", func(t *testing.T) {
		ageCLI, err := exec.LookPath("age")
		if err != nil {
			t.Skip("age unavailable, both directions unverified")
		}
		version, err := exec.Command(ageCLI, "--version").CombinedOutput()
		check(t, err)
		if strings.TrimSpace(string(version)) != "v1.4.0" {
			t.Skip("expected v1.4.0 for reproducible interop")
		}
		fromApp := join(r, "upstream-open")
		check(t, exec.Command(ageCLI, "-d", "-i", key, "-o", fromApp, cipher).Run())
		equal(t, read(t, fromApp), data)
		fromAge := join(s, "upstream.age")
		check(t, exec.Command(ageCLI, "-e", "-R", public, "-o", fromAge, plain).Run())
		restored := join(r, "app-open")
		invoke(exe, true, "open", fromAge, key, restored)
		equal(t, read(t, restored), data)
	})
}

type fixture struct{ dir, key, pub, fp, src, archive, out string }

func setup(t *testing.T) fixture {
	d := t.TempDir()
	f := fixture{d, join(d, "identity"), join(d, "recipient"), "", join(d, "春天-आकाश.bin"), join(d, "é.age"), join(d, "日本語.txt")}
	var err error
	f.fp, err = vault.Init(f.key, f.pub)
	check(t, err)
	return f
}
func (f fixture) seal(t *testing.T, b []byte) {
	t.Helper()
	put(t, f.src, b)
	check(t, vault.Seal(f.src, f.pub, f.fp, f.archive))
}
func TestSizesAndUnicode(t *testing.T) {
	for _, n := range []int{0, 1, 65535, 65536, 65537, 131072, 32*1024*1024 + 5} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			f := setup(t)
			b := make([]byte, n)
			_, err := rand.Read(b)
			check(t, err)
			f.seal(t, b)
			check(t, vault.Open(f.archive, f.key, f.out))
			equal(t, b, read(t, f.out))
		})
	}
}
func TestCorruption(t *testing.T) {
	f := setup(t)
	f.seal(t, bytes.Repeat([]byte("sample"), 40000))
	pristine := read(t, f.archive)
	for _, name := range []string{"flip", "truncate", "append", "header", "oversized-header"} {
		t.Run(name, func(t *testing.T) {
			b := bytes.Clone(pristine)
			switch name {
			case "flip":
				b[len(b)-30] ^= 1
			case "truncate":
				b = b[:len(b)-1]
			case "append":
				b = append(b, 9, 8, 7)
			case "header":
				b[0] = 0
			case "oversized-header":
				b = bytes.Repeat([]byte("a"), (2<<20)+1)
			}
			bad := join(f.dir, name)
			put(t, bad, b)
			deny(t, vault.Open(bad, f.key, f.out), f.out)
			equal(t, b, read(t, bad))
		})
	}
}
func TestRecipientAndAlias(t *testing.T) {
	f := setup(t)
	f.seal(t, []byte("initial"))
	other := setup(t)
	deny(t, vault.Seal(f.src, other.pub, f.fp, f.out), f.out)
	deny(t, vault.Seal(f.key, f.pub, f.fp, f.out), f.out)
	initial := read(t, f.src)
	if vault.Seal(f.src, f.pub, f.fp, f.src) == nil || vault.Open(f.archive, f.key, f.src) == nil {
		t.Fatal("overwritten")
	}
	equal(t, initial, read(t, f.src))
	if _, err := vault.Init(f.out, f.pub); err == nil {
		t.Fatal("non-new public export")
	}
	missing(t, f.out)
	legacy, err := age.GenerateX25519Identity()
	check(t, err)
	pub := read(t, f.pub)
	for _, bad := range [][]byte{[]byte("malformed"), append(bytes.Clone(pub), pub...), []byte(legacy.Recipient().String()), read(t, f.key), bytes.Repeat([]byte("x"), 8193)} {
		p := join(f.dir, "invalid")
		put(t, p, bad)
		if _, e := vault.Fingerprint(p); e == nil {
			t.Fatal("accepted key")
		}
		deny(t, vault.Seal(f.src, p, f.fp, f.out), f.out)
	}
}
func TestRandomnessAndReplacement(t *testing.T) {
	f := setup(t)
	first := []byte("a fictional letter")
	f.seal(t, first)
	second := join(f.dir, "second")
	check(t, vault.Seal(f.src, f.pub, f.fp, second))
	if bytes.Equal(read(t, second), read(t, f.archive)) {
		t.Fatal("ciphertexts identical")
	}
	for i, path := range []string{f.archive, second} {
		dst := fmt.Sprintf("%s%d", f.out, i)
		check(t, vault.Open(path, f.key, dst))
		equal(t, first, read(t, dst))
	}
	// An observer with only the public file can substitute a valid message.
	other := []byte("replacement by a different sender")
	put(t, f.src, other)
	forged := join(f.dir, "replacement")
	check(t, vault.Seal(f.src, f.pub, f.fp, forged))
	put(t, f.archive, read(t, forged))
	check(t, vault.Open(f.archive, f.key, f.out))
	equal(t, other, read(t, f.out))
}
func TestConcurrentPublication(t *testing.T) {
	f := setup(t)
	b := bytes.Repeat([]byte("A"), 200000)
	f.seal(t, b)
	const n = 12
	var wg sync.WaitGroup
	start := make(chan struct{})
	r := make(chan error, n)
	for range n {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; r <- vault.Open(f.archive, f.key, f.out) }()
	}
	close(start)
	wg.Wait()
	close(r)
	wins := 0
	for err := range r {
		if err == nil {
			wins++
		}
	}
	if wins != 1 {
		t.Fatal("expected a single winner", wins)
	}
	equal(t, b, read(t, f.out))
	files, err := os.ReadDir(f.dir)
	check(t, err)
	if len(files) != 5 {
		t.Fatal("unexpected leftovers")
	}
}
