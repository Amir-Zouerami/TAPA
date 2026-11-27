package appdir

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDir_DevBuildUsesSeparateSubdirectory(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("TAPA_ENV", "development")

	dir, err := Dir()
	require.NoError(t, err)
	assert.Equal(t, devSubdir, filepath.Base(dir))
}

func TestDir_TightensExistingPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions only")
	}

	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("TAPA_ENV", "")
	require.NoError(t, os.MkdirAll(filepath.Join(cfg, "TAPA"), 0o755))

	dir, err := Dir()
	require.NoError(t, err)

	info, err := os.Stat(dir)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())
}
