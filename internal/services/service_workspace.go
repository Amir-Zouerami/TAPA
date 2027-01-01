package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

// maxBackups is how many database backups are kept; older ones are deleted.
const maxBackups = 5

// newID returns a collision-resistant identifier with a readable prefix.
func newID(prefix string) string {
	return prefix + uuid.NewString()
}

// GetWorkspaceSnapshot loads collections, folders, requests, examples, environments,
// bounded history, Schematica instances, and settings.
func (s *WorkspaceDataService) GetWorkspaceSnapshot(ctx context.Context) (domain.WorkspaceSnapshot, error) {
	return s.getWorkspaceSnapshot(ctx)
}

func (s *core) getWorkspaceSnapshot(ctx context.Context) (domain.WorkspaceSnapshot, error) {
	p, err := s.portsFor(ctx)
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	cfg, err := p.settings.GetSettings(ctx)
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	cfg.ProxyMode = cfg.EffectiveProxyMode()

	cols, err := p.workspace.ListCollections(ctx)
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	folders, err := p.workspace.ListFolders(ctx)
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	reqs, err := p.workspace.ListRequests(ctx)
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	examples, err := p.workspace.ListExamples(ctx, "")
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	examples = previewExamples(examples)

	envs, err := p.workspace.ListEnvironments(ctx)
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	hist, err := p.history.ListHistory(ctx, cfg.MaxHistory)
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	instances, err := p.workspace.ListSchematicaInstances(ctx)
	if err != nil {
		return domain.WorkspaceSnapshot{}, err
	}

	return domain.WorkspaceSnapshot{
		StorageBackend:      cfg.StorageBackend,
		Collections:         cols,
		Folders:             folders,
		Requests:            reqs,
		Examples:            examples,
		Environments:        envs,
		History:             hist,
		Settings:            cfg,
		SchematicaInstances: instances,
	}, nil
}

// secretOwners is a point-in-time view of every entity that can own keychain entries.
type secretOwners struct {
	cols    []domain.Collection
	folders []domain.Folder
	reqs    []domain.Request
}

func (s *core) loadSecretOwners(ctx context.Context) (secretOwners, error) {
	cols, err := s.ws(ctx).ListCollections(ctx)
	if err != nil {
		return secretOwners{}, err
	}

	folders, err := s.ws(ctx).ListFolders(ctx)
	if err != nil {
		return secretOwners{}, err
	}

	reqs, err := s.ws(ctx).ListRequests(ctx)
	if err != nil {
		return secretOwners{}, err
	}

	return secretOwners{cols: cols, folders: folders, reqs: reqs}, nil
}

// slotsMissingFrom lists the keychain-backed slots of entities that exist in o but not in after.
func (o secretOwners) slotsMissingFrom(after secretOwners) []secretSlot {
	var slots []secretSlot

	afterCols := idSet(after.cols, func(c *domain.Collection) string { return c.ID })
	for _, c := range o.cols {
		if !afterCols[c.ID] {
			slots = append(slots, collectionSlots(&c, false)...)
		}
	}

	afterFolders := idSet(after.folders, func(f *domain.Folder) string { return f.ID })
	for _, f := range o.folders {
		if !afterFolders[f.ID] {
			slots = append(slots, folderSlots(&f, false)...)
		}
	}

	afterReqs := idSet(after.reqs, func(r *domain.Request) string { return r.ID })
	for _, r := range o.reqs {
		if !afterReqs[r.ID] {
			slots = append(slots, requestSlots(&r, false)...)
		}
	}

	return slots
}

func idSet[T any](items []T, idOf func(*T) string) map[string]bool {
	set := make(map[string]bool, len(items))
	for i := range items {
		set[idOf(&items[i])] = true
	}

	return set
}

// deleteWithSecrets runs del, then removes the keychain entries of every entity it deleted
// (including cascaded ones). The keychain is only touched once the database delete succeeded.
func (s *core) deleteWithSecrets(ctx context.Context, del func() error) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	before, err := s.loadSecretOwners(ctx)
	if err != nil {
		return err
	}

	if err := del(); err != nil {
		return err
	}

	after, err := s.loadSecretOwners(ctx)
	if err != nil {
		return nil // The entity is gone; leftover keychain entries are harmless and logged on the next cleanup.
	}

	tx := s.vlt(ctx).begin()
	tx.releaseAll(before.slotsMissingFrom(after))
	tx.commit(ctx)

	return nil
}

