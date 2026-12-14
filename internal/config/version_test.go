package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFrontendVersionMatchesBackend(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "ui", "artalk", "package.json"))
	require.NoError(t, err)

	var pkg struct {
		Version string `json:"version"`
	}
	require.NoError(t, json.Unmarshal(raw, &pkg))
	require.NotEmpty(t, pkg.Version)
	require.Equal(t, "v"+pkg.Version, Version,
		"internal/config.Version must match ui/artalk/package.json; fork release tags are not app versions")
}

func TestReleaseVersionIncludesBuildCommit(t *testing.T) {
	previous := buildCommitHash
	t.Cleanup(func() { buildCommitHash = previous })
	for _, tc := range []struct{ input, want string }{{"abc1234def5678", "abc1234"}, {"abc1234", "abc1234"}, {"abc", "abc"}} {
		buildCommitHash = tc.input
		require.Equal(t, tc.want, CommitHash())
		require.Equal(t, Version+"/"+tc.want, VersionString())
	}
}
