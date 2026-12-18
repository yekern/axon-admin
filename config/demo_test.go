package config

import (
	"testing"
	"time"
)

func TestDemoHelpers(t *testing.T) {
	enabled := Demo{
		Enabled:       true,
		Username:      "demo",
		Password:      "Demo@123456",
		Protect:       true,
		ResetEnabled:  true,
		ResetInterval: "4h",
	}
	if !enabled.ProtectionEnabled() {
		t.Fatal("protection should be enabled")
	}
	if got := enabled.ResetEvery(); got != 4*time.Hour {
		t.Fatalf("ResetEvery=%v want 4h", got)
	}
	noProtect := enabled
	noProtect.Protect = false
	if noProtect.ProtectionEnabled() {
		t.Fatal("ProtectionEnabled should be false when protect=false")
	}
	disabled := enabled
	disabled.Enabled = false
	if disabled.ProtectionEnabled() || disabled.ResetEvery() != 0 {
		t.Fatal("disabled demo should not protect or schedule reset")
	}
	bad := enabled
	bad.ResetInterval = "not-a-duration"
	if got := bad.ResetEvery(); got != 0 {
		t.Fatalf("invalid interval ResetEvery=%v want 0", got)
	}
}
