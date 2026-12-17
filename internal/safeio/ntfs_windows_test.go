package safeio

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStaging(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "new")
	p, err := Stage(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Abort()
	if !ownerOK(p.h, true) {
		t.Fatal("broad staging ACL")
	}
	if _, err = p.Write([]byte("sensitive")); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(dst); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("published before commit")
	}
	if err = os.Rename(dir, dir+"-moved"); err == nil {
		t.Fatal("directory not pinned")
	}
	if err = p.Abort(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatal("staging leak")
	}
}

func TestLateCollision(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "out")
	p, err := Stage(dst)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.Write([]byte("new")); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(dst, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(p.Commit(), ErrPublish) {
		t.Fatal("late collision")
	}
	b, err := os.ReadFile(dst)
	if err != nil || string(b) != "keep" {
		t.Fatal("replaced")
	}
}

func TestFailedFlush(t *testing.T) {
	dir := t.TempDir()
	p, err := Stage(filepath.Join(dir, "out"))
	if err != nil {
		t.Fatal(err)
	}
	if err = p.file.Close(); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(p.Commit(), ErrWrite) {
		t.Fatal("closed writer accepted")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatal("left output")
	}
}

func TestRejectTargets(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data")
	if os.WriteFile(path, []byte("test"), 0600) != nil {
		t.Fatal("fixture")
	}
	if f, e := Open(path, true); e == nil {
		f.Close()
		t.Fatal("accepted inherited ACL")
	}
	if os.Link(path, filepath.Join(dir, "other")) != nil {
		t.Fatal("hardlink fixture")
	}
	if f, e := Open(path, false); e == nil {
		f.Close()
		t.Fatal("accepted hardlink")
	}
	for i, name := range []string{path, strings.ToUpper(path), dir, path + ":stream", path + ".", path + " ", filepath.Join(dir, "CON.txt"), dir + "\\..\\escape", "\\\\server\\share\\test", "\\\\?\\C:\\test", "X:relative", dir + "\\a\u202eb"} {
		if p, e := Stage(name); e == nil {
			p.Abort()
			t.Errorf("accepted unsupported target %d", i)
		}
	}
	if f, e := Open(dir, false); e == nil {
		f.Close()
		t.Fatal("accepted directory")
	}
}