// SaveCollection creates or updates a collection. Secret variables and shared credentials move to the keychain.
func (s *WorkspaceDataService) SaveCollection(ctx context.Context, col domain.Collection) (domain.Collection, error) {
	return s.saveCollection(ctx, col)
}

func (s *core) saveCollection(ctx context.Context, col domain.Collection) (domain.Collection, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if col.ID == "" {
		col.ID = newID("col-")
	}

	prev, err := s.lookupCollection(ctx, col.ID)
	if err != nil {
		return domain.Collection{}, err
	}

	saved, err := withSecretTx(ctx, s.vlt(ctx),
		func(tx *secretTx) error { return tx.sealCollection(ctx, prev, &col) },
		func() (domain.Collection, error) { return s.ws(ctx).SaveCollection(ctx, col) },
	)
	if err == nil {
		s.emitChange(domain.TopicCollections, saved.ID, "saved")
	}

	return saved, err
}

// DeleteCollection removes a collection with its folders and requests, and their keychain entries.
func (s *WorkspaceDataService) DeleteCollection(ctx context.Context, id string) error {
	if err := s.deleteWithSecrets(ctx, func() error { return s.ws(ctx).DeleteCollection(ctx, id) }); err != nil {
		return err
	}

	s.emitChange(domain.TopicCollections, id, "deleted")

	return nil
}

// SaveFolder creates or updates a folder. Shared credentials move to the keychain.
func (s *WorkspaceDataService) SaveFolder(ctx context.Context, folder domain.Folder) (domain.Folder, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if folder.ID == "" {
		folder.ID = newID("fld-")
	}

	prev, err := s.lookupFolder(ctx, folder.ID)
	if err != nil {
		return domain.Folder{}, err
	}

	saved, err := withSecretTx(ctx, s.vlt(ctx),
		func(tx *secretTx) error { return tx.sealFolder(ctx, prev, &folder) },
		func() (domain.Folder, error) { return s.ws(ctx).SaveFolder(ctx, folder) },
	)
	if err == nil {
		s.emitChange(domain.TopicCollections, saved.ID, "saved")
	}

	return saved, err
}

// DeleteFolder removes a folder and the keychain entries of everything it took with it.
func (s *WorkspaceDataService) DeleteFolder(ctx context.Context, id string) error {
	return s.deleteFolder(ctx, id)
}

func (s *core) deleteFolder(ctx context.Context, id string) error {
	if err := s.deleteWithSecrets(ctx, func() error { return s.ws(ctx).DeleteFolder(ctx, id) }); err != nil {
		return err
	}

	s.emitChange(domain.TopicCollections, id, "deleted")

	return nil
}

// SaveRequest creates or updates a request. Secret headers, params, cookies and credentials move to the keychain.
func (s *WorkspaceDataService) SaveRequest(ctx context.Context, req domain.Request) (domain.Request, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if req.ID == "" {
		req.ID = newID("req-")
	}

	prev, err := s.lookupRequest(ctx, req.ID)
	if err != nil {
		return domain.Request{}, err
	}

	saved, err := withSecretTx(ctx, s.vlt(ctx),
		func(tx *secretTx) error { return tx.sealRequest(ctx, prev, &req) },
		func() (domain.Request, error) { return s.ws(ctx).SaveRequest(ctx, req) },
	)
	if err == nil {
		s.emitChange(domain.TopicRequests, saved.ID, "saved")
	}

	return saved, err
}

// DeleteRequest removes a request and its keychain entries.
func (s *WorkspaceDataService) DeleteRequest(ctx context.Context, id string) error {
	if err := s.deleteWithSecrets(ctx, func() error { return s.ws(ctx).DeleteRequest(ctx, id) }); err != nil {
		return err
	}

	s.emitChange(domain.TopicRequests, id, "deleted")

	return nil
}

// SaveExample creates or updates a saved response example.
func (s *WorkspaceDataService) SaveExample(ctx context.Context, ex domain.RequestExample) (domain.RequestExample, error) {
	if ex.ID == "" {
		ex.ID = newID("ex-")
	}

	// The snapshot's request and cookies carry credentials; they are never stored as typed.
	ex = redact.ScrubExampleRequest(ex)

	saved, err := s.ws(ctx).SaveExample(ctx, ex)
	if err == nil {
		s.emitChange(domain.TopicRequests, saved.RequestID, "example_saved")
	}

	return saved, err
}

// DeleteExample removes a saved response example.
func (s *WorkspaceDataService) DeleteExample(ctx context.Context, id string) error {
	if err := s.ws(ctx).DeleteExample(ctx, id); err != nil {
		return err
	}

	s.emitChange(domain.TopicRequests, id, "example_deleted")

	return nil
}

