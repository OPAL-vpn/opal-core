// Package query holds the use cases that read state and change nothing.
package query

import "context"

// BuildInfo says which build of the program is running.
type BuildInfo struct {
	Version   string
	Commit    string
	GoVersion string
}

// BuildInfoReader is what the version query needs from the outside world.
type BuildInfoReader interface {
	BuildInfo() BuildInfo
}

// VersionHandler answers the question "which build is this?".
type VersionHandler struct {
	reader BuildInfoReader
}

// NewVersionHandler panics on a nil reader: a handler without its dependency
// is a wiring mistake, and it must surface when the program starts.
func NewVersionHandler(reader BuildInfoReader) VersionHandler {
	if reader == nil {
		panic("query: nil BuildInfoReader")
	}

	return VersionHandler{reader: reader}
}

// Handle returns the build information.
func (h VersionHandler) Handle(_ context.Context) (BuildInfo, error) {
	return h.reader.BuildInfo(), nil
}
