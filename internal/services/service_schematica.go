package services

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

func schematicaTokenKey(instanceID string) string {
	return "schematica:" + instanceID + ":token"
}

// SaveSchematicaInstance stores a Schematica connection. The API token goes to the keychain; an
// empty token keeps the stored one. The save fails when the token cannot be stored, so an instance
// never looks healthy while its calls would run unauthenticated.
func (s *SyncService) SaveSchematicaInstance(ctx context.Context, inst domain.SchematicaInstance, token string) (domain.SchematicaInstance, error) {
	if err := validateHTTPURL(inst.BaseURL, "Schematica URL"); err != nil {
		return domain.SchematicaInstance{}, err
	}

	if inst.ID == "" {
		inst.ID = newID("sch-")
	}

	tx := s.vlt(ctx).begin()

	if token != "" {
		if err := tx.put(ctx, schematicaTokenKey(inst.ID), token); err != nil {
			return domain.SchematicaInstance{}, fmt.Errorf("store Schematica token in keychain: %w", err)
		}
	} else {
		// Editing an instance without retyping its token must still health-check with the stored one.
		stored, err := s.schematicaToken(ctx, inst.ID)
		if err != nil {
			return domain.SchematicaInstance{}, err
		}

		token = stored
	}

	healthy, healthErr := s.schematica.CheckHealth(ctx, inst.BaseURL, token)
	inst.Healthy = healthy
	inst.HealthError = ""

	if healthErr != nil {
		inst.HealthError = healthErr.Error()
	}

	saved, err := s.ws(ctx).SaveSchematicaInstance(ctx, inst)
	if err != nil {
		tx.rollback(ctx)
		return domain.SchematicaInstance{}, err
	}

	tx.commit(ctx)

	return saved, nil
}

// DeleteSchematicaInstance removes the instance and its token, and unlinks collections that pointed at it.
func (s *SyncService) DeleteSchematicaInstance(ctx context.Context, id string) error {
	if err := s.ws(ctx).DeleteSchematicaInstance(ctx, id); err != nil {
		return err
	}

	tx := s.vlt(ctx).begin()
	tx.scheduleDelete(schematicaTokenKey(id))
	tx.commit(ctx)

	return s.unlinkSchematicaCollections(ctx, id)
}

func (s *core) unlinkSchematicaCollections(ctx context.Context, instanceID string) error {
	cols, err := s.ws(ctx).ListCollections(ctx)
	if err != nil {
		return err
	}

	for _, c := range cols {
		if c.SchematicaInstanceID != instanceID {
			continue
		}

		c.SchematicaInstanceID = ""
		c.SchematicaProjectID = ""
		c.SyncMode = ""

		if _, err := s.saveCollection(ctx, c); err != nil {
			return err
		}
	}

	return nil
}

// ListSchematicaProjects lists the API projects of a Schematica instance.
func (s *SyncService) ListSchematicaProjects(ctx context.Context, instanceID string) ([]domain.SchematicaProject, error) {
	inst, token, err := s.findSchematica(ctx, instanceID)
	if err != nil {
		return nil, err
	}

	return s.schematica.ListProjects(ctx, inst.BaseURL, token)
}

