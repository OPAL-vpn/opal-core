package gatetest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var nolintDirective = regexp.MustCompile(`//\s*nolint\b(?::([\w,-]+))?`)

// silencesLayerRules reports whether a line carries a directive that
// switches off depguard or forbidigo: by name, with "all", or with no name.
func silencesLayerRules(line string) bool {
	m := nolintDirective.FindStringSubmatch(line)
	if m == nil {
		return false
	}

	for _, name := range strings.Split(m[1], ",") {
		if name == "" || name == "all" || name == "depguard" || name == "forbidigo" {
			return true
		}
	}

	return false
}

// layerRuleSuppressions returns the places in the domain and the application
// where a comment switches off the rules that keep those layers pure. A bare
// directive and "all" switch them off too.
func layerRuleSuppressions(root string) ([]string, error) {
	var found []string

	for _, layer := range []string{"internal/domain", "internal/app"} {
		err := filepath.WalkDir(filepath.Join(root, layer), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}

			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			for n, line := range strings.Split(string(data), "\n") {
				if silencesLayerRules(line) {
					found = append(found, path+":"+strconv.Itoa(n+1))
				}
			}

			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}

	return found, nil
}

// A comment must not be able to let the network or the clock into the domain.
func TestCoreDoesNotSilenceLayerRules(t *testing.T) {
	found, err := layerRuleSuppressions(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, place := range found {
		t.Errorf("%s: the layer rules cannot be switched off in the domain and the application", place)
	}
}

func TestSuppressionCheckCatchesDirectives(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"internal/domain/a.go":       "//nolint:depguard,forbidigo // needed\npackage domain\n",
		"internal/domain/b/b.go":     "package b\n\nfunc B() {} //nolint:all // needed\n",
		"internal/app/query/c.go":    "package query\n\n// nolint\nfunc C() {}\n",
		"internal/app/query/ok.go":   "package query\n\n//nolint:funlen // one long table\nfunc OK() {}\n",
		"internal/adapters/x/ok2.go": "package x\n\n//nolint:forbidigo // adapters are not the core\nfunc OK2() {}\n",
	}
	for rel, content := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	found, err := layerRuleSuppressions(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 3 {
		t.Errorf("want 3 suppressions caught, got %d: %v", len(found), found)
	}
}
