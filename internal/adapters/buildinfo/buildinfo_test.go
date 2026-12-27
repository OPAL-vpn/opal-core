package buildinfo_test

import (
	"runtime"
	"testing"

	"github.com/OPAL-vpn/opal-core/internal/adapters/buildinfo"
)

// A test binary carries no version and no commit, so this pins the fallbacks.
// The real values are checked on a real build in tools/gatetest.
func TestBuildInfoWithoutRecordedVersion(t *testing.T) {
	got := buildinfo.New().BuildInfo()

	if got.Version != "dev" {
		t.Errorf("version: got %q, want %q", got.Version, "dev")
	}
	if got.GoVersion != runtime.Version() {
		t.Errorf("go version: got %q, want %q", got.GoVersion, runtime.Version())
	}
	if got.Commit == "" {
		t.Error("commit must never be empty")
	}
}
