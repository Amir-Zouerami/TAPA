package keyring

import (
	"context"
	"errors"
	"fmt"
	"sync"

	gokeyring "github.com/zalando/go-keyring"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/workspaceinit/appdir"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

const (
	serviceName    = "tapa-api-client"
	devServiceName = "tapa-api-client-dev"
)

// ErrFallbackUnreadable is returned when the encrypted fallback file exists but cannot be
// decrypted. The file is never overwritten in that state, so no stored secret is destroyed.
var ErrFallbackUnreadable = errors.New("secrets fallback file exists but cannot be read")

// Store implements ports.SecretStore using the OS Keychain. When no keychain/Secret Service is
// available (headless Linux, locked or missing daemon) secrets fall back to an AES-256-GCM encrypted
// file in the TAPA app directory so they survive restarts. The key lives in a separate 0700
// subdirectory, but both are readable by the same OS user, so this is only as strong as file
// permissions; Degraded() lets the UI warn the user.
type Store struct {
	mu       sync.RWMutex
	service  string
	files    fallbackFiles
	fallback map[string]string

	// loadErr is set when an existing fallback file could not be loaded. While it is set the
	// file is left untouched and fallback writes fail instead of replacing it.
	loadErr error
}

// NewStore creates a Keychain-backed SecretStore persisting its fallback under the TAPA app
// directory. Development builds use their own keychain service and directory.
func NewStore() *Store {
	dir, err := appdir.Dir()
	if err != nil {
		dir = ""
	}

	return newStore(dir, serviceFor())
}

// NewStoreAt is NewStore with an explicit fallback directory ("" keeps the fallback in memory only).
func NewStoreAt(dir string) *Store {
	return newStore(dir, serviceFor())
}

func serviceFor() string {
	if appdir.IsDev() {
		return devServiceName
	}

	return serviceName
}

func newStore(dir, service string) *Store {
	s := &Store{
		service:  service,
		files:    newFallbackFiles(dir),
		fallback: make(map[string]string),
	}

	s.files.removeStaleTemp()

	loaded, err := s.files.load()
	switch {
	case err != nil:
		s.loadErr = fmt.Errorf("%w (%s): %w", ErrFallbackUnreadable, s.files.encPath(), err)
	case len(loaded) > 0:
		s.fallback = loaded
	}

	return s
}

// Degraded reports whether any secret currently lives in the weaker file/memory fallback, or
// the fallback file is present but unreadable.
func (s *Store) Degraded() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.fallback) > 0 || s.loadErr != nil
}

// LoadError returns the reason the fallback file could not be read, or nil.
func (s *Store) LoadError() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.loadErr
}

func (s *Store) GetSecret(_ context.Context, key string) (string, error) {
	// Fallback entries win: they are the most recent writes made while the keychain was unavailable.
	s.mu.RLock()
	fb, ok := s.fallback[key]
	s.mu.RUnlock()

	if ok {
		return fb, nil
	}

	val, err := gokeyring.Get(s.service, key)
	if errors.Is(err, gokeyring.ErrNotFound) {
		return "", ports.ErrSecretNotFound
	}

	return val, err
}

func (s *Store) SetSecret(_ context.Context, key string, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := gokeyring.Set(s.service, key, value); err == nil {
		return s.dropFromFallbackLocked(key)
	}

	if s.loadErr != nil {
		return s.loadErr
	}

	return s.mutateFallbackLocked(func(m map[string]string) { m[key] = value })
}

func (s *Store) DeleteSecret(_ context.Context, key string) error {
	_ = gokeyring.Delete(s.service, key)

	s.mu.Lock()
	defer s.mu.Unlock()

	return s.dropFromFallbackLocked(key)
}

// dropFromFallbackLocked removes key from the fallback so a stale file entry can never shadow
// the keychain value. The in-memory entry is removed even if persisting the change fails.
func (s *Store) dropFromFallbackLocked(key string) error {
	if _, had := s.fallback[key]; !had {
		return nil
	}

	if s.loadErr != nil {
		delete(s.fallback, key)

		return s.loadErr
	}

	return s.mutateFallbackLocked(func(m map[string]string) { delete(m, key) })
}

// mutateFallbackLocked applies change to the freshest on-disk contents under the cross-process
// lock and persists the result, so GUI and CLI processes do not overwrite each other's entries.
// The in-memory copy only changes when persisting succeeds.
func (s *Store) mutateFallbackLocked(change func(map[string]string)) error {
	unlock, err := s.files.lock()
	if err != nil {
		return fmt.Errorf("lock secrets fallback: %w", err)
	}

	defer unlock()

	current, err := s.files.load()
	if err != nil {
		s.loadErr = fmt.Errorf("%w (%s): %w", ErrFallbackUnreadable, s.files.encPath(), err)

		return s.loadErr
	}

	if current == nil {
		current = make(map[string]string)
	}

	change(current)

	if err := s.files.save(current); err != nil {
		return fmt.Errorf("persist secrets fallback: %w", err)
	}

	s.fallback = current

	return nil
}
