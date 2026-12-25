// Package gatetest tests the checks themselves: each test plants a violation
// in a copy of the repository and expects the tool to catch it. If a tool or
// its configuration stops working, these tests fail instead of the gate
// passing silently.
package gatetest

import (
	"path/filepath"
	"testing"
)

// repoRoot returns the repository root. Tests run in their package directory,
// two levels below it.
func repoRoot(t *testing.T) string {
	t.Helper()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve the repository root: %v", err)
	}

	return root
}
