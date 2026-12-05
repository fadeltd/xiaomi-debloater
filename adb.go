package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// findADB locates the adb binary in common locations
func findADB() (string, error) {
	home, _ := os.UserHomeDir()

	// Candidates in order of preference; system PATH first on every OS
	candidates := []string{"adb"}
	switch runtime.GOOS {
	case "darwin":
		candidates = append(candidates,
			"/opt/homebrew/bin/adb", // Homebrew (Apple Silicon)
			"/usr/local/bin/adb",    // Homebrew (Intel)
			"/opt/local/bin/adb",    // MacPorts
			filepath.Join(home, "Library/Android/sdk/platform-tools/adb"),
			"/usr/local/share/android-commandlinetools/platform-tools/adb",
		)
	case "windows":
		candidates = append(candidates,
			filepath.Join(os.Getenv("LOCALAPPDATA"), `Android\Sdk\platform-tools\adb.exe`),
			filepath.Join(home, `scoop\apps\adb\current\platform-tools\adb.exe`),
			`C:\platform-tools\adb.exe`,
		)
	case "linux":
		candidates = append(candidates,
			filepath.Join(home, "Android/Sdk/platform-tools/adb"),
			"/usr/bin/adb",
			"/usr/local/bin/adb",
		)
	}

	for _, path := range candidates {
		if resolved, err := exec.LookPath(path); err == nil {
			return resolved, nil
		}
	}

	// Apps opened from Finder or a desktop launcher don't get the PATH set in
	// the user's shell profile, so ask their login shell as a last resort
	if runtime.GOOS != "windows" {
		if path, err := adbFromLoginShell(); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("adb not found; %s", adbInstallHint())
}

// adbFromLoginShell asks the user's login shell where adb is
func adbFromLoginShell() (string, error) {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
		if runtime.GOOS == "darwin" {
			shell = "/bin/zsh"
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, shell, "-l", "-c", "command -v adb").Output()
	if err != nil {
		return "", err
	}

	// Profile scripts may print other text first; the path is the last line
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	path := strings.TrimSpace(lines[len(lines)-1])
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("login shell did not return a path to adb: %q", path)
	}
	return exec.LookPath(path)
}

// adbInstallHint returns the usual way to install adb on the current OS
func adbInstallHint() string {
	switch runtime.GOOS {
	case "darwin":
		return "install via: brew install android-platform-tools (or sudo port install android-platform-tools)"
	case "windows":
		return "install via: winget install Google.PlatformTools (or add platform-tools to PATH)"
	default:
		return "install via your package manager, e.g.: sudo apt install adb"
	}
}

// runOutput executes an adb command and returns its stdout and stderr, even when it fails
func (a *App) runOutput(args ...string) (stdout, stderr string, err error) {
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, a.adbPath, args...)
	hideConsole(cmd)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err = cmd.Run()
	return strings.TrimSpace(outBuf.String()), strings.TrimSpace(errBuf.String()), err
}

// run executes an adb command and returns stdout
func (a *App) run(args ...string) (string, error) {
	stdout, stderr, err := a.runOutput(args...)
	if err != nil {
		if stderr != "" {
			return "", fmt.Errorf("adb %v failed: %w (stderr: %s)", args, err, stderr)
		}
		return "", fmt.Errorf("adb %v failed: %w", args, err)
	}
	return stdout, nil
}
