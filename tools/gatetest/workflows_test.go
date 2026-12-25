package gatetest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// ciFiles returns the text of every workflow and local action, by path
// relative to .github.
func ciFiles(t *testing.T) map[string]string {
	t.Helper()

	base := filepath.Join(repoRoot(t), ".github")
	texts := map[string]string{}

	err := filepath.WalkDir(base, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if ext := filepath.Ext(path); ext != ".yml" && ext != ".yaml" {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(base, path)
		texts[rel] = string(data)

		return err
	})
	if err != nil {
		t.Fatalf("read the CI files: %v", err)
	}
	if len(texts) == 0 {
		t.Fatal("no workflow files found")
	}

	return texts
}

var (
	usesRef   = regexp.MustCompile(`uses["']?\s*:\s*["']?([^\s"'},#]+)`)
	pinnedRef = regexp.MustCompile(`^[^@\s]+@[0-9a-f]{40}$`)
	permsLine = regexp.MustCompile(`(?m)^([ \t]*)["']?permissions["']?[ \t]*:(.*)$`)
)

// ciProblems returns what is wrong with one workflow or action file.
func ciProblems(text string) []string {
	var problems []string

	// A tag can be moved to other code; a commit hash cannot.
	for _, m := range usesRef.FindAllStringSubmatch(text, -1) {
		if ref := m[1]; !pinnedRef.MatchString(ref) && !strings.HasPrefix(ref, "./") {
			problems = append(problems, "action not pinned by a full commit hash: "+ref)
		}
	}

	// The token can read the code and nothing else, for every job.
	blocks := permsLine.FindAllStringSubmatch(text, -1)
	switch {
	case len(blocks) != 1:
		problems = append(problems, "want exactly one permissions block, at the top level")
	case blocks[0][1] != "" || strings.TrimSpace(blocks[0][2]) != "":
		problems = append(problems, "permissions must be a top-level block, not a job-level or inline one")
	case !strings.Contains(text, "\npermissions:\n  contents: read\n\n"):
		problems = append(problems, "permissions must grant only `contents: read`")
	}

	// pull_request_target runs with secrets on code from a fork; a self-hosted
	// runner would execute a stranger's pull request on our machine.
	for _, word := range []string{"pull_request_target", "self-hosted", "workflow_run"} {
		if strings.Contains(text, word) {
			problems = append(problems, "must not use "+word)
		}
	}

	return problems
}

func TestCIFilesAreSafe(t *testing.T) {
	for name, text := range ciFiles(t) {
		for _, problem := range ciProblems(text) {
			t.Errorf("%s: %s", name, problem)
		}
	}
}

func TestCIChecksCatchUnsafeFiles(t *testing.T) {
	const safe = "name: ci\n\npermissions:\n  contents: read\n\njobs:\n  check:\n    steps:\n"
	pinned := "actions/checkout@" + strings.Repeat("a", 40)

	if problems := ciProblems(safe + "      - uses: " + pinned + " # v1\n      - uses: ./.github/actions/x\n"); len(problems) != 0 {
		t.Errorf("a safe file is rejected: %v", problems)
	}

	unsafe := map[string]string{
		"tag instead of a hash":      safe + "      - uses: actions/checkout@v4\n",
		"flow-style step with a tag": safe + "      - {uses: actions/cache@v4}\n",
		"quoted key with a tag":      safe + "      - \"uses\": actions/cache@v4\n",
		"job-level permissions":      safe + "    permissions:\n      contents: write\n",
		"inline permissions":         "name: ci\npermissions: write-all\n",
		"wider permissions":          "name: ci\n\npermissions:\n  contents: read\n  packages: write\n\n",
		"no permissions":             "name: ci\n",
		"pull_request_target":        safe + "on: pull_request_target\n",
		"self-hosted runner":         safe + "    runs-on: self-hosted\n",
	}
	for name, text := range unsafe {
		if len(ciProblems(text)) == 0 {
			t.Errorf("%s: not caught", name)
		}
	}
}
