package filedialog

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewIsCancelAndWritePrivateFile(t *testing.T) {
	s := New(nil)
	require.NotNil(t, s)

	// Cancelled context returns immediately without touching any dialog.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	path, err := s.SaveFile(ctx, "resp.json", []byte("ok"))
	assert.Empty(t, path)
	assert.ErrorIs(t, err, context.Canceled)

	// isCancel recognises common cancellation wording.
	assert.True(t, isCancel(errors.New("user cancelled dialog")))
	assert.True(t, isCancel(errors.New("Operation CANCELED")))
	assert.False(t, isCancel(errors.New("disk full")))

	// writePrivateFile refuses non-regular files (directories/symlinks) and writes 0600 files.
	dir := t.TempDir()
	err = writePrivateFile(dir, []byte("nope"))
	assert.Error(t, err)

	target := filepath.Join(dir, "out.txt")
	require.NoError(t, writePrivateFile(target, []byte("hello")))
	info, err := os.Stat(target)
	require.NoError(t, err)
	if runtime.GOOS != "windows" { // Windows has no POSIX permission bits.
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}

	link := filepath.Join(dir, "link.txt")
	require.NoError(t, os.Symlink(target, link))
	assert.Error(t, writePrivateFile(link, []byte("nope")))

	// SaveFile branches via prompt seam: cancel, empty path, dialog error, write error, success.
	cancelSaver := &Saver{prompt: func(string) (string, error) { return "", errors.New("user cancelled") }}
	path, err = cancelSaver.SaveFile(context.Background(), "a.txt", []byte("x"))
	assert.NoError(t, err)
	assert.Empty(t, path)

	emptySaver := &Saver{prompt: func(string) (string, error) { return "", nil }}
	path, err = emptySaver.SaveFile(context.Background(), "a.txt", []byte("x"))
	assert.NoError(t, err)
	assert.Empty(t, path)

	errSaver := &Saver{prompt: func(string) (string, error) { return "", errors.New("portal failed") }}
	_, err = errSaver.SaveFile(context.Background(), "a.txt", []byte("x"))
	assert.ErrorContains(t, err, "show save dialog")

	badPathSaver := &Saver{prompt: func(string) (string, error) { return dir, nil }}
	_, err = badPathSaver.SaveFile(context.Background(), "a.txt", []byte("x"))
	assert.Error(t, err)

	okDest := filepath.Join(dir, "saved.json")
	okSaver := &Saver{prompt: func(name string) (string, error) {
		assert.Equal(t, "resp.json", name)
		return okDest, nil
	}}
	gotPath, err := okSaver.SaveFile(context.Background(), "sub/resp.json", []byte(`{"ok":true}`))
	require.NoError(t, err)
	assert.Equal(t, okDest, gotPath)
	raw, err := os.ReadFile(okDest)
	require.NoError(t, err)
	assert.Equal(t, `{"ok":true}`, string(raw))
}
