package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

// BYOB conflict resolution choices.
const (
	resolveLocal  = "local"
	resolveRemote = "remote"
)

// Conflict entity types.
const (
	conflictCollection  = "collection"
	conflictRequest     = "request"
	conflictEnvironment = "environment"
)

const (
	byobTokenKey      = "byob:token"
	byobPassphraseKey = "byob:e2ee_passphrase"
)

// byobConnection is everything needed to talk to the sync server.
type byobConnection struct {
	url          string
	token        string
	passphrase   string
	lastRevision int64
}

func (s *core) byobConnection(ctx context.Context) (byobConnection, error) {
	cfg, err := s.cfg(ctx).GetSettings(ctx)
	if err != nil {
		return byobConnection{}, err
	}

	token, err := s.optionalSecret(ctx, byobTokenKey, "BYOB sync token")
	if err != nil {
		return byobConnection{}, err
	}

	passphrase, err := s.optionalSecret(ctx, byobPassphraseKey, "BYOB E2EE passphrase")
	if err != nil {
		return byobConnection{}, err
	}

	return byobConnection{url: cfg.BYOBSyncURL, token: token, passphrase: passphrase, lastRevision: cfg.BYOBLastRevision}, nil
}

// optionalSecret reads a keychain entry that may legitimately be absent. A missing entry yields "";
// any other failure is an error, so a broken keychain never silently downgrades to "no token".
func (s *core) optionalSecret(ctx context.Context, key, what string) (string, error) {
	p := s.currentPorts()
	if !p.vault.available() {
		return "", nil
	}

	val, err := p.secrets.GetSecret(ctx, key)
	if errors.Is(err, ports.ErrSecretNotFound) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("read %s from secret store: %w", what, err)
	}

	return val, nil
}

// pullRemoteBundle downloads and decrypts the remote bundle.
func (s *core) pullRemoteBundle(ctx context.Context, conn byobConnection) (domain.SyncBundle, error) {
	bundle, err := s.byob.Pull(ctx, conn.url, conn.token)
	if err != nil {
		return domain.SyncBundle{}, err
	}

	return s.byob.Decrypt(bundle, conn.passphrase)
}

// scrubbedLocalBundle builds the bundle to share: the local workspace with credentials redacted.
func (s *core) scrubbedLocalBundle(ctx context.Context) (domain.SyncBundle, error) {
	owners, err := s.loadSecretOwners(ctx)
	if err != nil {
		return domain.SyncBundle{}, err
	}

	envs, err := s.ws(ctx).ListEnvironments(ctx)
	if err != nil {
		return domain.SyncBundle{}, err
	}

	bundle := domain.SyncBundle{
		Collections:  make([]domain.Collection, len(owners.cols)),
		Folders:      make([]domain.Folder, len(owners.folders)),
		Requests:     make([]domain.Request, len(owners.reqs)),
		Environments: make([]domain.Environment, len(envs)),
	}

	for i, c := range owners.cols {
		bundle.Collections[i] = redact.ScrubCollection(c)
	}

	for i, f := range owners.folders {
		bundle.Folders[i] = redact.ScrubFolder(f)
	}

	for i, r := range owners.reqs {
		bundle.Requests[i] = redact.ScrubRequestSecrets(r)
	}

	for i, e := range envs {
		e.Variables = redact.ScrubVariables(e.Variables)
		bundle.Environments[i] = e
	}

	return bundle, nil
}

// PreviewBYOBConflicts compares the local workspace with the remote bundle.
func (s *SyncService) PreviewBYOBConflicts(ctx context.Context) ([]domain.SyncConflict, error) {
	conn, err := s.byobConnection(ctx)
	if err != nil {
		return nil, err
	}

	remote, err := s.pullRemoteBundle(ctx, conn)
	if err != nil {
		return nil, err
	}

	local, err := s.scrubbedLocalBundle(ctx)
	if err != nil {
		return nil, err
	}

	return s.byob.ComputeConflicts(local.Collections, local.Requests, local.Environments, remote), nil
}

