// Package cli is the command-line port: it turns arguments into calls to the
// application and results into text and an exit code. All user-facing text of
// the program lives here.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/OPAL-vpn/opal-core/internal/app"
)

// Exit codes of the program.
const (
	ExitOK      = 0
	ExitFailure = 1
	ExitUsage   = 2
)

// failure marks an error returned by a use case, as opposed to a mistake in
// the arguments.
type failure struct{ err error }

func (f failure) Error() string { return f.err.Error() }
func (f failure) Unwrap() error { return f.err }

// Run executes the program called name with the given arguments and returns
// its exit code. It writes only to stdout and stderr.
func Run(ctx context.Context, name string, args []string, stdout, stderr io.Writer, a app.Application) int {
	root := newRoot(name, a)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	err := root.ExecuteContext(ctx)
	if err == nil {
		return ExitOK
	}

	_, _ = fmt.Fprintf(stderr, "error: %v\n", err)

	var f failure
	if errors.As(err, &f) {
		return ExitFailure
	}

	return ExitUsage
}

func newRoot(name string, a app.Application) *cobra.Command {
	root := &cobra.Command{
		Use:           name,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(newVersion(name, a), newCompletions())

	return root
}
