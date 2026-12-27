// Package acceptance_test drives the program through its command-line port,
// in process, with fake adapters behind the application.
package acceptance_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/OPAL-vpn/opal-core/internal/app"
	"github.com/OPAL-vpn/opal-core/internal/app/query"
	"github.com/OPAL-vpn/opal-core/internal/ports/cli"
)

type result struct {
	stdout, stderr string
	code           int
}

type fakeBuildInfo query.BuildInfo

func (f fakeBuildInfo) BuildInfo() query.BuildInfo { return query.BuildInfo(f) }

// run builds the application with fake adapters and calls the program the way
// a user would: by name and arguments.
func run(t *testing.T, args ...string) result {
	t.Helper()

	application := app.Application{
		Queries: app.Queries{
			Version: query.NewVersionHandler(fakeBuildInfo{
				Version:   "1.2.3",
				Commit:    "abc1234",
				GoVersion: "go1.27.5",
			}),
		},
	}

	var stdout, stderr bytes.Buffer
	code := cli.Run(context.Background(), "opal", args, &stdout, &stderr, application)

	return result{stdout: stdout.String(), stderr: stderr.String(), code: code}
}
