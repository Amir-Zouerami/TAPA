package keyring

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

const (
	fallbackFile = "secrets.enc"
	keyFileName  = "secrets.key"
	keySubdir    = "keys"
	lockFile     = "secrets.lock"
	tempPrefix   = "secrets.enc.tmp-"

	keyLen         = 32
	lockWait       = 3 * time.Second
	lockStaleAfter = 15 * time.Second
)

// fallbackFiles owns the on-disk layout of the encrypted fallback: ciphertext in dir, key in
// dir/keys. An empty dir means memory only.
type fallbackFiles struct {
	dir string
}

func newFallbackFiles(dir string) fallbackFiles {
	return fallbackFiles{dir: dir}
}

func (f fallbackFiles) encPath() string { return filepath.Join(f.dir, fallbackFile) }

func (f fallbackFiles) keyPath() string { return filepath.Join(f.dir, keySubdir, keyFileName) }

// removeStaleTemp deletes ciphertext temp files left behind by a process that died mid-write.
func (f fallbackFiles) removeStaleTemp() {
	if f.dir == "" {
		return
	}

	matches, _ := filepath.Glob(filepath.Join(f.dir, tempPrefix+"*"))
	for _, m := range matches {
		_ = os.Remove(m)
	}
}

// load reads and decrypts the fallback map. A missing file yields (nil, nil); any other failure,
// including a missing or wrong-length key for an existing file, is an error.
func (f fallbackFiles) load() (map[string]string, error) {
	if f.dir == "" {
		return nil, nil
	}

	blob, err := os.ReadFile(f.encPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	key, err := f.readKey()
	if err != nil {
		return nil, fmt.Errorf("read key: %w", err)
	}

	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}

	if len(blob) < gcm.NonceSize() {
		return nil, errors.New("file is truncated")
	}

	plain, err := gcm.Open(nil, blob[:gcm.NonceSize()], blob[gcm.NonceSize():], nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}

	out := make(map[string]string)
	if err := json.Unmarshal(plain, &out); err != nil {
		return nil, err
	}

	return out, nil
}

// save atomically replaces the ciphertext file. An empty map removes it.
func (f fallbackFiles) save(secrets map[string]string) error {
	if f.dir == "" {
		return nil
	}

	if len(secrets) == 0 {
		if err := os.Remove(f.encPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}

		return nil
	}

	key, err := f.ensureKey()
	if err != nil {
		return err
	}

	gcm, err := newGCM(key)
	if err != nil {
		return err
	}

	plain, err := json.Marshal(secrets)
	if err != nil {
		return err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}

	blob := gcm.Seal(nonce, nonce, plain, nil)

	return f.writeAtomic(blob)
}

// writeAtomic writes blob to a 0600 temp file, fsyncs it, renames it over the target and
// fsyncs the directory so the replacement survives a crash.
func (f fallbackFiles) writeAtomic(blob []byte) error {
	if err := os.MkdirAll(f.dir, 0o700); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(f.dir, tempPrefix+"*")
	if err != nil {
		return err
	}

	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }

	if _, err := tmp.Write(blob); err != nil {
		_ = tmp.Close()
		cleanup()

		return err
	}

	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()

		return err
	}

	if err := tmp.Close(); err != nil {
		cleanup()

		return err
	}

	if err := os.Rename(tmpName, f.encPath()); err != nil {
		cleanup()

		return err
	}

	syncDir(f.dir)

	return nil
}

// readKey loads an existing key. It never creates or regenerates a key.
func (f fallbackFiles) readKey() ([]byte, error) {
	return readKeyFile(f.keyPath())
}

// ensureKey returns the existing key or creates one exclusively. An unreadable or wrong-length
// existing key is an error: regenerating it would orphan the stored ciphertext.
func (f fallbackFiles) ensureKey() ([]byte, error) {
	key, err := f.readKey()
	if err == nil {
		return key, nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	// A ciphertext without its key is unrecoverable; refuse to mint a new key beside it.
	if _, statErr := os.Stat(f.encPath()); statErr == nil {
		return nil, fmt.Errorf("key file %s is missing but %s exists", f.keyPath(), f.encPath())
	}

	fresh := make([]byte, keyLen)
	if _, err := io.ReadFull(rand.Reader, fresh); err != nil {
		return nil, err
	}

	if err := f.installKey(fresh); err != nil {
		if errors.Is(err, os.ErrExist) {
			// Another process won the race; use its key.
			return readKeyFile(f.keyPath())
		}

		return nil, err
	}

	return fresh, nil
}

// installKey creates the key file exclusively with mode 0600.
func (f fallbackFiles) installKey(key []byte) error {
	if err := os.MkdirAll(filepath.Dir(f.keyPath()), 0o700); err != nil {
		return err
	}

	file, err := os.OpenFile(f.keyPath(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	if _, err := file.Write(key); err != nil {
		_ = file.Close()
		_ = os.Remove(f.keyPath())

		return err
	}

	if err := file.Sync(); err != nil {
		_ = file.Close()

		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	syncDir(filepath.Dir(f.keyPath()))

	return nil
}

// lock takes a cross-process lock file with a bounded wait; locks older than lockStaleAfter are
// treated as left over from a crashed process.
func (f fallbackFiles) lock() (unlock func(), err error) {
	if f.dir == "" {
		return func() {}, nil
	}

	if err := os.MkdirAll(f.dir, 0o700); err != nil {
		return nil, err
	}

	path := filepath.Join(f.dir, lockFile)
	deadline := time.Now().Add(lockWait)

	for {
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			_ = file.Close()

			return func() { _ = os.Remove(path) }, nil
		}

		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}

		if info, statErr := os.Stat(path); statErr == nil && time.Since(info.ModTime()) > lockStaleAfter {
			_ = os.Remove(path)

			continue
		}

		if time.Now().After(deadline) {
			return nil, errors.New("timed out waiting for another TAPA process to release " + path)
		}

		time.Sleep(20 * time.Millisecond)
	}
}

func readKeyFile(path string) ([]byte, error) {
	key, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if len(key) != keyLen {
		return nil, fmt.Errorf("key file %s has %d bytes, expected %d", path, len(key), keyLen)
	}

	// Tighten a key file that was created with wider permissions.
	if runtime.GOOS != "windows" {
		if info, statErr := os.Stat(path); statErr == nil && info.Mode().Perm()&0o077 != 0 {
			_ = os.Chmod(path, 0o600)
		}
	}

	return key, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	return cipher.NewGCM(block)
}

// syncDir flushes directory metadata; unsupported on Windows, where the error is ignored.
func syncDir(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		return
	}

	defer d.Close()

	_ = d.Sync()
}
