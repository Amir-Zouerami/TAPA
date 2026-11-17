package services

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// maxImportWarnings bounds the warning list a single import can produce.
const maxImportWarnings = 50

// localIndex holds the current local entities by ID so merges are O(1) per entity.
type localIndex struct {
	cols    map[string]domain.Collection
	folders map[string]domain.Folder
	reqs    map[string]domain.Request
	envs    map[string]domain.Environment
}

func (s *core) loadLocalIndex(ctx context.Context) (localIndex, error) {
	owners, err := s.loadSecretOwners(ctx)
	if err != nil {
		return localIndex{}, err
	}

	envs, err := s.ws(ctx).ListEnvironments(ctx)
	if err != nil {
		return localIndex{}, err
	}

	ix := localIndex{
		cols:    make(map[string]domain.Collection, len(owners.cols)),
		folders: make(map[string]domain.Folder, len(owners.folders)),
		reqs:    make(map[string]domain.Request, len(owners.reqs)),
		envs:    make(map[string]domain.Environment, len(envs)),
	}

	for _, c := range owners.cols {
		ix.cols[c.ID] = c
	}

	for _, f := range owners.folders {
		ix.folders[f.ID] = f
	}

	for _, r := range owners.reqs {
		ix.reqs[r.ID] = r
	}

	for _, e := range envs {
		ix.envs[e.ID] = e
	}

	return ix, nil
}

// importWarnings collects what an import changed or refused, for GetImportWarnings.
type importWarnings struct {
	items []string
	extra int
}

func (w *importWarnings) addf(format string, args ...any) {
	if len(w.items) >= maxImportWarnings {
		w.extra++
		return
	}

	w.items = append(w.items, fmt.Sprintf(format, args...))
}

func (w *importWarnings) list() []string {
	out := append([]string(nil), w.items...)
	if w.extra > 0 {
		out = append(out, fmt.Sprintf("... and %d more", w.extra))
	}

	return out
}

// GetImportWarnings returns what the most recent import, archive import or sync pull removed or
// refused (local file paths and external secret references that the user did not author here).
func (s *ImportExportService) GetImportWarnings() []string {
	s.warnMu.Lock()
	defer s.warnMu.Unlock()

	return append([]string(nil), s.lastImportWarnings...)
}

func (s *core) setImportWarnings(warnings []string) {
	s.warnMu.Lock()
	s.lastImportWarnings = warnings
	s.warnMu.Unlock()

	for _, w := range warnings {
		slog.Warn("untrusted bundle sanitized", "detail", w)
	}
}

// appendImportWarnings adds to the warnings of the import that just ran.
func (s *core) appendImportWarnings(extra []string) {
	if len(extra) == 0 {
		return
	}

	s.warnMu.Lock()
	s.lastImportWarnings = append(s.lastImportWarnings, extra...)
	s.warnMu.Unlock()

	for _, w := range extra {
		slog.Warn("untrusted bundle sanitized", "detail", w)
	}
}

// sanitizeUntrusted removes what a foreign bundle must never be able to do on this machine: read
// local files (form-data/binary bodies, TLS material) or pull secrets from Vault, 1Password or AWS
// on the user's behalf. External references become the redaction marker, so a merge with the local
// copy of the same entity restores whatever the user wrote themselves. Nothing is blocked wholesale.
func sanitizeUntrusted(b *ports.WorkspaceBundle) []string {
	var w importWarnings

	for i := range b.Collections {
		c := &b.Collections[i]
		c.Variables = stripExternalRefs(cloneKVs(c.Variables), "collection "+quote(c.Name), &w)
	}

	for i := range b.Environments {
		e := &b.Environments[i]
		e.Variables = stripExternalRefs(cloneKVs(e.Variables), "environment "+quote(e.Name), &w)
	}

	for i := range b.Requests {
		sanitizeRequestPaths(&b.Requests[i], &w)
	}

	return w.list()
}