func (s *core) lookupCollection(ctx context.Context, id string) (*domain.Collection, error) {
	if lookup, ok := s.ws(ctx).(ports.EntityLookup); ok {
		return lookup.GetCollection(ctx, id)
	}

	cols, err := s.ws(ctx).ListCollections(ctx)
	if err != nil {
		return nil, err
	}

	found, ok := findByID(cols, id, func(c *domain.Collection) string { return c.ID })
	if !ok {
		return nil, nil
	}

	return &found, nil
}

func (s *core) lookupFolder(ctx context.Context, id string) (*domain.Folder, error) {
	if lookup, ok := s.ws(ctx).(ports.EntityLookup); ok {
		return lookup.GetFolder(ctx, id)
	}

	folders, err := s.ws(ctx).ListFolders(ctx)
	if err != nil {
		return nil, err
	}

	found, ok := findByID(folders, id, func(f *domain.Folder) string { return f.ID })
	if !ok {
		return nil, nil
	}

	return &found, nil
}

func (s *core) lookupRequest(ctx context.Context, id string) (*domain.Request, error) {
	if lookup, ok := s.ws(ctx).(ports.EntityLookup); ok {
		return lookup.GetRequest(ctx, id)
	}

	reqs, err := s.ws(ctx).ListRequests(ctx)
	if err != nil {
		return nil, err
	}

	found, ok := findByID(reqs, id, func(r *domain.Request) string { return r.ID })
	if !ok {
		return nil, nil
	}

	return &found, nil
}

// ExportDatabaseBackup writes a timestamped copy of the workspace database into the TAPA config
// directory's backups folder, keeps only the newest few, and returns the new file's path. The
// backup holds history and any credentials that were not moved to the keychain, so it is private (0600).
func (s *WorkspaceDataService) ExportDatabaseBackup(ctx context.Context) (string, error) {
	backer, ok := s.ws(ctx).(ports.Backuper)
	if !ok {
		return "", fmt.Errorf("the active storage backend does not support backups")
	}

	dataDir, err := s.storage.DataDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(dataDir, "backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}

	path := filepath.Join(dir, "tapa-backup-"+time.Now().UTC().Format("20060102-150405.000000000")+".sqlite")
	if err := backer.BackupTo(ctx, path); err != nil {
		return "", err
	}

	if err := os.Chmod(path, 0o600); err != nil {
		return "", fmt.Errorf("restrict backup permissions: %w", err)
	}

	pruneBackups(dir, maxBackups)

	return path, nil
}

// pruneBackups deletes all but the newest keep backup files in dir. Names embed a UTC timestamp,
// so lexical order is chronological.
func pruneBackups(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	var names []string

	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "tapa-backup-") && strings.HasSuffix(e.Name(), ".sqlite") {
			names = append(names, e.Name())
		}
	}

	sort.Strings(names)

	for len(names) > keep {
		_ = os.Remove(filepath.Join(dir, names[0]))
		names = names[1:]
	}
}

// ListHistory returns the bounded request history, newest first.
func (s *WorkspaceDataService) ListHistory(ctx context.Context) ([]domain.HistoryEntry, error) {
	cfg, err := s.cfg(ctx).GetSettings(ctx)
	if err != nil {
		return nil, err
	}

	return s.hist(ctx).ListHistory(ctx, cfg.MaxHistory)
}

// GetHistoryEntry returns one history entry with its request snapshot and response, which list
// calls leave out.
func (s *WorkspaceDataService) GetHistoryEntry(ctx context.Context, id string) (domain.HistoryEntry, error) {
	return s.hist(ctx).GetHistory(ctx, id)
}

// maxExamplePreviewBytes is how much of a saved example's body travels with the workspace
// snapshot. The full body stays in the store (Schematica push and the mock server read it there).
const maxExamplePreviewBytes = 16 * 1024

// previewExamples cuts example bodies to a preview so one huge saved response does not make every
// workspace refresh megabytes larger. Examples are only ever created from fresh results, never
// re-saved from these previews.
func previewExamples(examples []domain.RequestExample) []domain.RequestExample {
	out := make([]domain.RequestExample, len(examples))

	for i, ex := range examples {
		if len(ex.Body) > maxExamplePreviewBytes {
			cut := maxExamplePreviewBytes
			for cut > 0 && !utf8.RuneStart(ex.Body[cut]) {
				cut--
			}

			ex.Body = fmt.Sprintf("%s\n… [preview: %d of %d bytes]", ex.Body[:cut], cut, len(ex.Body))
		}

		out[i] = ex
	}

	return out
}

