//go:build gates

package gatetest

import (
	"encoding/json"
	"testing"
)

type archReport struct {
	Payload struct {
		ArchWarningsDeps []struct {
			FileRelativePath   string
			ResolvedImportName string
		}
		ArchWarningsNotMatched []struct {
			FileRelativePath string
		}
	}
}

// blankImport is a Go file that does nothing but import one package.
func blankImport(pkg, importPath string) string {
	return "package " + pkg + "\n\nimport _ \"" + importPath + "\"\n"
}

func TestArchCleanTree(t *testing.T) {
	dir := copyTree(t)

	out, code := runIn(t, dir, tool(t, "go-arch-lint"), "check", "--arch-file", ".go-arch-lint.yml")
	if code != 0 {
		t.Fatalf("the layer map rejects the repository as it is (code %d):\n%s", code, out)
	}
}

func TestArchGates(t *testing.T) {
	dir := copyTree(t)
	m := modulePath(t)
	leaf, cobra := m+"/internal/adapters/leaf", "github.com/spf13/cobra"

	plant(t, dir, map[string]string{
		"internal/adapters/leaf/leaf.go":     "package leaf\n",
		"internal/domain/a1/a1.go":           blankImport("a1", leaf),
		"internal/domain/a2/a2.go":           blankImport("a2", cobra),
		"internal/app/query/a3.go":           blankImport("query", leaf),
		"internal/app/query/a4.go":           blankImport("query", m+"/internal/app/command"),
		"internal/ports/cli/a5.go":           blankImport("cli", leaf),
		"internal/adapters/leaf2/a6.go":      blankImport("leaf2", m+"/internal/ports/cli"),
		"internal/adapters/leaf2/a8.go":      blankImport("leaf2", cobra),
		"internal/util/a9.go":                "package util\n",
		"internal/app/other/a10.go":          "package other\n",
		"pkg/x/a11.go":                       "package x\n",
		"internal/domain/ok1/ok1.go":         blankImport("ok1", m+"/internal/domain"),
		"internal/adapters/leaf/ok2_test.go": blankImport("leaf_test", leaf),
	})

	out, code := runIn(t, dir, tool(t, "go-arch-lint"), "check", "--arch-file", ".go-arch-lint.yml", "--json")
	if code == 0 {
		t.Fatal("the layer map accepts a tree full of violations")
	}

	var report archReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("parse the report: %v\n%s", err, out)
	}

	deps := map[string]bool{}
	for _, w := range report.Payload.ArchWarningsDeps {
		deps[w.FileRelativePath+" -> "+w.ResolvedImportName] = true
	}
	diffSets(t, "forbidden dependency", deps, map[string]bool{
		"/internal/domain/a1/a1.go -> " + leaf:                           true,
		"/internal/domain/a2/a2.go -> " + cobra:                          true,
		"/internal/app/query/a3.go -> " + leaf:                           true,
		"/internal/app/query/a4.go -> " + m + "/internal/app/command":    true,
		"/internal/ports/cli/a5.go -> " + leaf:                           true,
		"/internal/adapters/leaf2/a6.go -> " + m + "/internal/ports/cli": true,
		"/internal/adapters/leaf2/a8.go -> " + cobra:                     true,
	})

	stray := map[string]bool{}
	for _, w := range report.Payload.ArchWarningsNotMatched {
		stray[w.FileRelativePath] = true
	}
	diffSets(t, "file outside the layers", stray, map[string]bool{
		"/internal/util/a9.go":       true,
		"/internal/app/other/a10.go": true,
		"/pkg/x/a11.go":              true,
	})
}
