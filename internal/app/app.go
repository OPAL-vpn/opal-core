// Package app is the application: the full list of what the program can do.
// Ports call it; adapters are handed to it when the program is assembled.
package app

import "github.com/OPAL-vpn/opal-core/internal/app/query"

// Application groups every use case of the program. The first use case that
// changes state brings a Commands group with it, next to Queries.
type Application struct {
	Queries Queries
}

// Queries are the use cases that only read.
type Queries struct {
	Version query.VersionHandler
}
