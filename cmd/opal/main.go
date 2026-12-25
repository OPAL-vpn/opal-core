// Command opal is where the program is assembled: adapters are created, handed
// to the application, and the application is handed to the port.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/OPAL-vpn/opal-core/internal/adapters/buildinfo"
	"github.com/OPAL-vpn/opal-core/internal/app"
	"github.com/OPAL-vpn/opal-core/internal/app/query"
	"github.com/OPAL-vpn/opal-core/internal/ports/cli"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	application := app.Application{
		Queries: app.Queries{
			Version: query.NewVersionHandler(buildinfo.New(version)),
		},
	}

	code := cli.Run(ctx, "opal", os.Args[1:], os.Stdout, os.Stderr, application)

	stop()
	os.Exit(code)
}
