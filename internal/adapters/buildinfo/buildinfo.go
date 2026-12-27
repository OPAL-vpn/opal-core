// Package buildinfo reads what the Go toolchain recorded about this build.
package buildinfo

import (
	"runtime"
	"runtime/debug"

	"github.com/OPAL-vpn/opal-core/internal/app/query"
)

const (
	unknownVersion = "dev"
	unknownCommit  = "unknown"
	shortHashLen   = 7
)

// Reader reports the version, the commit and the Go version recorded in the
// binary. The toolchain takes the version from the git tag, both for a build
// in the repository and for `go install <module>@<version>`, so the version
// is written down in one place: the tag.
type Reader struct{}

// New returns a Reader.
func New() Reader {
	return Reader{}
}

// BuildInfo implements query.BuildInfoReader.
func (Reader) BuildInfo() query.BuildInfo {
	result := query.BuildInfo{
		Version:   unknownVersion,
		Commit:    unknownCommit,
		GoVersion: runtime.Version(),
	}

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return result
	}

	// `go run` and test binaries carry no version.
	if v := info.Main.Version; v != "" && v != "(devel)" {
		result.Version = v
	}

	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" && len(setting.Value) >= shortHashLen {
			result.Commit = setting.Value[:shortHashLen]
		}
	}

	return result
}