func quote(name string) string {
	return fmt.Sprintf("%q", name)
}

func stripExternalRefs(items []domain.KeyValue, owner string, w *importWarnings) []domain.KeyValue {
	for i := range items {
		if domain.IsExternalSecretRef(items[i].Value) {
			w.addf("%s: removed external secret reference from variable %q", owner, items[i].Key)
			items[i].Value = domain.RedactedPlaceholder
		}
	}

	return items
}

func sanitizeRequestPaths(r *domain.Request, w *importWarnings) {
	owner := "request " + quote(r.Name)

	clear := func(field string, path *string) {
		if *path == "" {
			return
		}

		w.addf("%s: removed local file path from %s", owner, field)
		*path = ""
	}

	// A foreign request must not route traffic through someone else's proxy or switch certificate
	// verification off. Existing local requests get their own transport settings back on merge.
	clear("proxy URL", &r.ProxyURL)

	r.VerifySSL = true

	if strings.TrimSpace(r.PreRequestScript) != "" || strings.TrimSpace(r.TestScript) != "" {
		w.addf("%s: contains scripts that run when it is sent; review them before sending", owner)
	}

	clear("binary body", &r.BinaryFilePath)
	clear("CA certificate", &r.CACertPath)
	clear("client certificate", &r.ClientCertPath)
	clear("client key", &r.ClientKeyPath)

	if len(r.FormData) == 0 {
		return
	}

	r.FormData = append([]domain.MultipartField(nil), r.FormData...)
	for i := range r.FormData {
		clear("form-data file "+quote(r.FormData[i].Key), &r.FormData[i].FilePath)
	}
}

// merge* restore what the redacted remote copy cannot carry from the matching local entity.

func (ix localIndex) mergeCollection(remote domain.Collection) domain.Collection {
	local, ok := ix.cols[remote.ID]
	if !ok {
		return remote
	}

	remote.SharedAuth = mergeAuthSecrets(local.SharedAuth, remote.SharedAuth)
	remote.SharedHeaders = mergeRedactedKV(local.SharedHeaders, remote.SharedHeaders)
	remote.Variables = mergeRedactedVars(local.Variables, remote.Variables)

	return remote
}

func (ix localIndex) mergeFolder(remote domain.Folder) domain.Folder {
	local, ok := ix.folders[remote.ID]
	if !ok {
		return remote
	}

	remote.SharedAuth = mergeAuthSecrets(local.SharedAuth, remote.SharedAuth)
	remote.SharedHeaders = mergeRedactedKV(local.SharedHeaders, remote.SharedHeaders)

	return remote
}

func (ix localIndex) mergeRequest(remote domain.Request) domain.Request {
	local, ok := ix.reqs[remote.ID]
	if !ok {
		return remote
	}

	remote.Auth = mergeAuthSecrets(local.Auth, remote.Auth)
	remote.Headers = mergeRedactedKV(local.Headers, remote.Headers)
	remote.QueryParams = mergeRedactedKV(local.QueryParams, remote.QueryParams)
	remote.Cookies = mergeRedactedKV(local.Cookies, remote.Cookies)

	return restoreLocalPaths(local, remote)
}

func (ix localIndex) mergeEnvironment(remote domain.Environment) domain.Environment {
	local, ok := ix.envs[remote.ID]
	if !ok {
		return remote
	}

	remote.Variables = mergeRedactedVars(local.Variables, remote.Variables)

	return remote
}