// ResolveBYOBConflict settles one conflicting entity: "local" overwrites the remote copy with the
// local one (credentials redacted), "remote" overwrites the local copy with the remote one (local
// credentials kept).
func (s *SyncService) ResolveBYOBConflict(ctx context.Context, entityType, entityID, resolution string) error {
	if resolution != resolveLocal && resolution != resolveRemote {
		return fmt.Errorf("invalid conflict resolution %q: expected %q or %q", resolution, resolveLocal, resolveRemote)
	}

	conn, err := s.byobConnection(ctx)
	if err != nil {
		return err
	}

	remote, err := s.pullRemoteBundle(ctx, conn)
	if err != nil {
		return err
	}

	if resolution == resolveLocal {
		return s.keepLocalEntity(ctx, conn, remote, entityType, entityID)
	}

	return s.takeRemoteEntity(ctx, remote, entityType, entityID)
}

// keepLocalEntity patches only the resolved entity onto the remote bundle, so other conflicts stay intact.
func (s *core) keepLocalEntity(ctx context.Context, conn byobConnection, remote domain.SyncBundle, entityType, entityID string) error {
	local, err := s.scrubbedLocalBundle(ctx)
	if err != nil {
		return err
	}

	switch entityType {
	case conflictCollection:
		item, ok := findByID(local.Collections, entityID, func(c *domain.Collection) string { return c.ID })
		if !ok {
			return fmt.Errorf("local %s %q not found", entityType, entityID)
		}

		remote.Collections = upsertByID(remote.Collections, item, func(c *domain.Collection) string { return c.ID })
	case conflictRequest:
		item, ok := findByID(local.Requests, entityID, func(r *domain.Request) string { return r.ID })
		if !ok {
			return fmt.Errorf("local %s %q not found", entityType, entityID)
		}

		remote.Requests = upsertByID(remote.Requests, item, func(r *domain.Request) string { return r.ID })
	case conflictEnvironment:
		item, ok := findByID(local.Environments, entityID, func(e *domain.Environment) string { return e.ID })
		if !ok {
			return fmt.Errorf("local %s %q not found", entityType, entityID)
		}

		remote.Environments = upsertByID(remote.Environments, item, func(e *domain.Environment) string { return e.ID })
	default:
		return fmt.Errorf("unsupported conflict entity type %q", entityType)
	}

	return s.pushBundle(ctx, conn, remote)
}

// takeRemoteEntity saves the remote copy of one entity locally, through the same untrusted-bundle
// path as a full pull.
func (s *core) takeRemoteEntity(ctx context.Context, remote domain.SyncBundle, entityType, entityID string) error {
	var picked ports.WorkspaceBundle

	switch entityType {
	case conflictCollection:
		if item, ok := findByID(remote.Collections, entityID, func(c *domain.Collection) string { return c.ID }); ok {
			picked.Collections = []domain.Collection{item}
		}
	case conflictRequest:
		if item, ok := findByID(remote.Requests, entityID, func(r *domain.Request) string { return r.ID }); ok {
			picked.Requests = []domain.Request{item}
		}
	case conflictEnvironment:
		if item, ok := findByID(remote.Environments, entityID, func(e *domain.Environment) string { return e.ID }); ok {
			picked.Environments = []domain.Environment{item}
		}
	default:
		return fmt.Errorf("unsupported conflict entity type %q", entityType)
	}

	if len(picked.Collections)+len(picked.Requests)+len(picked.Environments) == 0 {
		return fmt.Errorf("remote %s %q not found", entityType, entityID)
	}

	return s.importUntrustedBundle(ctx, picked)
}

func upsertByID[T any](list []T, item T, idOf func(*T) string) []T {
	id := idOf(&item)

	for i := range list {
		if idOf(&list[i]) == id {
			list[i] = item
			return list
		}
	}

	return append(list, item)
}

