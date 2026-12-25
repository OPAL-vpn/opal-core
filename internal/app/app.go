// Package app is the application: the full list of what the program can do.
// Ports call it; adapters are handed to it when the program is assembled.
package app

import "github.com/OPAL-vpn/opal-core/internal/app/query"

// Application groups every use case of the program.
type Application struct {
	Commands Commands
	Queries  Queries
}

// Commands are the use cases that change state.
type Commands struct{}

// Queries are the use cases that only read.
type Queries struct {
	Version query.VersionHandler
}
