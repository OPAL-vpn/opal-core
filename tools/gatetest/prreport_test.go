//go:build gates

package gatetest

import (
	"path/filepath"
	"strings"
	"testing"
)

// reportRepo creates a repository with the report script, the code owners
// file and one commit on master, then switches to a new branch.
func reportRepo(t *testing.T) string {
	t.Helper()

	root, dir := repoRoot(t), t.TempDir()
	copyFile(t, filepath.Join(root, "scripts", "pr-report.sh"), filepath.Join(dir, "scripts", "pr-report.sh"))
	copyFile(t, filepath.Join(root, ".github", "CODEOWNERS"), filepath.Join(dir, ".github", "CODEOWNERS"))
	plant(t, dir, map[string]string{
		".github/workflows/ci.yml": "name: ci\n",
		"go.sum":                   "a v1 h1:x\n",

		"internal/domain/old_test.go": "package domain\n\nfunc TestOld(t *testing.T) {}\n",
	})

	git(t, dir, "init", "-q", "-b", "master")
	git(t, dir, "config", "user.name", "Test")
	git(t, dir, "config", "user.email", noreply)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "chore: start")
	git(t, dir, "switch", "-q", "-c", "feature")

	return dir
}

func TestPRReport(t *testing.T) {
	cases := []struct {
		name    string
		files   map[string]string              // written before the commit
		prepare func(t *testing.T, dir string) // or a change made with git
		script  string                         // default: scripts/pr-report.sh
		base    string                         // default: master
		want    []string
		wantNot string
	}{
		{
			name: "small change names its layers and protected paths",
			files: map[string]string{
				"internal/domain/x.go":     "package domain\n\nconst X = 1\n",
				".github/workflows/ci.yml": "name: ci\non: push\n",
			},
			want:    []string{"Changed lines: 4\n", "Layers touched: domain, other\n", "Protected paths touched: /.github/\n"},
			wantNot: "::warning::",
		},
		{
			name:  "large change warns",
			files: map[string]string{"internal/app/big.go": strings.Repeat("// line\n", 501)},
			want:  []string{"::warning::This change is 501 lines; consider a stack of pull requests.\n"},
		},
		{
			name:  "go.sum does not count",
			files: map[string]string{"go.sum": "a v1 h1:x\nb v1 h1:y\n"},
			want:  []string{"Changed lines: 0\n", "Protected paths touched: /go.sum\n"},
		},
		{
			name:  "nothing protected touched",
			files: map[string]string{"internal/ports/cli/x_test.go": "package cli\n", "docs/x.md": "x\n"},
			want:  []string{"Layers touched: tests, docs\n", "Protected paths touched: none\n"},
		},
		{
			name: "removing a path from the code owners file does not hide it",
			files: map[string]string{
				".github/CODEOWNERS":       "# nothing is protected any more\n",
				".github/workflows/ci.yml": "name: other\n",
			},
			want: []string{"Protected paths touched: /.github/\n"},
		},
		{
			name: "moving a protected file away is still reported",
			prepare: func(t *testing.T, dir string) {
				t.Helper()
				git(t, dir, "mv", "scripts/pr-report.sh", "moved.sh")
			},
			script: "moved.sh",
			want:   []string{"Protected paths touched: /scripts/\n"},
		},
		{
			name:  "a name outside ASCII does not hide a file",
			files: map[string]string{"scripts/h\u00e9llo.sh": "echo\n"},
			want:  []string{"Protected paths touched: /scripts/\n"},
		},
		{
			name:  "added linter suppressions are counted",
			files: map[string]string{"internal/adapters/x/x.go": "package x\n\n//nolint:gosec // reason\nfunc X() {}\n"},
			want:  []string{"Linter suppressions added: 1\n"},
		},
		{
			name: "an attributes file does not hide a change",
			files: map[string]string{
				".gitattributes":           "*.go -diff\n",
				"internal/adapters/x/x.go": "package x\n\n//nolint:gosec // reason\nfunc X() {}\n",
			},
			want: []string{"Changed lines: 5\n", "Protected paths touched: /.gitattributes\n", "Linter suppressions added: 1\n"},
		},
		{
			name:  "removed tests are counted",
			files: map[string]string{"internal/domain/old_test.go": "package domain\n"},
			want:  []string{"Tests removed or renamed: 1\n"},
		},
		{
			name:  "instructions for agents are protected",
			files: map[string]string{"AGENTS.md": "x\n", "docs/decisions/0001-x.md": "x\n"},
			want:  []string{"Protected paths touched: /AGENTS.md, /docs/decisions/\n"},
		},
		{
			name: "an unknown base does not fail the build",
			base: "no-such-ref",
			want: []string{"unavailable"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := reportRepo(t)
			plant(t, dir, c.files)
			if c.prepare != nil {
				c.prepare(t, dir)
			}
			git(t, dir, "add", "-A")
			git(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: change")

			script, base := "scripts/pr-report.sh", "master"
			if c.script != "" {
				script = c.script
			}
			if c.base != "" {
				base = c.base
			}

			out, stderr, code := runEnv(t, dir, gitEnv, filepath.Join(dir, script), base)
			if code != 0 {
				t.Fatalf("the report must never fail the build, got code %d: %s", code, stderr)
			}
			for _, want := range c.want {
				if !strings.Contains(out, want) {
					t.Errorf("want %q in the report:\n%s", want, out)
				}
			}
			if c.wantNot != "" && strings.Contains(out, c.wantNot) {
				t.Errorf("%q must not be in the report:\n%s", c.wantNot, out)
			}
		})
	}
}