// PullSchematicaProject imports (or refreshes) a Schematica project as a collection. Pulling the
// same project again updates the linked collection in place: folders, requests and the server
// environment are matched with the existing ones instead of being duplicated, and local scripts,
// auth and variables survive.
func (s *SyncService) PullSchematicaProject(ctx context.Context, instanceID string, projectID string) (domain.Collection, error) {
	inst, token, err := s.findSchematica(ctx, instanceID)
	if err != nil {
		return domain.Collection{}, err
	}

	col, folders, reqs, env, err := s.schematica.PullProjectContract(ctx, inst.BaseURL, projectID, token)
	if err != nil {
		return domain.Collection{}, err
	}

	col.SchematicaInstanceID = instanceID
	col.SchematicaProjectID = projectID
	col.SyncMode = domain.SchematicaManual

	b := ports.WorkspaceBundle{Collections: []domain.Collection{col}, Folders: folders, Requests: reqs}
	if env != nil {
		b.Environments = []domain.Environment{*env}
	}

	ensureBundleIDs(&b)
	s.setImportWarnings(sanitizeUntrusted(&b))

	ix, err := s.loadLocalIndex(ctx)
	if err != nil {
		return domain.Collection{}, err
	}

	orphans := alignWithExisting(&b, ix, instanceID, projectID)
	clearLeftoverRedactions(&b)

	if err := s.saveBundle(ctx, b); err != nil {
		return domain.Collection{}, err
	}

	s.removeEmptyFolders(ctx, orphans)

	inst.LastSyncedAt = time.Now().UTC()
	inst.Healthy = true
	inst.HealthError = ""

	if _, err := s.ws(ctx).SaveSchematicaInstance(ctx, inst); err != nil {
		return b.Collections[0], err
	}

	return b.Collections[0], nil
}

// alignWithExisting rewrites the freshly parsed bundle so it updates the collection already linked
// to this project: same collection/folder/request/environment IDs, local customizations kept. It
// returns the IDs of previously imported folders that the contract no longer contains.
func alignWithExisting(b *ports.WorkspaceBundle, ix localIndex, instanceID, projectID string) []string {
	existing, found := linkedCollection(ix, instanceID, projectID)

	reuseEnvironment(b, ix)

	if !found {
		return nil
	}

	col := &b.Collections[0]
	col.ID = existing.ID
	col.Variables = existing.Variables
	col.SharedAuth = existing.SharedAuth
	col.SharedHeaders = existing.SharedHeaders
	col.Position = existing.Position

	folderIDs, orphans := reuseFolders(b, ix, existing.ID)
	reuseRequests(b, ix, existing.ID, folderIDs)

	return orphans
}

func linkedCollection(ix localIndex, instanceID, projectID string) (domain.Collection, bool) {
	var best domain.Collection

	found := false

	for _, c := range ix.cols {
		if c.SchematicaInstanceID != instanceID || c.SchematicaProjectID != projectID {
			continue
		}

		// Map iteration is random; pick the lowest ID so the choice is stable.
		if !found || c.ID < best.ID {
			best, found = c, true
		}
	}

	return best, found
}

// reuseEnvironment gives the pulled server environment the ID of the local one with the same name
// and keeps the local values of variables that already exist there.
func reuseEnvironment(b *ports.WorkspaceBundle, ix localIndex) {
	if len(b.Environments) == 0 {
		return
	}

	env := &b.Environments[0]

	var match *domain.Environment

	for _, e := range ix.envs {
		if e.Name == env.Name && !e.IsGlobal && (match == nil || e.ID < match.ID) {
			e := e
			match = &e
		}
	}

	if match == nil {
		return
	}

	env.ID = match.ID
	env.IsGlobal = match.IsGlobal

	merged := cloneKVs(match.Variables)
	have := make(map[string]bool, len(merged))

	for _, v := range merged {
		have[v.Key] = true
	}

	for _, v := range env.Variables {
		if !have[v.Key] {
			merged = append(merged, v)
		}
	}

	env.Variables = merged
}

// reuseFolders maps pulled folders onto existing ones by (parent, name). It returns the pulled ->
// final ID map and the existing folders the contract no longer has.
func reuseFolders(b *ports.WorkspaceBundle, ix localIndex, collectionID string) (map[string]string, []string) {
	type folderKey struct{ parent, name string }

	existing := make(map[folderKey]domain.Folder)

	for _, f := range ix.folders {
		if f.CollectionID != collectionID {
			continue
		}

		k := folderKey{f.ParentID, f.Name}
		if cur, ok := existing[k]; !ok || f.ID < cur.ID {
			existing[k] = f
		}
	}

	idMap := make(map[string]string, len(b.Folders))
	matched := make(map[string]bool)

	for i := range b.Folders {
		f := &b.Folders[i]
		pulledID := f.ID

		f.CollectionID = collectionID
		f.ParentID = idMap[f.ParentID]

		if old, ok := existing[folderKey{f.ParentID, f.Name}]; ok {
			f.ID = old.ID
			f.SharedAuth = old.SharedAuth
			f.SharedHeaders = old.SharedHeaders
			f.Position = old.Position
			matched[old.ID] = true
		}

		idMap[pulledID] = f.ID
	}

	var orphans []string

	for _, old := range existing {
		if !matched[old.ID] {
			orphans = append(orphans, old.ID)
		}
	}

	return idMap, orphans
}

