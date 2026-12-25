package buildinfo_test

import (
	"runtime"
	"testing"

	"github.com/OPAL-vpn/opal-core/internal/adapters/buildinfo"
)

func TestBuildInfo(t *testing.T) {
	got := buildinfo.New("1.2.3").BuildInfo()

	if got.Version != "1.2.3" {
		t.Errorf("version: got %q, want %q", got.Version, "1.2.3")
	}
	if got.GoVersion != runtime.Version() {
		t.Errorf("go version: got %q, want %q", got.GoVersion, runtime.Version())
	}
	if got.Commit == "" {
		t.Error("commit must never be empty")
	}
}
