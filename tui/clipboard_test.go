package tui

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// useFakePbcopy makes PATH hold nothing but script, so the real pbcopy cannot
// run and the user's clipboard stays as it is.
func useFakePbcopy(t *testing.T, script string) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("pbcopy is used on macOS only")
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "pbcopy"), []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
}

func TestPbcopyReceivesTheExactText(t *testing.T) {
	const text = "é\t\r\n\x00\xff"
	received := filepath.Join(t.TempDir(), "received")
	useFakePbcopy(t, "/bin/cat > '"+received+"'")

	if err := copyWithSystemClipboard(text); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(received); err != nil || string(got) != text {
		t.Errorf("pbcopy received %q, %v, want %q", got, err, text)
	}
}

func TestPbcopyFailureIsReported(t *testing.T) {
	useFakePbcopy(t, "exit 1")
	if err := copyWithSystemClipboard("x"); err == nil {
		t.Error("got no error")
	}
}
