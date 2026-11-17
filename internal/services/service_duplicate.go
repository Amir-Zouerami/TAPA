package services

import (
	"context"
	"fmt"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// copySuffix marks the duplicated root of a copy.
const copySuffix = " (copy)"

// DuplicateRequest copies a request, including its keychain-backed secrets, next to the original.
func (s *WorkspaceDataService) DuplicateRequest(ctx context.Context, id string) (domain.Request, error) {
	src, err := s.lookupRequest(ctx, id)
	if err != nil {
		return domain.Request{}, err
	}

	if src == nil {
		return domain.Request{}, fmt.Errorf("request %q not found", id)
	}

	all, err := s.ws(ctx).ListRequests(ctx)
	if err != nil {
		return domain.Request{}, err
	}

	dup := s.cloneRequest(ctx, *src)
	dup.ID = newID("req-")
	dup.Name += copySuffix
	dup.Position = nextRequestPosition(all, dup.CollectionID, dup.FolderID)

	if err := s.saveBundle(ctx, ports.WorkspaceBundle{Requests: []domain.Request{dup}}); err != nil {
		return domain.Request{}, err
	}

	return s.reloadRequest(ctx, dup.ID)
}

// DuplicateFolder copies a folder with everything inside it (sub-folders and requests) next to the
// original, secrets included.
func (s *WorkspaceDataService) DuplicateFolder(ctx context.Context, id string) (domain.Folder, error) {
	src, err := s.lookupFolder(ctx, id)
	if err != nil {
		return domain.Folder{}, err
	}

	if src == nil {
		return domain.Folder{}, fmt.Errorf("folder %q not found", id)
	}

	folders, err := s.ws(ctx).ListFolders(ctx)
	if err != nil {
		return domain.Folder{}, err
	}

	requests, err := s.ws(ctx).ListRequests(ctx)
	if err != nil {
		return domain.Folder{}, err
	}

	bundle := s.cloneTree(ctx, folders, requests, src.CollectionID, src.ID, src.ParentID)

	root := &bundle.Folders[0]
	root.Name += copySuffix
	root.Position = nextFolderPosition(folders, root.CollectionID, root.ParentID)

	if err := s.saveBundle(ctx, bundle); err != nil {
		return domain.Folder{}, err
	}

	saved, err := s.lookupFolder(ctx, root.ID)
	if err != nil {
		return domain.Folder{}, err
	}

	if saved == nil {
		return domain.Folder{}, fmt.Errorf("duplicated folder %q was not saved", root.ID)
	}

	return *saved, nil
}

// DuplicateCollection copies a whole collection with its folders and requests. The copy is not
// linked to a Schematica project, so syncing the original cannot overwrite it.
func (s *WorkspaceDataService) DuplicateCollection(ctx context.Context, id string) (domain.Collection, error) {
	src, err := s.lookupCollection(ctx, id)
	if err != nil {
		return domain.Collection{}, err
	}

	if src == nil {
		return domain.Collection{}, fmt.Errorf("collection %q not found", id)
	}

	cols, err := s.ws(ctx).ListCollections(ctx)
	if err != nil {
		return domain.Collection{}, err
	}

	folders, err := s.ws(ctx).ListFolders(ctx)
	if err != nil {
		return domain.Collection{}, err
	}

	requests, err := s.ws(ctx).ListRequests(ctx)
	if err != nil {
		return domain.Collection{}, err
	}

	col := *src
	slots := collectionSlots(&col, false)
	s.unseal(ctx, slots)

	col.ID = newID("col-")
	col.Name += copySuffix
	col.SchematicaInstanceID, col.SchematicaProjectID, col.SyncMode = "", "", ""
	col.Variables = withoutIDs(col.Variables)
	col.SharedHeaders = withoutIDs(col.SharedHeaders)
	col.Position = 0

	for _, other := range cols {
		col.Position = max(col.Position, other.Position+1)
	}

	bundle := s.cloneTree(ctx, folders, requests, src.ID, "", "")
	bundle.Collections = []domain.Collection{col}

	for i := range bundle.Folders {
		bundle.Folders[i].CollectionID = col.ID
	}

	for i := range bundle.Requests {
		bundle.Requests[i].CollectionID = col.ID
	}

	if err := s.saveBundle(ctx, bundle); err != nil {
		return domain.Collection{}, err
	}

	saved, err := s.lookupCollection(ctx, col.ID)
	if err != nil {
		return domain.Collection{}, err
	}

	if saved == nil {
		return domain.Collection{}, fmt.Errorf("duplicated collection %q was not saved", col.ID)
	}

	return *saved, nil
}

// cloneTree copies the requests and folders under rootFolderID (or the whole collection when it is
// empty) with fresh IDs. With a root folder, bundle.Folders[0] is its copy, attached to newParentID.
func (s *core) cloneTree(
	ctx context.Context,
	folders []domain.Folder,
	requests []domain.Request,
	collectionID, rootFolderID, newParentID string,
) ports.WorkspaceBundle {
	var bundle ports.WorkspaceBundle

	inScope := collectSubtreeFolders(folders, collectionID, rootFolderID)
	newFolderID, clonedFolders := s.cloneFoldersTopologically(ctx, folders, inScope, rootFolderID, newParentID)
	bundle.Folders = clonedFolders
	bundle.Requests = s.cloneScopedRequests(ctx, requests, collectionID, rootFolderID, newFolderID)

	return bundle
}

func collectSubtreeFolders(folders []domain.Folder, collectionID, rootFolderID string) map[string]bool {
	inScope := map[string]bool{}
	if rootFolderID != "" {
		inScope[rootFolderID] = true
	}

	for changed := true; changed; {
		changed = false
		for _, f := range folders {
			if f.CollectionID != collectionID || inScope[f.ID] {
				continue
			}
			if (f.ParentID == "" && rootFolderID == "") || (f.ParentID != "" && inScope[f.ParentID]) {
				inScope[f.ID] = true
				changed = true
			}
		}
	}

	return inScope
}

func (s *core) cloneFoldersTopologically(
	ctx context.Context,
	folders []domain.Folder,
	inScope map[string]bool,
	rootFolderID, newParentID string,
) (map[string]string, []domain.Folder) {
	newFolderID := map[string]string{}
	var out []domain.Folder

	add := func(f domain.Folder, parent string) {
		cp := s.cloneFolder(ctx, f)
		cp.ID = newID("fld-")
		cp.ParentID = parent
		newFolderID[f.ID] = cp.ID
		out = append(out, cp)
	}

	if rootFolderID != "" {
		for _, f := range folders {
			if f.ID == rootFolderID {
				add(f, newParentID)
			}
		}
	}

	for len(newFolderID) < countInScope(inScope) {
		progressed := false
		for _, f := range folders {
			_, done := newFolderID[f.ID]
			parent, parentDone := newFolderID[f.ParentID]
			if done || !inScope[f.ID] || f.ID == rootFolderID {
				continue
			}
			if f.ParentID == "" || parentDone {
				add(f, parent)
				progressed = true
			}
		}
		if !progressed {
			break // a cycle or orphan in stored data; copy what is reachable
		}
	}

	return newFolderID, out
}

func (s *core) cloneScopedRequests(
	ctx context.Context,
	requests []domain.Request,
	collectionID, rootFolderID string,
	newFolderID map[string]string,
) []domain.Request {
	var out []domain.Request
	for _, r := range requests {
		if r.CollectionID != collectionID {
			continue
		}

		var folder string
		if r.FolderID != "" {
			mapped, ok := newFolderID[r.FolderID]
			if !ok {
				continue
			}
			folder = mapped
		} else if rootFolderID != "" {
			continue
		}

		cp := s.cloneRequest(ctx, r)
		cp.ID = newID("req-")
		cp.FolderID = folder
		out = append(out, cp)
	}

	return out
}

func countInScope(m map[string]bool) int {
	n := 0

	for _, in := range m {
		if in {
			n++
		}
	}

	return n
}

// cloneRequest returns a private plaintext copy of r with new key/value IDs, ready to be sealed
// under a new owner. Secrets are read back from the keychain; unreadable ones become empty.
func (s *core) cloneRequest(ctx context.Context, r domain.Request) domain.Request {
	cp := r
	s.unseal(ctx, requestSlots(&cp, false))

	cp.Headers = withoutIDs(cp.Headers)
	cp.QueryParams = withoutIDs(cp.QueryParams)
	cp.PathParams = withoutIDs(cp.PathParams)
	cp.Cookies = withoutIDs(cp.Cookies)
	cp.SchematicaEndpointID = ""

	return cp
}

func (s *core) cloneFolder(ctx context.Context, f domain.Folder) domain.Folder {
	cp := f
	s.unseal(ctx, folderSlots(&cp, false))
	cp.SharedHeaders = withoutIDs(cp.SharedHeaders)

	return cp
}

// unseal replaces keychain placeholders with the stored secrets (regardless of the enabled flag,
// since a disabled secret still belongs to the copy).
func (s *core) unseal(ctx context.Context, slots []secretSlot) {
	for _, slot := range slots {
		if *slot.value == domain.KeychainPlaceholder {
			*slot.value = s.vlt(ctx).recall(ctx, slot.key)
		}
	}
}

// withoutIDs clears entry IDs so sealing assigns new ones; keychain entries are keyed by them.
func withoutIDs(items []domain.KeyValue) []domain.KeyValue {
	out := cloneKVs(items)
	for i := range out {
		out[i].ID = ""
	}

	return out
}

func nextRequestPosition(all []domain.Request, collectionID, folderID string) int {
	next := 0

	for _, r := range all {
		if r.CollectionID == collectionID && r.FolderID == folderID {
			next = max(next, r.Position+1)
		}
	}

	return next
}

func nextFolderPosition(all []domain.Folder, collectionID, parentID string) int {
	next := 0

	for _, f := range all {
		if f.CollectionID == collectionID && f.ParentID == parentID {
			next = max(next, f.Position+1)
		}
	}

	return next
}

func (s *core) reloadRequest(ctx context.Context, id string) (domain.Request, error) {
	saved, err := s.lookupRequest(ctx, id)
	if err != nil {
		return domain.Request{}, err
	}

	if saved == nil {
		return domain.Request{}, fmt.Errorf("duplicated request %q was not saved", id)
	}

	return *saved, nil
}
