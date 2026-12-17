package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestBridge(t *testing.T) {
	for _, bad := range []string{"", "open", "init\x00key", "practice\x00secret", "shell\x00secret", strings.Repeat("s", 131073), "\xff"} {
		if _, err := bridge(strings.NewReader(bad)); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatal("invalid request accepted or reflected")
		}
	}
	if _, err := bridge(strings.NewReader("practice")); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if execute([]string{"open", "VALUE_NOT_TO_PRINT"}, &out, &stderr) != 1 || out.Len() != 0 || strings.Contains(stderr.String(), "VALUE_NOT_TO_PRINT") {
		t.Fatal("usage exposed command arguments")
	}
}
