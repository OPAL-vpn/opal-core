//go:build gates

package gatetest

import (
	"path/filepath"
	"strings"
	"testing"
)

// The version comes from the tag: nobody has to remember to pass a flag or to
// edit a constant.
func TestBuildTakesTheVersionFromTheTag(t *testing.T) {
	dir, bin := copyTree(t), filepath.Join(t.TempDir(), "program")
	git(t, dir, "init", "-q", "-b", "master")
	git(t, dir, "config", "user.name", "Test")
	git(t, dir, "config", "user.email", noreply)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "chore: start")
	git(t, dir, "tag", "v1.2.3")

	programs, err := filepath.Glob(filepath.Join(dir, "cmd", "*"))
	if err != nil || len(programs) == 0 {
		t.Fatalf("no program under cmd/: %v", err)
	}
	if out, stderr, code := runEnv(t, dir, nil, "go", "build", "-o", bin, programs[0]); code != 0 {
		t.Fatalf("build: %s%s", out, stderr)
	}

	out, code := runIn(t, dir, bin, "version")
	if code != 0 || !strings.Contains(out, " v1.2.3 (commit ") || strings.Contains(out, "unknown") {
		t.Errorf("want the version from the tag and a commit, got code %d: %q", code, out)
	}
}
