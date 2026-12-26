package keyring

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gokeyring "github.com/zalando/go-keyring"

	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

func TestStore_RoundTripAndNotFound(t *testing.T) {
	gokeyring.MockInit()
	ctx := context.Background()
	s := NewStoreAt(t.TempDir())

	_, err := s.GetSecret(ctx, "missing")
	assert.ErrorIs(t, err, ports.ErrSecretNotFound)

	require.NoError(t, s.SetSecret(ctx, "k", "v"))
	got, err := s.GetSecret(ctx, "k")
	require.NoError(t, err)
	assert.Equal(t, "v", got)

	require.NoError(t, s.DeleteSecret(ctx, "k"))
	_, err = s.GetSecret(ctx, "k")
	assert.ErrorIs(t, err, ports.ErrSecretNotFound)
}

func TestStore_FallsBackToMemoryWhenKeyringFails(t *testing.T) {
	gokeyring.MockInitWithError(assert.AnError)
	ctx := context.Background()
	s := NewStoreAt(t.TempDir())

	require.NoError(t, s.SetSecret(ctx, "k", "mem"))
	got, err := s.GetSecret(ctx, "k")
	require.NoError(t, err)
	assert.Equal(t, "mem", got)
}

func TestStore_FallbackPersistsAcrossRestartsAndReportsDegraded(t *testing.T) {
	gokeyring.MockInitWithError(assert.AnError)
	ctx := context.Background()
	dir := t.TempDir()

	s := NewStoreAt(dir)
	assert.False(t, s.Degraded())
	require.NoError(t, s.SetSecret(ctx, "k", "persisted"))
	assert.True(t, s.Degraded())

	raw, err := os.ReadFile(filepath.Join(dir, fallbackFile))
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "persisted", "fallback file must be encrypted")
	info, err := os.Stat(filepath.Join(dir, fallbackFile))
	require.NoError(t, err)
	if runtime.GOOS != "windows" { // Windows has no POSIX permission bits.
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}

	reopened := NewStoreAt(dir)
	assert.True(t, reopened.Degraded())
	got, err := reopened.GetSecret(ctx, "k")
	require.NoError(t, err)
	assert.Equal(t, "persisted", got)

	require.NoError(t, reopened.DeleteSecret(ctx, "k"))
	assert.NoFileExists(t, filepath.Join(dir, fallbackFile))
}

func TestStore_CorruptFallbackIsNeverOverwritten(t *testing.T) {
	gokeyring.MockInitWithError(assert.AnError)
	ctx := context.Background()
	dir := t.TempDir()

	seed := NewStoreAt(dir)
	require.NoError(t, seed.SetSecret(ctx, "a", "one"))

	encPath := filepath.Join(dir, fallbackFile)
	require.NoError(t, os.WriteFile(encPath, []byte("garbage-not-a-valid-blob-at-all-0123456789"), 0o600))
	before, err := os.ReadFile(encPath)
	require.NoError(t, err)

	s := NewStoreAt(dir)
	require.Error(t, s.LoadError())
	assert.ErrorIs(t, s.LoadError(), ErrFallbackUnreadable)
	assert.True(t, s.Degraded(), "an unreadable fallback must surface as degraded")

	err = s.SetSecret(ctx, "b", "two")
	require.ErrorIs(t, err, ErrFallbackUnreadable)

	after, err := os.ReadFile(encPath)
	require.NoError(t, err)
	assert.Equal(t, before, after, "corrupt file must be left untouched")
}

func TestStore_WrongLengthKeyIsNotRegenerated(t *testing.T) {
	gokeyring.MockInitWithError(assert.AnError)
	ctx := context.Background()
	dir := t.TempDir()

	seed := NewStoreAt(dir)
	require.NoError(t, seed.SetSecret(ctx, "a", "one"))

	keyPath := filepath.Join(dir, keySubdir, keyFileName)
	require.NoError(t, os.WriteFile(keyPath, []byte("short"), 0o600))

	s := NewStoreAt(dir)
	require.Error(t, s.LoadError())
	require.Error(t, s.SetSecret(ctx, "b", "two"))

	raw, err := os.ReadFile(keyPath)
	require.NoError(t, err)
	assert.Equal(t, []byte("short"), raw)
}

func TestStore_SetSecretReportsPersistFailure(t *testing.T) {
	gokeyring.MockInitWithError(assert.AnError)
	ctx := context.Background()

	// A regular file where the directory should be makes every write fail.
	blocker := filepath.Join(t.TempDir(), "blocker")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600))

	s := NewStoreAt(filepath.Join(blocker, "sub"))
	require.Error(t, s.SetSecret(ctx, "k", "v"))
}

func TestStore_FilePermissionsAndKeySeparation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions only")
	}

	gokeyring.MockInitWithError(assert.AnError)
	dir := t.TempDir()

	s := NewStoreAt(dir)
	require.NoError(t, s.SetSecret(context.Background(), "k", "v"))

	keyInfo, err := os.Stat(filepath.Join(dir, keySubdir, keyFileName))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), keyInfo.Mode().Perm())

	dirInfo, err := os.Stat(filepath.Join(dir, keySubdir))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), dirInfo.Mode().Perm())
	assert.NoFileExists(t, filepath.Join(dir, keyFileName), "key must not sit beside the ciphertext")
}

func TestStore_CleansStaleTempAndMergesConcurrentWriters(t *testing.T) {
	gokeyring.MockInitWithError(assert.AnError)
	ctx := context.Background()
	dir := t.TempDir()

	stale := filepath.Join(dir, tempPrefix+"123")
	require.NoError(t, os.WriteFile(stale, []byte("x"), 0o600))

	first := NewStoreAt(dir)
	second := NewStoreAt(dir)
	assert.NoFileExists(t, stale)

	require.NoError(t, first.SetSecret(ctx, "a", "1"))
	require.NoError(t, second.SetSecret(ctx, "b", "2"))

	reopened := NewStoreAt(dir)
	for k, want := range map[string]string{"a": "1", "b": "2"} {
		got, err := reopened.GetSecret(ctx, k)
		require.NoError(t, err)
		assert.Equal(t, want, got, "a second process must not drop the first process's entry")
	}
}

func TestStore_DegradedResetsWhenFallbackEmpties(t *testing.T) {
	gokeyring.MockInitWithError(assert.AnError)
	ctx := context.Background()
	s := NewStoreAt(t.TempDir())

	require.NoError(t, s.SetSecret(ctx, "k", "v"))
	assert.True(t, s.Degraded())

	require.NoError(t, s.DeleteSecret(ctx, "k"))
	assert.False(t, s.Degraded())
}