// restoreLocalPaths keeps the user's own file paths after the remote copy had its paths stripped.
func restoreLocalPaths(local, remote domain.Request) domain.Request {
	// Transport security settings are local choices; a synced copy never changes them.
	remote.VerifySSL = local.VerifySSL

	if remote.ProxyURL == "" {
		remote.ProxyURL = local.ProxyURL
	}

	if remote.BinaryFilePath == "" {
		remote.BinaryFilePath = local.BinaryFilePath
	}

	if remote.CACertPath == "" {
		remote.CACertPath = local.CACertPath
	}

	if remote.ClientCertPath == "" {
		remote.ClientCertPath = local.ClientCertPath
	}

	if remote.ClientKeyPath == "" {
		remote.ClientKeyPath = local.ClientKeyPath
	}

	localPaths := make(map[string]string, len(local.FormData))
	for _, f := range local.FormData {
		localPaths[f.ID] = f.FilePath
	}

	if len(remote.FormData) > 0 {
		remote.FormData = append([]domain.MultipartField(nil), remote.FormData...)
		for i := range remote.FormData {
			if remote.FormData[i].FilePath == "" && remote.FormData[i].FieldType == "file" {
				remote.FormData[i].FilePath = localPaths[remote.FormData[i].ID]
			}
		}
	}

	return remote
}

// mergeAuthSecrets fills credentials the redacted remote auth left empty from the local auth.
func mergeAuthSecrets(local, remote domain.AuthConfig) domain.AuthConfig {
	if local.Type != remote.Type {
		return remote
	}

	localFields := local.SecretFields()

	for i, field := range remote.SecretFields() {
		// Only the redaction marker means "keep the local secret"; an empty remote field is a
		// credential that was cleared on the other side and must stay cleared.
		if *field.Value == domain.RedactedPlaceholder {
			*field.Value = *localFields[i].Value
		}
	}

	return remote
}

// restoreRedacted returns the local item a redacted remote item stands for. Matching prefers the
// stable item ID and falls back to the (case-insensitive when ci) key.
func restoreRedacted(remote domain.KeyValue, byID map[string]domain.KeyValue, byKey map[string]domain.KeyValue, ci bool) (domain.KeyValue, bool) {
	if remote.ID != "" {
		if l, ok := byID[remote.ID]; ok && l.Key == remote.Key {
			return l, true
		}
	}

	key := remote.Key
	if ci {
		key = strings.ToLower(key)
	}

	l, ok := byKey[key]

	return l, ok
}

func indexKVs(local []domain.KeyValue, ci bool) (map[string]domain.KeyValue, map[string]domain.KeyValue) {
	byID := make(map[string]domain.KeyValue, len(local))
	byKey := make(map[string]domain.KeyValue, len(local))

	for _, l := range local {
		if l.ID != "" {
			byID[l.ID] = l
		}

		key := l.Key
		if ci {
			key = strings.ToLower(key)
		}

		if _, exists := byKey[key]; !exists {
			byKey[key] = l
		}
	}

	return byID, byKey
}

// adoptLocal copies the local value into remote. A keychain placeholder only means something
// together with the item ID it was stored under, so the ID comes along.
func adoptLocal(remote, local domain.KeyValue) domain.KeyValue {
	remote.Value = local.Value
	if local.Value == domain.KeychainPlaceholder {
		remote.ID = local.ID
	}

	return remote
}

func mergeRedactedKV(local, remote []domain.KeyValue) []domain.KeyValue {
	byID, byKey := indexKVs(local, true)
	out := make([]domain.KeyValue, len(remote))

	for i, r := range remote {
		if r.Value == domain.RedactedPlaceholder {
			if l, ok := restoreRedacted(r, byID, byKey, true); ok {
				r = adoptLocal(r, l)
			}
		}

		out[i] = r
	}

	return out
}

func mergeRedactedVars(local, remote []domain.KeyValue) []domain.KeyValue {
	byID, byKey := indexKVs(local, false)
	out := make([]domain.KeyValue, len(remote))

	for i, r := range remote {
		// ScrubVariables also redacts non-secret variables with sensitive names (e.g. "api-key"),
		// so restore any redacted placeholder, not only the ones flagged secret.
		if (r.IsSecret && r.Value == "") || r.Value == domain.RedactedPlaceholder {
			if l, ok := restoreRedacted(r, byID, byKey, false); ok {
				r = adoptLocal(r, l)
			}
		}

		out[i] = r
	}

	return out
}

