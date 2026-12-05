package main

import (
	"errors"
	"strings"
	"testing"
)

func TestPMResult(t *testing.T) {
	exit1 := errors.New("exit status 1")
	tests := []struct {
		name       string
		output     string
		runErr     error
		wantReason string // empty means success
	}{
		{"uninstall success", "Success", nil, ""},
		{"disable success", "Package com.miui.analytics new state: disabled-user", nil, ""},
		{"restore success", "Package com.miui.analytics installed for user: 0", nil, ""},
		{"failure code with exit 1", "Failure [DELETE_FAILED_INTERNAL_ERROR]\n", exit1, "DELETE_FAILED_INTERNAL_ERROR"},
		{"failure code with exit 0", "Failure [DELETE_FAILED_INTERNAL_ERROR]", nil, "DELETE_FAILED_INTERNAL_ERROR"},
		{"not installed", "Failure [not installed for 0]", exit1, "not installed for 0"},
		{
			"exception with stack trace",
			"Exception occurred while executing 'disable-user':\n" +
				"java.lang.SecurityException: Shell cannot change component state for com.miui.securitycenter to 3\n" +
				"\tat com.android.server.pm.PackageManagerService.setEnabledSettings(PackageManagerService.java:4021)",
			exit1,
			"java.lang.SecurityException: Shell cannot change component state for com.miui.securitycenter to 3",
		},
		{
			"restore of unknown package",
			"android.content.pm.PackageManager$NameNotFoundException: Package com.example.gone doesn't exist",
			exit1,
			"android.content.pm.PackageManager$NameNotFoundException: Package com.example.gone doesn't exist",
		},
		{"adb error on stderr", "\nerror: device 'abc123' not found", exit1, "error: device 'abc123' not found (exit status 1)"},
		{"no output at all", "", exit1, "exit status 1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := pmResult(tt.output, tt.runErr)
			if tt.wantReason == "" {
				if err != nil {
					t.Fatalf("pmResult() = %q, want success", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("pmResult() = success, want %q", tt.wantReason)
			}
			if err.Error() != tt.wantReason {
				t.Errorf("pmResult() = %q, want %q", err, tt.wantReason)
			}
		})
	}
}

func TestPMFailureMessage(t *testing.T) {
	tests := []struct {
		action, reason string
		want           []string // substrings the message must contain
	}{
		{"Uninstall", "DELETE_FAILED_INTERNAL_ERROR", []string{"Uninstall failed:", "protect", "DELETE_FAILED_INTERNAL_ERROR"}},
		{"Uninstall", "DELETE_FAILED_DEVICE_POLICY_MANAGER", []string{"device admin", "DELETE_FAILED_DEVICE_POLICY_MANAGER"}},
		{"Uninstall", "DELETE_FAILED_USER_RESTRICTED", []string{"restriction", "DELETE_FAILED_USER_RESTRICTED"}},
		{"Disable", "java.lang.SecurityException: Shell cannot change component state", []string{"Disable failed:", "use Uninstall instead", "SecurityException"}},
		{"Uninstall", "java.lang.SecurityException: Permission denied", []string{"USB debugging (Security settings)", "SecurityException"}},
		{"Restore", "exit status 1", []string{"Restore failed: exit status 1"}},
	}

	for _, tt := range tests {
		t.Run(tt.action+" "+tt.reason, func(t *testing.T) {
			got := pmFailureMessage(tt.action, &pmError{reason: tt.reason})
			for _, s := range tt.want {
				if !strings.Contains(got, s) {
					t.Errorf("pmFailureMessage() = %q, want it to contain %q", got, s)
				}
			}
		})
	}
}
