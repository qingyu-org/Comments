package config

import (
	"runtime/debug"

	"github.com/samber/lo"
)

// The version of Artalk
//
// Which is automatically set by the CI release workflow
//
// Keep this value aligned with ui/artalk/package.json and upstream Artalk.
// Fork release tags (for example the GHCR image tag v2.12.1) are release
// identifiers only and must not replace the internal app version, otherwise
// the widget's version-check plugin reports a client/server mismatch.
var Version = "v2.10.1"

// buildCommitHash is optionally set by build scripts when the VCS metadata is
// not available in the build context (for example, inside a Docker build).
var buildCommitHash string

// The commit hash from which the binary was built (optional)
//
// This value is set by the build script:
// `go build -ldflags "-X 'github.com/artalkjs/artalk/v2/internal/config.CommitHash=$(git rev-parse --short HEAD)'"`
func CommitHash() string {
	if buildCommitHash != "" {
		if len(buildCommitHash) >= 7 {
			return buildCommitHash[:7]
		}
		return buildCommitHash
	}

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	setting, found := lo.Find(info.Settings, func(s debug.BuildSetting) bool { return s.Key == "vcs.revision" })
	if !found {
		return ""
	}
	if len(setting.Value) >= 7 {
		return setting.Value[:7]
	}
	return setting.Value
}

// Get the version string
// (format is "Version/CommitHash" or only "Version" if CommitHash is empty)
func VersionString() string {
	var str = Version
	if CommitHash() != "" {
		str += "/" + CommitHash()
	}
	return str
}