// clearLeftoverRedactions turns redaction markers that found no local value to restore into empty,
// disabled entries, so a marker is never sent on the wire as if it were real data.
func clearLeftoverRedactions(b *ports.WorkspaceBundle) {
	for i := range b.Collections {
		c := &b.Collections[i]
		c.SharedHeaders = clearKVMarkers(c.SharedHeaders)
		c.Variables = clearKVMarkers(c.Variables)
		clearAuthMarkers(&c.SharedAuth)
	}

	for i := range b.Folders {
		f := &b.Folders[i]
		f.SharedHeaders = clearKVMarkers(f.SharedHeaders)
		clearAuthMarkers(&f.SharedAuth)
	}

	for i := range b.Requests {
		r := &b.Requests[i]
		r.Headers = clearKVMarkers(r.Headers)
		r.QueryParams = clearKVMarkers(r.QueryParams)
		r.PathParams = clearKVMarkers(r.PathParams)
		r.Cookies = clearKVMarkers(r.Cookies)
		clearAuthMarkers(&r.Auth)
	}

	for i := range b.Environments {
		b.Environments[i].Variables = clearKVMarkers(b.Environments[i].Variables)
	}
}

func clearKVMarkers(items []domain.KeyValue) []domain.KeyValue {
	if len(items) == 0 {
		return items
	}

	out := cloneKVs(items)
	for i := range out {
		// Secret entries are handled when sealing: a marker with no keychain entry becomes empty.
		if out[i].Value == domain.RedactedPlaceholder && !out[i].IsSecret {
			out[i].Value = ""
			out[i].Enabled = false
		}
	}

	return out
}

func clearAuthMarkers(auth *domain.AuthConfig) {
	for _, field := range auth.SecretFields() {
		if *field.Value == domain.RedactedPlaceholder {
			*field.Value = ""
		}
	}
}

// ensureBundleIDs gives entities without an ID one, since keychain entries are keyed by entity ID.
func ensureBundleIDs(b *ports.WorkspaceBundle) {
	for i := range b.Collections {
		if b.Collections[i].ID == "" {
			b.Collections[i].ID = newID("col-")
		}
	}

	for i := range b.Folders {
		if b.Folders[i].ID == "" {
			b.Folders[i].ID = newID("fld-")
		}
	}

	for i := range b.Requests {
		if b.Requests[i].ID == "" {
			b.Requests[i].ID = newID("req-")
		}
	}

	for i := range b.Environments {
		if b.Environments[i].ID == "" {
			b.Environments[i].ID = newID("env-")
		}
	}
}

// importUntrustedBundle applies a bundle that came from outside (archive, sync server): sanitize,
// merge with local secrets of same-ID entities, drop leftover markers, then save atomically.
func (s *core) importUntrustedBundle(ctx context.Context, b ports.WorkspaceBundle) error {
	ensureBundleIDs(&b)
	s.setImportWarnings(sanitizeUntrusted(&b))

	ix, err := s.loadLocalIndex(ctx)
	if err != nil {
		return err
	}

	for i := range b.Collections {
		b.Collections[i] = ix.mergeCollection(b.Collections[i])
	}

	for i := range b.Folders {
		b.Folders[i] = ix.mergeFolder(b.Folders[i])
	}

	for i := range b.Requests {
		b.Requests[i] = ix.mergeRequest(b.Requests[i])
	}

	for i := range b.Environments {
		b.Environments[i] = ix.mergeEnvironment(b.Environments[i])
	}

	clearLeftoverRedactions(&b)

	return s.saveBundle(ctx, b)
}