// reuseRequests matches pulled requests with local ones (endpoint ID first, then method + URL, each
// local request used at most once) and keeps what the user added locally.
func reuseRequests(b *ports.WorkspaceBundle, ix localIndex, collectionID string, folderIDs map[string]string) {
	var local []domain.Request

	for _, r := range ix.reqs {
		if r.CollectionID == collectionID {
			local = append(local, r)
		}
	}

	sortRequestsByID(local)

	used := make(map[string]bool, len(local))

	match := func(accept func(domain.Request) bool) (domain.Request, bool) {
		for _, r := range local {
			if !used[r.ID] && accept(r) {
				used[r.ID] = true
				return r, true
			}
		}

		return domain.Request{}, false
	}

	for i := range b.Requests {
		r := &b.Requests[i]
		r.CollectionID = collectionID
		r.FolderID = folderIDs[r.FolderID]

		old, ok := domain.Request{}, false
		if r.SchematicaEndpointID != "" {
			old, ok = match(func(c domain.Request) bool { return c.SchematicaEndpointID == r.SchematicaEndpointID })
		}

		if !ok {
			old, ok = match(func(c domain.Request) bool { return c.Method == r.Method && c.URL == r.URL })
		}

		if !ok {
			continue
		}

		r.ID = old.ID
		r.PreRequestScript = old.PreRequestScript
		r.TestScript = old.TestScript
		r.Auth = old.Auth
		r.Position = old.Position
	}
}

func sortRequestsByID(reqs []domain.Request) {
	sort.Slice(reqs, func(i, j int) bool { return reqs[i].ID < reqs[j].ID })
}

// removeEmptyFolders deletes the listed folders when no request refers to them any more.
func (s *core) removeEmptyFolders(ctx context.Context, folderIDs []string) {
	if len(folderIDs) == 0 {
		return
	}

	reqs, err := s.ws(ctx).ListRequests(ctx)
	if err != nil {
		return
	}

	inUse := make(map[string]bool)
	for _, r := range reqs {
		inUse[r.FolderID] = true
	}

	for _, id := range folderIDs {
		if !inUse[id] {
			_ = s.deleteFolder(ctx, id)
		}
	}
}

// PreviewSchematicaDiff compares an existing local collection against a remote Schematica
// project contract to show added, modified, or removed endpoints before pulling.
func (s *SyncService) PreviewSchematicaDiff(ctx context.Context, instanceID, projectID, collectionID string) ([]domain.ContractDiffEntry, error) {
	inst, token, err := s.findSchematica(ctx, instanceID)
	if err != nil {
		return nil, err
	}

	_, _, remoteReqs, _, err := s.schematica.PullProjectContract(ctx, inst.BaseURL, projectID, token)
	if err != nil {
		return nil, err
	}

	allLocal, err := s.ws(ctx).ListRequests(ctx)
	if err != nil {
		return nil, err
	}

	var localReqs []domain.Request

	for _, r := range allLocal {
		if r.CollectionID == collectionID {
			localReqs = append(localReqs, r)
		}
	}

	return s.schematica.DiffRequests(localReqs, remoteReqs), nil
}

// schematicaEndpoint identifies the remote target of a linked request.
type schematicaEndpoint struct {
	instance   domain.SchematicaInstance
	token      string
	projectID  string
	endpointID string
}

