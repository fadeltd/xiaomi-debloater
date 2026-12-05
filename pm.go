package main

import (
	"fmt"
	"regexp"
	"strings"
)

// pmFailureRe matches the reason pm prints when an action fails, e.g. "Failure [DELETE_FAILED_INTERNAL_ERROR]"
var pmFailureRe = regexp.MustCompile(`Failure \[([^\]]+)\]`)

// pmNotInstalled is the reason pm gives when the package is already uninstalled for user 0
const pmNotInstalled = "not installed for 0"

// pmError is a failed package-manager command and the reason the phone gave
type pmError struct {
	reason string
}

func (e *pmError) Error() string { return e.reason }

// pmAction runs a package-manager command on the device and returns pm's reason if it fails
func (a *App) pmAction(serial string, args ...string) error {
	stdout, stderr, err := a.runOutput(append([]string{"-s", serial, "shell"}, args...)...)
	return pmResult(stdout+"\n"+stderr, err)
}

// pmResult decides whether a pm command failed from its output, not only its exit code:
// pm prints its reason to stdout, and some ROMs print "Failure [...]" with exit code 0.
func pmResult(output string, runErr error) error {
	if m := pmFailureRe.FindStringSubmatch(output); m != nil {
		return &pmError{reason: m[1]}
	}

	// Exceptions come as a header line, the exception, then a stack trace; keep the exception
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if line = strings.TrimSpace(line); strings.Contains(line, "Exception:") {
			return &pmError{reason: line}
		}
	}
	for _, line := range lines {
		if line = strings.TrimSpace(line); strings.Contains(line, "Exception") {
			return &pmError{reason: line}
		}
	}

	if runErr != nil {
		if out := strings.TrimSpace(output); out != "" {
			return &pmError{reason: fmt.Sprintf("%s (%v)", out, runErr)}
		}
		return &pmError{reason: runErr.Error()}
	}
	return nil
}

// isNotInstalled reports whether err means the package was already uninstalled for user 0
func isNotInstalled(err error) bool {
	return err != nil && err.Error() == pmNotInstalled
}

// pmFailureMessage explains a failed package action in terms the user can act on
func pmFailureMessage(action string, err error) string {
	reason := err.Error()

	var hint string
	switch {
	case strings.Contains(reason, "DELETE_FAILED_INTERNAL_ERROR"):
		hint = "the phone refused to remove this package. MIUI and HyperOS protect some system apps from removal over adb"
	case strings.Contains(reason, "DELETE_FAILED_DEVICE_POLICY_MANAGER"):
		hint = `this app is a device admin. Turn off its admin access in Settings (search for "device admin") and try again`
	case strings.Contains(reason, "DELETE_FAILED_USER_RESTRICTED"):
		hint = "a restriction on this phone blocks uninstalling apps"
	case strings.Contains(reason, "DELETE_FAILED_OWNER_BLOCKED"):
		hint = "the phone's device owner blocks uninstalling this app"
	case strings.Contains(reason, "SecurityException") && action == "Disable":
		hint = "this OS blocks disabling system apps, use Uninstall instead"
	case strings.Contains(reason, "SecurityException"):
		hint = `the phone denied permission. On Xiaomi phones, turning on "USB debugging (Security settings)" in Developer options may help`
	}

	if hint == "" {
		return fmt.Sprintf("%s failed: %s", action, reason)
	}
	return fmt.Sprintf("%s failed: %s (%s)", action, hint, reason)
}
