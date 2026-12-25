//go:build gates

package gatetest

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// copyTree copies every tracked and every new, not ignored file of the
// repository into a temporary directory and returns its path.
func copyTree(t *testing.T) string {
	t.Helper()

	root := repoRoot(t)
	list, code := runIn(t, root, "git", "ls-files", "-co", "--exclude-standard", "-z")
	if code != 0 {
		t.Fatalf("git ls-files failed with code %d", code)
	}

	dst := t.TempDir()
	for _, rel := range strings.Split(strings.TrimRight(list, "\x00"), "\x00") {
		copyFile(t, filepath.Join(root, rel), filepath.Join(dst, rel))
	}

	return dst
}

// copyFile copies one file with its mode. A file that is tracked but already
// deleted from the working tree is skipped.
func copyFile(t *testing.T, src, dst string) {
	t.Helper()

	info, err := os.Stat(src)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		t.Fatalf("stat %s: %v", src, err)
	}

	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read %s: %v", src, err)
	}

	writeFile(t, dst, string(data), info.Mode().Perm())
}

// writeFile writes content to path, creating parent directories.
func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create the directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// plant writes Go source files, given as path relative to dir -> content.
func plant(t *testing.T, dir string, files map[string]string) {
	t.Helper()

	for rel, content := range files {
		writeFile(t, filepath.Join(dir, rel), content, 0o644)
	}
}

// modulePath returns the module path declared in go.mod.
func modulePath(t *testing.T) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(repoRoot(t), "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}

	for _, line := range strings.Split(string(data), "\n") {
		if name, ok := strings.CutPrefix(line, "module "); ok {
			return strings.TrimSpace(name)
		}
	}

	t.Fatal("go.mod has no module line")

	return ""
}

// tool returns the path of a pinned tool installed by `make tools`.
func tool(t *testing.T, name string) string {
	t.Helper()

	path := filepath.Join(repoRoot(t), ".bin", name)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("%s is not installed, run `make tools`: %v", name, err)
	}

	return path
}

// runIn runs a program in dir and returns its standard output and exit code.
// Standard error goes to the test log.
func runIn(t *testing.T, dir, name string, args ...string) (string, int) {
	t.Helper()

	stdout, stderr, code := runEnv(t, dir, nil, name, args...)
	if stderr != "" {
		t.Logf("%s stderr:\n%s", filepath.Base(name), stderr)
	}

	return stdout, code
}

// runEnv runs a program in dir with extra environment variables and returns
// its standard output, standard error and exit code.
func runEnv(t *testing.T, dir string, env []string, name string, args ...string) (string, string, int) {
	t.Helper()

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(t.Context(), name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	var exit *exec.ExitError
	switch {
	case err == nil:
		return stdout.String(), stderr.String(), 0
	case errors.As(err, &exit):
		return stdout.String(), stderr.String(), exit.ExitCode()
	default:
		t.Fatalf("run %s: %v", name, err)

		return "", "", 0
	}
}

// diffSets reports what is missing from got and what is unexpected in it.
func diffSets(t *testing.T, what string, got, want map[string]bool) {
	t.Helper()

	for key := range want {
		if !got[key] {
			t.Errorf("%s: not caught: %s", what, key)
		}
	}
	for key := range got {
		if !want[key] {
			t.Errorf("%s: unexpected: %s", what, key)
		}
	}
}