// pushBundle stamps, encrypts and uploads bundle, then remembers its revision as the last synced one.
func (s *core) pushBundle(ctx context.Context, conn byobConnection, bundle domain.SyncBundle) error {
	revision := time.Now().Unix()
	if bundle.Revision >= revision {
		revision = bundle.Revision + 1
	}

	bundle.Revision = revision
	bundle.SyncedAt = time.Now().UTC()

	encrypted, err := s.byob.Encrypt(bundle, conn.passphrase)
	if err != nil {
		return err
	}

	if err := s.byob.Push(ctx, conn.url, conn.token, encrypted); err != nil {
		return err
	}

	return s.rememberSyncRevision(ctx, revision)
}

func (s *core) rememberSyncRevision(ctx context.Context, revision int64) error {
	cfg, err := s.cfg(ctx).GetSettings(ctx)
	if err != nil {
		return err
	}

	cfg.BYOBLastRevision = revision
	_, err = s.cfg(ctx).SaveSettings(ctx, cfg)

	return err
}

func bundleHasContent(b domain.SyncBundle) bool {
	return b.Encrypted || len(b.Collections)+len(b.Folders)+len(b.Requests)+len(b.Environments) > 0
}

// PushBYOBSync uploads the redacted local workspace. It refuses to overwrite a remote bundle this
// device has not pulled yet, so another device's changes are never lost silently.
func (s *SyncService) PushBYOBSync(ctx context.Context) error {
	conn, err := s.byobConnection(ctx)
	if err != nil {
		return err
	}

	bundle, err := s.scrubbedLocalBundle(ctx)
	if err != nil {
		return err
	}

	// A failed pull usually means the server has no bundle yet; the push below then reports real connectivity problems.
	if remote, pullErr := s.byob.Pull(ctx, conn.url, conn.token); pullErr == nil {
		if remote.Revision > conn.lastRevision && bundleHasContent(remote) {
			return fmt.Errorf("the sync server has newer changes (revision %d, last synced %d); pull before pushing", remote.Revision, conn.lastRevision)
		}

		bundle.Revision = remote.Revision
	}

	return s.pushBundle(ctx, conn, bundle)
}

// PullBYOBSync downloads the remote bundle and merges it into the workspace. Local credentials are
// kept where the bundle carries only redactions; older revisions than the last synced one are rejected.
func (s *SyncService) PullBYOBSync(ctx context.Context) (domain.WorkspaceSnapshot, error) {
	conn, err := s.byobConnection(ctx)
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	remote, err := s.pullRemoteBundle(ctx, conn)
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	if remote.Revision < conn.lastRevision {
		return domain.WorkspaceSnapshot{}, fmt.Errorf("the sync server returned revision %d, older than the last synced revision %d; refusing to roll back", remote.Revision, conn.lastRevision)
	}

	err = s.importUntrustedBundle(ctx, ports.WorkspaceBundle{
		Collections:  remote.Collections,
		Folders:      remote.Folders,
		Requests:     remote.Requests,
		Environments: remote.Environments,
	})
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	if err := s.rememberSyncRevision(ctx, remote.Revision); err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	return s.getWorkspaceSnapshot(ctx)
}

// SetBYOBToken stores or clears the BYOB sync bearer token in the OS keychain.
func (s *SyncService) SetBYOBToken(ctx context.Context, token string) error {
	return s.setOrClearSecret(ctx, byobTokenKey, token)
}

// SetBYOBPassphrase stores or clears the optional AES-256-GCM E2EE passphrase in the OS keychain.
func (s *SyncService) SetBYOBPassphrase(ctx context.Context, passphrase string) error {
	return s.setOrClearSecret(ctx, byobPassphraseKey, passphrase)
}

func (s *core) setOrClearSecret(ctx context.Context, key, value string) error {
	p := s.currentPorts()
	if !p.vault.available() {
		return errors.New("secret store is not configured")
	}

	if strings.TrimSpace(value) == "" {
		return p.secrets.DeleteSecret(ctx, key)
	}

	return p.secrets.SetSecret(ctx, key, value)
}
