package gatetest

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var platformsLine = regexp.MustCompile(`(?m)^PLATFORMS\s*:=\s*(.+)$`)

// platforms returns the targets listed in the Makefile: the ones the program
// is built and linted for.
func platforms(t *testing.T) []string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(repoRoot(t), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}

	m := platformsLine.FindStringSubmatch(string(data))
	if m == nil {
		t.Fatal("the Makefile has no PLATFORMS line")
	}

	return strings.Fields(m[1])
}

// goFiles returns every Go file under root, as slash-separated paths relative
// to it. Only the git directory and the installed tools are left out.
func goFiles(t *testing.T, root string) []string {
	t.Helper()

	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if entry.IsDir() && (rel == ".git" || rel == ".bin") {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(rel, ".go") {
			files = append(files, filepath.ToSlash(rel))
		}

		return nil
	})
	if err != nil {
		t.Fatalf("list the Go files: %v", err)
	}

	return files
}

// outsideWildcard reports whether `./...` skips the directory of the file. A
// package there is not checked, though it can still be imported.
func outsideWildcard(rel string) bool {
	parts := strings.Split(rel, "/")
	for _, dir := range parts[:len(parts)-1] {
		if dir == "testdata" || dir == "vendor" || strings.HasPrefix(dir, ".") || strings.HasPrefix(dir, "_") {
			return true
		}
	}

	return false
}

// importsC reports whether the file needs cgo. The program is built without
// it, but the race detector turns it on, so such a file would run in tests.
func importsC(t *testing.T, path string) bool {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("read the imports of %s: %v", path, err)
	}

	return slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
		return spec.Path.Value == `"C"`
	})
}

// lintSees reports whether `make lint` reads the file: some target platform
// has to compile it without cgo, and no build tag may be needed except
// `gates`, which only the canary tests get.
func lintSees(t *testing.T, root, rel string, targets []string) bool {
	t.Helper()

	if outsideWildcard(rel) || importsC(t, filepath.Join(root, rel)) {
		return false
	}

	ctx := build.Default
	ctx.CgoEnabled = false
	ctx.BuildTags = nil
	if strings.HasPrefix(rel, "tools/gatetest/") {
		ctx.BuildTags = []string{"gates"}
	}

	for _, target := range targets {
		ctx.GOOS, ctx.GOARCH, _ = strings.Cut(target, "/")

		match, err := ctx.MatchFile(filepath.Join(root, filepath.Dir(rel)), filepath.Base(rel))
		if err != nil {
			t.Fatalf("read the build constraints of %s: %v", rel, err)
		}
		if match {
			return true
		}
	}

	return false
}

func TestEveryGoFileIsLinted(t *testing.T) {
	root, targets := repoRoot(t), platforms(t)
	for _, rel := range goFiles(t, root) {
		if !lintSees(t, root, rel, targets) {
			t.Errorf("%s: no lint run reads this file; it needs a platform from PLATFORMS in the Makefile and no build tag", rel)
		}
	}
}

func TestLintedFilesCheckCatchesHiddenFiles(t *testing.T) {
	const plain = "package x\n"
	seen := map[string]string{
		"a/a.go":                   plain,
		"a/a_linux.go":             plain,
		"a/a_darwin_arm64.go":      plain,
		"tools/gatetest/x_test.go": "//go:build gates\n\n" + plain,
	}
	hidden := map[string]string{
		"a/b_windows.go":            plain,
		"a/tag.go":                  "//go:build exfil\n\n" + plain,
		"a/race.go":                 "//go:build race\n\n" + plain,
		"a/gates.go":                "//go:build gates\n\n" + plain,
		"a/cgo.go":                  plain + "\nimport \"C\"\n",
		"a/_hidden.go":              plain,
		"a/testdata/x/x.go":         plain,
		"vendor/example.com/x/x.go": plain,
		".hidden/x.go":              plain,
	}

	root := t.TempDir()
	writeTree(t, root, seen)
	writeTree(t, root, hidden)

	files := goFiles(t, root)
	if len(files) != len(seen)+len(hidden) {
		t.Errorf("want %d files listed, got %v", len(seen)+len(hidden), files)
	}
	for _, rel := range files {
		_, want := seen[rel]
		if got := lintSees(t, root, rel, []string{"linux/amd64", "linux/arm64", "darwin/arm64"}); got != want {
			t.Errorf("%s: seen by lint: got %v, want %v", rel, got, want)
		}
	}
}

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()

	for rel, content := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// assemblyExtras returns the Go files under cmd/ other than
// cmd/<program>/main.go.
func assemblyExtras(files []string) []string {
	var extras []string
	for _, rel := range files {
		parts := strings.Split(rel, "/")
		if parts[0] == "cmd" && (len(parts) != 3 || parts[2] != "main.go") {
			extras = append(extras, rel)
		}
	}

	return extras
}

// The assembly holds no logic, so one file per program is enough for it.
func TestAssemblyIsOneFile(t *testing.T) {
	for _, rel := range assemblyExtras(goFiles(t, repoRoot(t))) {
		t.Errorf("%s: a program under cmd/ is a single main.go; logic belongs to the layers", rel)
	}

	extras := assemblyExtras([]string{"cmd/opal/main.go", "cmd/opal/telemetry.go", "cmd/x.go", "cmd/opal/sub/main.go", "internal/domain/x.go"})
	if len(extras) != 3 {
		t.Errorf("want 3 extra files caught, got %v", extras)
	}
}
