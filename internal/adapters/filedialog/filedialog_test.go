package filedialog

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSafeFilename(t *testing.T) {
	cases := map[string]string{
		"report.json":                  "report.json",
		"  spaced name.txt ":           "spaced name.txt",
		"../../etc/passwd":             "passwd",
		`C:\Users\me\secret.txt`:       "secret.txt",
		"a<b>c:d|e?.txt":               "a_b_c_d_e_.txt",
		"":                             "response",
		"...":                          "response",
		"..":                           "response",
		"tab\tname\x00.bin":            "tab_name_.bin",
		"résumé-文書.pdf":                "résumé-文書.pdf",
		strings.Repeat("a", 300):       strings.Repeat("a", 120),
		strings.Repeat("文", 100) + "x": strings.Repeat("文", 40),
	}

	for in, want := range cases {
		assert.Equal(t, want, SafeFilename(in), "input %q", in)
	}
}

func TestWritePrivateFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.bin")

	require.NoError(t, writePrivateFile(path, []byte{0, 1, 2, 0xff}))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, []byte{0, 1, 2, 0xff}, got)

	info, err := os.Stat(path)
	require.NoError(t, err)
	if runtime.GOOS != "windows" { // Windows has no POSIX permission bits.
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}

	// Replacing an existing regular file is fine.
	require.NoError(t, writePrivateFile(path, []byte("new")))

	// A directory (or other non-regular file) is refused.
	assert.Error(t, writePrivateFile(dir, []byte("x")))
}
