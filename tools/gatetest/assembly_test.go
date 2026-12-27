package gatetest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// assemblyImports are the standard packages the assembly may use. It creates
// adapters and connects the layers; everything else is somebody else's job.
var assemblyImports = []string{"context", "os", "os/signal", "syscall"}

// assemblyProblems returns what a main.go holds besides the assembly itself.
// Anything declared next to main can run before it: init, but also the value
// of a package variable.
func assemblyProblems(t *testing.T, source, module string) []string {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), "main.go", source, 0)
	if err != nil {
		t.Fatalf("parse main.go: %v", err)
	}

	var problems []string
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(assemblyImports, path) && !strings.HasPrefix(path, module+"/internal/") {
			problems = append(problems, "imports "+path)
		}
	}
	for _, decl := range file.Decls {
		if extra := extraDeclaration(decl); extra != "" {
			problems = append(problems, "declares "+extra)
		}
	}

	return problems
}

// extraDeclaration names a declaration that is not an import, a constant or
// func main, and returns an empty string for those.
func extraDeclaration(decl ast.Decl) string {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Name.Name != "main" || d.Recv != nil {
			return "func " + d.Name.Name
		}
	case *ast.GenDecl:
		if d.Tok != token.IMPORT && d.Tok != token.CONST {
			return "a package-level " + d.Tok.String()
		}
	}

	return ""
}

// moduleLine returns the module path declared in go.mod.
func moduleLine(t *testing.T) string {
	t.Helper()

	first, _, _ := strings.Cut(readDoc(t, "go.mod"), "\n")
	module, ok := strings.CutPrefix(first, "module ")
	if !ok {
		t.Fatalf("go.mod must start with the module line, got %q", first)
	}

	return strings.TrimSpace(module)
}

func TestAssemblyHoldsOnlyMain(t *testing.T) {
	programs, err := filepath.Glob(filepath.Join(repoRoot(t), "cmd", "*", "main.go"))
	if err != nil || len(programs) == 0 {
		t.Fatalf("no program found under cmd/: %v", err)
	}

	for _, path := range programs {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, problem := range assemblyProblems(t, string(source), moduleLine(t)) {
			t.Errorf("%s: %s; an assembly is one func main that connects the layers", path, problem)
		}
	}
}

func TestAssemblyCheckCatchesExtras(t *testing.T) {
	const module = "example.com/acme/widget"

	clean := "package main\n\nimport (\n\t\"os\"\n\n\t\"" + module + "/internal/app\"\n)\n\nconst name = \"x\"\n\nfunc main() { os.Exit(app.Run(name)) }\n"
	if problems := assemblyProblems(t, clean, module); len(problems) != 0 {
		t.Errorf("a clean assembly is rejected: %v", problems)
	}

	for name, source := range map[string]string{
		"init":              "package main\n\nfunc init() {}\n\nfunc main() {}\n",
		"helper":            "package main\n\nfunc main() {}\n\nfunc helper() {}\n",
		"package variable":  "package main\n\nvar _ = func() int { return 0 }()\n\nfunc main() {}\n",
		"type":              "package main\n\ntype t struct{}\n\nfunc main() {}\n",
		"network":           "package main\n\nimport _ \"net/http\"\n\nfunc main() {}\n",
		"TLS":               "package main\n\nimport _ \"crypto/tls\"\n\nfunc main() {}\n",
		"another module":    "package main\n\nimport _ \"example.com/other/internal/x\"\n\nfunc main() {}\n",
		"project, not core": "package main\n\nimport _ \"" + module + "/tools/gatetest\"\n\nfunc main() {}\n",
	} {
		if len(assemblyProblems(t, source, module)) == 0 {
			t.Errorf("%s: not caught", name)
		}
	}
}
