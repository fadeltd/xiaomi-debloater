package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// fakeShell writes a script that stands in for the user's login shell and
// prints body to stdout, whatever arguments it gets
func fakeShell(t *testing.T, body string) {
	t.Helper()
	dir := t.TempDir()
	shell := filepath.Join(dir, "shell")
	script := "#!/bin/sh\ncat <<'EOF'\n" + body + "\nEOF\n"
	if err := os.WriteFile(shell, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", shell)
}

func TestADBFromLoginShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("login shell lookup is not used on Windows")
	}

	adb := filepath.Join(t.TempDir(), "adb")
	if err := os.WriteFile(adb, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Run("path after profile output", func(t *testing.T) {
		fakeShell(t, "Welcome back!\n"+adb)
		got, err := adbFromLoginShell()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != adb {
			t.Errorf("got %q, want %q", got, adb)
		}
	})

	t.Run("no output", func(t *testing.T) {
		fakeShell(t, "")
		if got, err := adbFromLoginShell(); err == nil {
			t.Errorf("expected an error, got %q", got)
		}
	})

	t.Run("alias instead of path", func(t *testing.T) {
		fakeShell(t, "alias adb='/somewhere/adb'")
		if got, err := adbFromLoginShell(); err == nil {
			t.Errorf("expected an error, got %q", got)
		}
	})

	t.Run("path that does not exist", func(t *testing.T) {
		fakeShell(t, filepath.Join(t.TempDir(), "missing", "adb"))
		if got, err := adbFromLoginShell(); err == nil {
			t.Errorf("expected an error, got %q", got)
		}
	})
}
