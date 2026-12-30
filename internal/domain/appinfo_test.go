package domain

import (
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsNewerVersion(t *testing.T) {
	assert.True(t, IsNewerVersion("v1.0.1", "1.0.0"))
	assert.True(t, IsNewerVersion("1.1.0", "1.0.9"))
	assert.True(t, IsNewerVersion("v2.0.0", "1.9.9"))
	assert.True(t, IsNewerVersion("v1.10.0", "v1.9.0"))
	assert.True(t, IsNewerVersion("1.0.1", "1.0"))
	assert.False(t, IsNewerVersion("v1.0.0", "1.0.0"))
	assert.False(t, IsNewerVersion("0.9.0", "1.0.0"))
	assert.False(t, IsNewerVersion("v1.0.0-rc1", "1.0.0"))
	assert.False(t, IsNewerVersion("nightly", "1.0.0"))
	assert.False(t, IsNewerVersion("1.0.1", "dev"))
}

// The installers take their version from build/config.yml, so the two must not drift apart.
func TestVersionMatchesBuildConfig(t *testing.T) {
	raw, err := os.ReadFile("../../build/config.yml")
	require.NoError(t, err)

	match := regexp.MustCompile(`(?m)^\s*version:\s*"([^"]+)"`).FindSubmatch(raw)
	require.NotNil(t, match, "build/config.yml has no version")
	assert.Equal(t, string(match[1]), Version)
}
