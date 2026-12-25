// Package buildinfo reads what the Go toolchain recorded about this build.
package buildinfo

import (
	"runtime"
	"runtime/debug"

	"github.com/OPAL-vpn/opal-core/internal/app/query"
)

const (
	unknownCommit = "unknown"
	shortHashLen  = 7
)

// Reader reports the version given at build time and the commit and Go
// version recorded in the binary.
type Reader struct {
	version string
}

// New returns a Reader for the given version string.
func New(version string) Reader {
	return Reader{version: version}
}

// BuildInfo implements query.BuildInfoReader.
func (r Reader) BuildInfo() query.BuildInfo {
	return query.BuildInfo{
		Version:   r.version,
		Commit:    commit(),
		GoVersion: runtime.Version(),
	}
}

func commit() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return unknownCommit
	}

	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" && len(setting.Value) >= shortHashLen {
			return setting.Value[:shortHashLen]
		}
	}

	return unknownCommit
}