// ToggleHistoryPin pins or unpins a history entry so eviction keeps it.
func (s *WorkspaceDataService) ToggleHistoryPin(ctx context.Context, id string) (domain.HistoryEntry, error) {
	entry, err := s.hist(ctx).ToggleHistoryPin(ctx, id)
	if err == nil {
		s.emitChange(domain.TopicHistory, entry.ID, "pinned")
	}

	return entry, err
}

// ClearHistory deletes all unpinned history.
func (s *WorkspaceDataService) ClearHistory(ctx context.Context) error {
	if err := s.hist(ctx).ClearHistory(ctx); err != nil {
		return err
	}

	s.emitChange(domain.TopicHistory, "", "cleared")

	return nil
}

// ListAgentAudit returns recent agent command attempts for display in Settings > Agents (MCP).
// Recording audit rows stays inside the command registry rather than on the web view surface.
func (s *WorkspaceDataService) ListAgentAudit(ctx context.Context, limit int) ([]domain.AgentAuditEntry, error) {
	store, ok := s.cfg(ctx).(ports.AgentAuditStore)
	if !ok {
		return []domain.AgentAuditEntry{}, nil
	}

	return store.ListAgentAudit(ctx, limit)
}

// ListAgentSessions returns live connected IPC/MCP agent sessions for Settings > Agents (MCP).
func (s *WorkspaceDataService) ListAgentSessions() []domain.AgentSession {
	if s.sessions == nil {
		return []domain.AgentSession{}
	}

	return s.sessions.List()
}

// RevealAgentHTTPToken returns the loopback HTTP MCP bearer token kept in the keychain, so Settings
// can fill in a working client snippet after the token was saved (settings only carry a placeholder).
// It is a method of the web view's service, never of the agent command registry.
func (s *WorkspaceDataService) RevealAgentHTTPToken(ctx context.Context) (string, error) {
	return s.vlt(ctx).fetch(ctx, "HTTP MCP bearer token", domain.AgentHTTPTokenSecretKey)
}

// GetAgentHTTPStatus reports whether the loopback HTTP MCP server is running, and why not.
func (s *WorkspaceDataService) GetAgentHTTPStatus() domain.AgentHTTPStatus {
	if s.httpStatus == nil {
		return domain.AgentHTTPStatus{}
	}

	return s.httpStatus.Status()
}

func (s *core) emitChange(topic domain.ChangeTopic, entityID, action string) {
	if s.bus == nil {
		return
	}

	s.bus.Emit(domain.ChangeEvent{
		Topic:    topic,
		EntityID: entityID,
		Action:   action,
	})
}

// GetSettings returns the user's preferences.
func (s *WorkspaceDataService) GetSettings(ctx context.Context) (domain.UserSettings, error) {
	cfg, err := s.cfg(ctx).GetSettings(ctx)
	if err != nil {
		return domain.UserSettings{}, err
	}

	cfg.ProxyMode = cfg.EffectiveProxyMode()

	return cfg, nil
}

// GetSecretStorageStatus reports whether the OS keychain is unavailable and secrets sit in the local fallback file.
func (s *WorkspaceDataService) GetSecretStorageStatus() domain.SecretStorageStatus {
	status, ok := s.sec(context.Background()).(ports.SecretStoreStatus)
	if !ok || !status.Degraded() {
		return domain.SecretStorageStatus{}
	}

	return domain.SecretStorageStatus{
		Degraded: true,
		Message: "The OS keychain is unavailable, so secrets are kept in a local encrypted file whose key is stored beside it: " +
			"it is only as safe as your file permissions. " +
			"Start a Secret Service / keyring daemon (e.g. gnome-keyring or KWallet) to store them in the system keychain.",
	}
}

