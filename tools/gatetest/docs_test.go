package gatetest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// readDoc returns the text of a file given relative to the repository root.
func readDoc(t *testing.T, rel string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}

	return string(data)
}

func TestRequiredDocsExist(t *testing.T) {
	for _, rel := range []string{
		"README.md", "ARCHITECTURE.md", "CONTRIBUTING.md", "AGENTS.md", "CLAUDE.md",
		"SECURITY.md", "LICENSE", "docs/decisions/README.md",
	} {
		if _, err := os.Stat(filepath.Join(repoRoot(t), rel)); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
}

// One file holds the instructions for every agent; the other only points at it.
func TestClaudeFileImportsAgents(t *testing.T) {
	if got := readDoc(t, "CLAUDE.md"); got != "@AGENTS.md\n" {
		t.Fatalf("CLAUDE.md must be exactly %q, got %q", "@AGENTS.md\n", got)
	}
}

// These files act on the directory they lie in. Below the root they would work
// without being protected by the code owners file: instructions for agents,
// rules for what git ignores and what a diff shows, a module of its own.
func TestDirectoryFilesLiveInTheRoot(t *testing.T) {
	names := []string{"AGENTS.md", "CLAUDE.md", ".gitattributes", ".gitignore", "go.mod"}
	root := repoRoot(t)

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == ".git" || entry.Name() == ".bin" {
			return filepath.SkipDir
		}
		if slices.Contains(names, entry.Name()) && filepath.Dir(path) != root {
			t.Errorf("%s: this file may exist only in the root of the repository", path)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A long list of rules for agents means the rules were not turned into checks.
func TestAgentsFileIsShort(t *testing.T) {
	text := readDoc(t, "AGENTS.md")

	if lines := strings.Count(text, "\n"); lines > 60 {
		t.Errorf("AGENTS.md has %d lines, the limit is 60", lines)
	}
	if !strings.Contains(text, "make check") {
		t.Error("AGENTS.md must name the command that runs every check: make check")
	}
}

var recordName = regexp.MustCompile(`^(\d{4})-[a-z0-9]+(?:-[a-z0-9]+)*\.md$`)

func TestDecisionRecords(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join(repoRoot(t), "docs", "decisions"))
	if err != nil {
		t.Fatalf("list the decision records: %v", err)
	}

	next := 1
	for _, entry := range entries {
		name := entry.Name()
		if name == "README.md" {
			continue
		}

		m := recordName.FindStringSubmatch(name)
		if m == nil {
			t.Errorf("%s: want a name like 0001-short-title.md", name)
			continue
		}
		if want := fmt.Sprintf("%04d", next); m[1] != want {
			t.Errorf("%s: want number %s, records are numbered without gaps", name, want)
		}
		next++

		text := readDoc(t, filepath.Join("docs", "decisions", name))
		for _, part := range []string{
			"\nStatus: ", "\n## Context and Problem Statement\n", "\n## Considered Options\n",
			"\n## Decision Outcome\n", "\n### Consequences\n",
		} {
			if !strings.Contains(text, part) {
				t.Errorf("%s: missing %q", name, strings.TrimSpace(part))
			}
		}
	}

	if next == 1 {
		t.Error("no decision records found")
	}
}