// saveBundle persists entities together: secrets move to the keychain first (with an undo trail),
// then the database write happens atomically when the store supports it. When it does not, entities
// created by a failed write are deleted again, so no half-imported collection is left behind.
func (s *core) saveBundle(ctx context.Context, b ports.WorkspaceBundle) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	ix, err := s.loadLocalIndex(ctx)
	if err != nil {
		return err
	}

	tx := s.vlt(ctx).begin()

	if err := sealBundle(ctx, tx, &b, ix); err != nil {
		tx.rollback(ctx)
		return err
	}

	if err := s.writeBundle(ctx, b, ix); err != nil {
		tx.rollback(ctx)
		return err
	}

	tx.commit(ctx)

	if len(b.Collections) > 0 || len(b.Folders) > 0 {
		s.emitChange(domain.TopicCollections, "", "bundle_saved")
	}
	if len(b.Requests) > 0 {
		s.emitChange(domain.TopicRequests, "", "bundle_saved")
	}
	if len(b.Environments) > 0 {
		s.emitChange(domain.TopicEnvironments, "", "bundle_saved")
	}

	return nil
}

func sealBundle(ctx context.Context, tx *secretTx, b *ports.WorkspaceBundle, ix localIndex) error {
	for i := range b.Collections {
		c := &b.Collections[i]
		if err := tx.sealCollection(ctx, ptrIfPresent(ix.cols, c.ID), c); err != nil {
			return err
		}
	}

	for i := range b.Folders {
		f := &b.Folders[i]
		if err := tx.sealFolder(ctx, ptrIfPresent(ix.folders, f.ID), f); err != nil {
			return err
		}
	}

	for i := range b.Requests {
		r := &b.Requests[i]
		if err := tx.sealRequest(ctx, ptrIfPresent(ix.reqs, r.ID), r); err != nil {
			return err
		}
	}

	for i := range b.Environments {
		e := &b.Environments[i]
		if err := tx.sealEnvironment(ctx, ptrIfPresent(ix.envs, e.ID), e); err != nil {
			return err
		}
	}

	return nil
}

func ptrIfPresent[T any](m map[string]T, id string) *T {
	v, ok := m[id]
	if !ok {
		return nil
	}

	return &v
}

func (s *core) writeBundle(ctx context.Context, b ports.WorkspaceBundle, ix localIndex) error {
	if saver, ok := s.ws(ctx).(ports.BundleSaver); ok {
		return saver.SaveBundle(ctx, b)
	}

	var undo []func()

	fail := func(err error) error {
		for i := len(undo) - 1; i >= 0; i-- {
			undo[i]()
		}

		return err
	}

	for i := range b.Collections {
		saved, err := s.ws(ctx).SaveCollection(ctx, b.Collections[i])
		if err != nil {
			return fail(err)
		}

		b.Collections[i] = saved

		if _, existed := ix.cols[saved.ID]; !existed {
			id := saved.ID
			undo = append(undo, func() { _ = s.ws(ctx).DeleteCollection(ctx, id) })
		}
	}

	for i := range b.Folders {
		saved, err := s.ws(ctx).SaveFolder(ctx, b.Folders[i])
		if err != nil {
			return fail(err)
		}

		if _, existed := ix.folders[saved.ID]; !existed {
			id := saved.ID
			undo = append(undo, func() { _ = s.ws(ctx).DeleteFolder(ctx, id) })
		}
	}

	for i := range b.Requests {
		saved, err := s.ws(ctx).SaveRequest(ctx, b.Requests[i])
		if err != nil {
			return fail(err)
		}

		if _, existed := ix.reqs[saved.ID]; !existed {
			id := saved.ID
			undo = append(undo, func() { _ = s.ws(ctx).DeleteRequest(ctx, id) })
		}
	}

	for i := range b.Environments {
		saved, err := s.ws(ctx).SaveEnvironment(ctx, b.Environments[i])
		if err != nil {
			return fail(err)
		}

		if _, existed := ix.envs[saved.ID]; !existed {
			id := saved.ID
			undo = append(undo, func() { _ = s.ws(ctx).DeleteEnvironment(ctx, id) })
		}
	}

	return nil
}
