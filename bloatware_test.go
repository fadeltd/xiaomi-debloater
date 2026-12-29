package main

import "testing"

// Regression test for #12: Device Lock Controller is not in bloatware.json and
// must not fall through to the default user/safe classification, because
// removing or disabling it bootloops HyperOS 3 devices.
func TestClassifyDeviceLockController(t *testing.T) {
	info := classifyPackage("com.google.android.devicelockcontroller")
	if info.Category != "system" || info.Risk != "danger" {
		t.Fatalf("got category %q risk %q, want system/danger", info.Category, info.Risk)
	}
}