// SaveSettings persists preferences. The PostgreSQL DSN embeds credentials, so it is stored in the
// OS keychain and only a placeholder is written to the settings database. The keychain is written
// first and rolled back if the settings write fails.
func (s *WorkspaceDataService) SaveSettings(ctx context.Context, settings domain.UserSettings) (domain.UserSettings, error) {
	// The sync revision is bookkeeping owned by the service, never by the UI.
	if current, err := s.cfg(ctx).GetSettings(ctx); err == nil {
		settings.BYOBLastRevision = current.BYOBLastRevision
	}

	if err := normalizeProxySettings(&settings); err != nil {
		return domain.UserSettings{}, err
	}

	dsn := strings.TrimSpace(settings.PostgresDSN)
	httpToken := strings.TrimSpace(settings.Agent.HTTPToken)

	saved, err := withSecretTx(ctx, s.vlt(ctx),
		func(tx *secretTx) error {
			switch {
			case dsn == "":
				tx.scheduleDelete(domain.PostgresDSNSecretKey)
			case dsn != domain.KeychainPlaceholder:
				if err := tx.put(ctx, domain.PostgresDSNSecretKey, dsn); err != nil {
					return fmt.Errorf("store PostgreSQL DSN in keychain: %w", err)
				}

				settings.PostgresDSN = domain.KeychainPlaceholder
			}

			switch {
			case httpToken == "":
				tx.scheduleDelete(domain.AgentHTTPTokenSecretKey)
			case httpToken != domain.KeychainPlaceholder:
				if err := tx.put(ctx, domain.AgentHTTPTokenSecretKey, httpToken); err != nil {
					return fmt.Errorf("store HTTP MCP bearer token in keychain: %w", err)
				}

				settings.Agent.HTTPToken = domain.KeychainPlaceholder
			}

			return nil
		},
		func() (domain.UserSettings, error) { return s.cfg(ctx).SaveSettings(ctx, settings) },
	)
	if err == nil {
		if !settings.Agent.Enabled && s.sessions != nil {
			s.sessions.DisconnectAll()
		}
		s.emitChange(domain.TopicSettings, "", "saved")
	}

	return saved, err
}

// TestPostgresConnection verifies a PostgreSQL DSN (or the stored one when given the placeholder).
func (s *WorkspaceDataService) TestPostgresConnection(ctx context.Context, dsn string) error {
	if strings.TrimSpace(dsn) == domain.KeychainPlaceholder {
		stored, err := s.vlt(ctx).fetch(ctx, "the PostgreSQL DSN", domain.PostgresDSNSecretKey)
		if err != nil {
			return err
		}

		dsn = stored
	}

	return s.storage.TestPostgres(ctx, dsn)
}

// normalizeProxySettings defaults the proxy mode and rejects a custom proxy without a usable URL,
// so a bad value is reported when it is saved rather than on every later request.
func normalizeProxySettings(st *domain.UserSettings) error {
	st.ProxyURL = strings.TrimSpace(st.ProxyURL)
	st.ProxyBypass = strings.TrimSpace(st.ProxyBypass)

	st.ProxyMode = st.EffectiveProxyMode()

	switch st.ProxyMode {
	case domain.ProxySystem:
	case domain.ProxyNone:
	case domain.ProxyCustom:
		if st.ProxyURL == "" {
			return errors.New("enter a proxy URL, or choose \"Use system proxy\" or \"No proxy\"")
		}

		u, err := url.Parse(st.ProxyURL)
		if err != nil || u.Host == "" {
			return errors.New("the proxy URL is not valid (example: http://127.0.0.1:8080)")
		}

		switch u.Scheme {
		case "http", "https", "socks5":
		default:
			return fmt.Errorf("unsupported proxy scheme %q (use http, https or socks5)", u.Scheme)
		}
	default:
		return fmt.Errorf("unknown proxy mode %q", st.ProxyMode)
	}

	return nil
}

// RestoreDatabaseBackup asks the user to choose a backup file, checks it, and queues it to replace
// the current workspace's database the next time TAPA starts. Nothing changes now, and the data it
// replaces is kept as a backup file of its own. It returns a zero outcome when the user cancels.
func (s *WorkspaceDataService) RestoreDatabaseBackup(ctx context.Context) (domain.RestoreOutcome, error) {
	if s.picker == nil {
		return domain.RestoreOutcome{}, errors.New("choosing a file is not available in this environment")
	}

	stager, ok := s.ws(ctx).(ports.RestoreStager)
	if !ok {
		return domain.RestoreOutcome{}, errors.New("the active storage backend cannot be restored from a backup file")
	}

	path, err := s.picker.PickFile(ctx, "Choose a TAPA backup to restore", []string{"sqlite"})
	if err != nil {
		return domain.RestoreOutcome{}, err
	}

	if path == "" {
		return domain.RestoreOutcome{}, nil
	}

	if err := stager.StageRestore(ctx, path); err != nil {
		return domain.RestoreOutcome{}, err
	}

	return domain.RestoreOutcome{Staged: true, File: path}, nil
}
