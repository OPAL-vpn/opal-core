package gatetest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A second config file, or an ignore file, would quietly replace or relax the
// protected one. A workspace file would replace dependencies past go.mod.
func TestNoShadowConfigs(t *testing.T) {
	for _, name := range []string{".golangci.yaml", ".golangci.toml", ".golangci.json", ".gitleaksignore", "go.work"} {
		if _, err := os.Stat(filepath.Join(repoRoot(t), name)); err == nil {
			t.Errorf("%s must not exist: it changes what gets checked or built from outside the protected files", name)
		}
	}
}

var ownerPattern = regexp.MustCompile(`^/[A-Za-z0-9._/-]+$`)

// The change report understands a directory (/dir/) or a file (/file). A glob
// in the code owners file would be protected by GitHub but invisible to it.
func TestCodeOwnersPatternsArePlainPaths(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "CODEOWNERS"))
	if err != nil {
		t.Fatal(err)
	}

	rules := 0
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		rules++
		if !ownerPattern.MatchString(fields[0]) {
			t.Errorf("%s: want a plain path starting with /, without globs", fields[0])
		}
	}
	if rules == 0 {
		t.Error("the code owners file protects nothing")
	}
}