func (s *core) resolveSchematicaEndpoint(ctx context.Context, collectionID, requestID string) (schematicaEndpoint, error) {
	col, err := s.lookupCollection(ctx, collectionID)
	if err != nil {
		return schematicaEndpoint{}, err
	}

	if col == nil || col.SchematicaInstanceID == "" || col.SchematicaProjectID == "" {
		return schematicaEndpoint{}, errors.New("collection is not linked to a Schematica project")
	}

	inst, token, err := s.findSchematica(ctx, col.SchematicaInstanceID)
	if err != nil {
		return schematicaEndpoint{}, err
	}

	endpointID := requestID

	req, err := s.lookupRequest(ctx, requestID)
	if err != nil {
		return schematicaEndpoint{}, err
	}

	if req != nil && req.SchematicaEndpointID != "" {
		endpointID = req.SchematicaEndpointID
	}

	return schematicaEndpoint{instance: inst, token: token, projectID: col.SchematicaProjectID, endpointID: endpointID}, nil
}

// PushSchematicaExample uploads a saved response example back to its linked Schematica endpoint.
func (s *SyncService) PushSchematicaExample(ctx context.Context, collectionID, requestID, exampleID string) error {
	ep, err := s.resolveSchematicaEndpoint(ctx, collectionID, requestID)
	if err != nil {
		return err
	}

	examples, err := s.ws(ctx).ListExamples(ctx, requestID)
	if err != nil {
		return err
	}

	ex, ok := findByID(examples, exampleID, func(e *domain.RequestExample) string { return e.ID })
	if !ok {
		return fmt.Errorf("example %q not found", exampleID)
	}

	return s.schematica.PushExampleFeedback(ctx, ep.instance.BaseURL, ep.projectID, ep.endpointID, ep.token, ex)
}

// ListSchematicaNotes lists the notes on the Schematica endpoint linked to a request.
func (s *SyncService) ListSchematicaNotes(ctx context.Context, collectionID, requestID string) ([]domain.SchematicaNote, error) {
	ep, err := s.resolveSchematicaEndpoint(ctx, collectionID, requestID)
	if err != nil {
		return nil, err
	}

	return s.schematica.ListNotes(ctx, ep.instance.BaseURL, ep.projectID, ep.endpointID, ep.token)
}

// PostSchematicaNote adds a note to the Schematica endpoint linked to a request.
func (s *SyncService) PostSchematicaNote(ctx context.Context, collectionID, requestID, body string) (domain.SchematicaNote, error) {
	ep, err := s.resolveSchematicaEndpoint(ctx, collectionID, requestID)
	if err != nil {
		return domain.SchematicaNote{}, err
	}

	return s.schematica.PostNote(ctx, ep.instance.BaseURL, ep.projectID, ep.endpointID, ep.token, body)
}

func (s *core) schematicaToken(ctx context.Context, instanceID string) (string, error) {
	p := s.currentPorts()
	if !p.vault.available() {
		return "", nil
	}

	token, err := p.secrets.GetSecret(ctx, schematicaTokenKey(instanceID))
	if errors.Is(err, ports.ErrSecretNotFound) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("read Schematica token from the keychain: %w", err)
	}

	return token, nil
}

func (s *core) findSchematica(ctx context.Context, instanceID string) (domain.SchematicaInstance, string, error) {
	instances, err := s.ws(ctx).ListSchematicaInstances(ctx)
	if err != nil {
		return domain.SchematicaInstance{}, "", err
	}

	inst, ok := findByID(instances, instanceID, func(i *domain.SchematicaInstance) string { return i.ID })
	if !ok {
		return domain.SchematicaInstance{}, "", fmt.Errorf("schematica instance %q not found", instanceID)
	}

	token, err := s.schematicaToken(ctx, inst.ID)
	if err != nil {
		return domain.SchematicaInstance{}, "", err
	}

	return inst, token, nil
}
