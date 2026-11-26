package byobsync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// ErrStaleRevision is returned when an authenticated remote bundle is older than a revision
// this installation already accepted or pushed, which indicates a replayed or rolled-back copy.
var ErrStaleRevision = errors.New("remote BYOB bundle is older than the last synced revision; refusing to roll back")

// revisionFloor remembers the highest revision accepted or pushed. It lives in memory unless
// PersistRevisions points it at a file.
type revisionFloor struct {
	mu   sync.Mutex
	path string
	last int64
	read bool
}

var revisions = &revisionFloor{}

// PersistRevisions stores the replay-protection floor in path (created with 0600) so rollback
// protection survives restarts. Without it the floor is kept per process only.
func PersistRevisions(path string) {
	revisions.mu.Lock()
	defer revisions.mu.Unlock()

	revisions.path = path
	revisions.read = false
	revisions.last = 0
}

// ResetRevisions forgets the stored floor, for example after deliberately switching sync endpoints.
func ResetRevisions() error {
	revisions.mu.Lock()
	defer revisions.mu.Unlock()

	revisions.last = 0
	revisions.read = true

	if revisions.path == "" {
		return nil
	}

	if err := os.Remove(revisions.path); err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}

// accept rejects revisions below the floor and raises the floor otherwise.
func (f *revisionFloor) accept(revision int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.load()

	if revision < f.last {
		return fmt.Errorf("%w (remote %d, last %d)", ErrStaleRevision, revision, f.last)
	}

	return f.store(revision)
}

// record raises the floor after a successful push without rejecting anything.
func (f *revisionFloor) record(revision int64) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.load()

	if revision > f.last {
		_ = f.store(revision)
	}
}

func (f *revisionFloor) load() {
	if f.read {
		return
	}

	f.read = true

	if f.path == "" {
		return
	}

	if raw, err := os.ReadFile(f.path); err == nil {
		if n, perr := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64); perr == nil {
			f.last = n
		}
	}
}

func (f *revisionFloor) store(revision int64) error {
	if revision <= f.last {
		return nil
	}

	if f.path == "" {
		f.last = revision
		return nil
	}

	dir := filepath.Dir(f.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".revision-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if _, err := tmp.WriteString(strconv.FormatInt(revision, 10)); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, f.path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}

	f.last = revision
	return nil
}
