package sqlstore

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// --- Collections ---

type collectionRow struct {
	ID          string `db:"id"`
	Name        string `db:"name"`
	Description string `db:"description"`
	Position    int    `db:"position"`
	PayloadJSON string `db:"payload_json"`
	UpdatedAt   string `db:"updated_at"`
}

// ListCollections returns all collections. A row whose payload is unreadable falls back to its
// thin column data (and is logged), so the collection stays visible and deletable.
func (s *Store) ListCollections(ctx context.Context) ([]domain.Collection, error) {
	var rows []collectionRow
	if err := s.db.SelectContext(ctx, &rows, `SELECT id, name, description, position, payload_json, updated_at FROM collections ORDER BY position ASC, name ASC`); err != nil {
		return nil, err
	}

	out := make([]domain.Collection, 0, len(rows))

	for _, r := range rows {
		var col domain.Collection

		if r.PayloadJSON != "" {
			err := json.Unmarshal([]byte(r.PayloadJSON), &col)
			if err == nil {
				out = append(out, col)

				continue
			}

			log.Printf("sqlstore: collection %q has an unreadable payload, showing columns only: %v", r.ID, err)
		}

		out = append(out, domain.Collection{
			ID:          r.ID,
			Name:        r.Name,
			Description: r.Description,
			Position:    r.Position,
			UpdatedAt:   parseStoredTime(r.UpdatedAt),
		})
	}

	return out, nil
}

func (s *Store) SaveCollection(ctx context.Context, col domain.Collection) (domain.Collection, error) {
	return s.upsertCollection(ctx, s.db, col)
}

// upsertCollection writes one collection through ex, which is either the database or an open transaction.
func (s *Store) upsertCollection(ctx context.Context, ex sqlx.ExecerContext, col domain.Collection) (domain.Collection, error) {
	col.UpdatedAt = time.Now().UTC()

	payload, err := json.Marshal(col)
	if err != nil {
		return col, err
	}

	query := s.rebind(`
		INSERT INTO collections (id, name, description, position, payload_json, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			description = excluded.description,
			position = excluded.position,
			payload_json = excluded.payload_json,
			updated_at = excluded.updated_at
	`)

	_, err = ex.ExecContext(ctx, query, col.ID, col.Name, col.Description, col.Position, string(payload), formatTime(col.UpdatedAt))

	return col, err
}

func (s *Store) DeleteCollection(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, s.rebind(`DELETE FROM collections WHERE id = ?`), id)

	return err
}

// --- Folders ---

func (s *Store) ListFolders(ctx context.Context) ([]domain.Folder, error) {
	return listPayloads[domain.Folder](ctx, s.db, "folders", `SELECT id, payload_json FROM folders ORDER BY position ASC, name ASC`)
}

func (s *Store) SaveFolder(ctx context.Context, folder domain.Folder) (domain.Folder, error) {
	return s.upsertFolder(ctx, s.db, folder)
}

// upsertFolder writes one folder through ex, which is either the database or an open transaction.
func (s *Store) upsertFolder(ctx context.Context, ex sqlx.ExecerContext, folder domain.Folder) (domain.Folder, error) {
	folder.UpdatedAt = time.Now().UTC()

	payload, err := json.Marshal(folder)
	if err != nil {
		return folder, err
	}

	query := s.rebind(`
		INSERT INTO folders (id, collection_id, parent_id, name, position, payload_json, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			collection_id = excluded.collection_id,
			parent_id = excluded.parent_id,
			name = excluded.name,
			position = excluded.position,
			payload_json = excluded.payload_json,
			updated_at = excluded.updated_at
	`)

	_, err = ex.ExecContext(ctx, query, folder.ID, folder.CollectionID, folder.ParentID, folder.Name, folder.Position, string(payload), formatTime(folder.UpdatedAt))

	return folder, err
}

// DeleteFolder removes a folder and all its descendants and moves their requests to the
// collection root. Everything, including the reads, happens in one transaction so a request
// saved concurrently is never reverted by a stale snapshot.
func (s *Store) DeleteFolder(ctx context.Context, id string) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback() }()

	doomed, err := s.folderSubtreeIDs(ctx, tx, id)
	if err != nil {
		return err
	}

	if err := s.detachRequests(ctx, tx, doomed); err != nil {
		return err
	}

	deleteQ, args, err := sqlx.In(`DELETE FROM folders WHERE id IN (?)`, doomed)
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, tx.Rebind(deleteQ), args...); err != nil {
		return err
	}

	return tx.Commit()
}

// folderSubtreeIDs returns id plus the ids of every descendant folder, read from thin columns.
func (s *Store) folderSubtreeIDs(ctx context.Context, tx *sqlx.Tx, id string) ([]string, error) {
	var edges []struct {
		ID       string `db:"id"`
		ParentID string `db:"parent_id"`
	}

	if err := tx.SelectContext(ctx, &edges, `SELECT id, parent_id FROM folders`+s.forUpdate()); err != nil {
		return nil, err
	}

	doomed := map[string]bool{id: true}

	for changed := true; changed; {
		changed = false

		for _, e := range edges {
			if doomed[e.ParentID] && !doomed[e.ID] {
				doomed[e.ID] = true
				changed = true
			}
		}
	}

	ids := make([]string, 0, len(doomed))
	for fid := range doomed {
		ids = append(ids, fid)
	}

	return ids, nil
}

// detachRequests clears folder_id on requests inside the given folders, rewriting both the
// column and the JSON payload so the two never disagree.
func (s *Store) detachRequests(ctx context.Context, tx *sqlx.Tx, folderIDs []string) error {
	selectQ, args, err := sqlx.In(`SELECT id, payload_json FROM requests WHERE folder_id IN (?)`, folderIDs)
	if err != nil {
		return err
	}

	var rows []payloadRow
	if err := tx.SelectContext(ctx, &rows, tx.Rebind(selectQ+s.forUpdate()), args...); err != nil {
		return err
	}

	now := time.Now().UTC()
	updateQ := tx.Rebind(`UPDATE requests SET folder_id = '', payload_json = ?, updated_at = ? WHERE id = ?`)

	for _, r := range rows {
		var req domain.Request
		if err := json.Unmarshal([]byte(r.PayloadJSON), &req); err != nil {
			return fmt.Errorf("request %q has an unreadable payload; refusing to detach it from a deleted folder: %w", r.ID, err)
		}

		req.FolderID = ""
		req.UpdatedAt = now

		payload, err := json.Marshal(req)
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, updateQ, string(payload), formatTime(now), r.ID); err != nil {
			return err
		}
	}

	return nil
}

// --- Requests ---

type requestRow struct {
	ID           string `db:"id"`
	CollectionID string `db:"collection_id"`
	FolderID     string `db:"folder_id"`
	Name         string `db:"name"`
	Method       string `db:"method"`
	URL          string `db:"url"`
	PayloadJSON  string `db:"payload_json"`
	UpdatedAt    string `db:"updated_at"`
}

// ListRequests returns all requests. A row whose payload is unreadable falls back to its thin
// column data (and is logged), so the request stays visible and deletable.
func (s *Store) ListRequests(ctx context.Context) ([]domain.Request, error) {
	var rows []requestRow
	if err := s.db.SelectContext(ctx, &rows, `SELECT id, collection_id, folder_id, name, method, url, payload_json, updated_at FROM requests ORDER BY position ASC, name ASC`); err != nil {
		return nil, err
	}

	out := make([]domain.Request, 0, len(rows))

	for _, r := range rows {
		var req domain.Request

		if r.PayloadJSON != "" {
			err := json.Unmarshal([]byte(r.PayloadJSON), &req)
			if err == nil {
				out = append(out, req)

				continue
			}

			log.Printf("sqlstore: request %q has an unreadable payload, showing columns only: %v", r.ID, err)
		}

		out = append(out, domain.Request{
			ID:           r.ID,
			CollectionID: r.CollectionID,
			FolderID:     r.FolderID,
			Name:         r.Name,
			Method:       domain.HTTPMethod(r.Method),
			URL:          r.URL,
			UpdatedAt:    parseStoredTime(r.UpdatedAt),
		})
	}

	return out, nil
}

func (s *Store) SaveRequest(ctx context.Context, req domain.Request) (domain.Request, error) {
	return s.upsertRequest(ctx, s.db, req)
}

// upsertRequest writes one request through ex, which is either the database or an open transaction.
func (s *Store) upsertRequest(ctx context.Context, ex sqlx.ExecerContext, req domain.Request) (domain.Request, error) {
	req.UpdatedAt = time.Now().UTC()

	payload, err := json.Marshal(req)
	if err != nil {
		return req, err
	}

	query := s.rebind(`
		INSERT INTO requests (id, collection_id, folder_id, name, method, url, position, payload_json, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			collection_id = excluded.collection_id,
			folder_id = excluded.folder_id,
			name = excluded.name,
			method = excluded.method,
			url = excluded.url,
			position = excluded.position,
			payload_json = excluded.payload_json,
			updated_at = excluded.updated_at
	`)

	_, err = ex.ExecContext(ctx, query,
		req.ID, req.CollectionID, req.FolderID, req.Name, string(req.Method), req.URL, req.Position, string(payload), formatTime(req.UpdatedAt),
	)

	return req, err
}

func (s *Store) DeleteRequest(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, s.rebind(`DELETE FROM requests WHERE id = ?`), id)

	return err
}

// --- Saved Examples ---

func (s *Store) ListExamples(ctx context.Context, requestID string) ([]domain.RequestExample, error) {
	if requestID == "" {
		return listPayloads[domain.RequestExample](ctx, s.db, "request_examples",
			`SELECT id, payload_json FROM request_examples ORDER BY created_at DESC`)
	}

	return listPayloads[domain.RequestExample](ctx, s.db, "request_examples",
		s.rebind(`SELECT id, payload_json FROM request_examples WHERE request_id = ? ORDER BY created_at DESC`), requestID)
}

func (s *Store) SaveExample(ctx context.Context, ex domain.RequestExample) (domain.RequestExample, error) {
	if ex.CreatedAt.IsZero() {
		ex.CreatedAt = time.Now().UTC()
	}

	payload, err := json.Marshal(ex)
	if err != nil {
		return ex, err
	}

	query := s.rebind(`
		INSERT INTO request_examples (id, request_id, name, payload_json, created_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			payload_json = excluded.payload_json
	`)

	_, err = s.db.ExecContext(ctx, query, ex.ID, ex.RequestID, ex.Name, string(payload), formatTime(ex.CreatedAt))

	return ex, err
}

func (s *Store) DeleteExample(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, s.rebind(`DELETE FROM request_examples WHERE id = ?`), id)

	return err
}

// --- Environments ---

func (s *Store) ListEnvironments(ctx context.Context) ([]domain.Environment, error) {
	return listPayloads[domain.Environment](ctx, s.db, "environments", `SELECT id, payload_json FROM environments ORDER BY name ASC`)
}

func (s *Store) SaveEnvironment(ctx context.Context, env domain.Environment) (domain.Environment, error) {
	return s.upsertEnvironment(ctx, s.db, env)
}

// upsertEnvironment writes one environment through ex, which is either the database or an open transaction.
func (s *Store) upsertEnvironment(ctx context.Context, ex sqlx.ExecerContext, env domain.Environment) (domain.Environment, error) {
	env.UpdatedAt = time.Now().UTC()

	payload, err := json.Marshal(env)
	if err != nil {
		return env, err
	}

	query := s.rebind(`
		INSERT INTO environments (id, name, payload_json, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			payload_json = excluded.payload_json,
			updated_at = excluded.updated_at
	`)

	_, err = ex.ExecContext(ctx, query, env.ID, env.Name, string(payload), formatTime(env.UpdatedAt))

	return env, err
}

func (s *Store) DeleteEnvironment(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, s.rebind(`DELETE FROM environments WHERE id = ?`), id)

	return err
}

// --- Schematica Instances ---

func (s *Store) ListSchematicaInstances(ctx context.Context) ([]domain.SchematicaInstance, error) {
	return listPayloads[domain.SchematicaInstance](ctx, s.db, "schematica_instances", `SELECT id, payload_json FROM schematica_instances ORDER BY name ASC`)
}

func (s *Store) SaveSchematicaInstance(ctx context.Context, inst domain.SchematicaInstance) (domain.SchematicaInstance, error) {
	inst.UpdatedAt = time.Now().UTC()

	payload, err := json.Marshal(inst)
	if err != nil {
		return inst, err
	}

	query := s.rebind(`
		INSERT INTO schematica_instances (id, name, payload_json, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			payload_json = excluded.payload_json,
			updated_at = excluded.updated_at
	`)

	_, err = s.db.ExecContext(ctx, query, inst.ID, inst.Name, string(payload), formatTime(inst.UpdatedAt))

	return inst, err
}

func (s *Store) DeleteSchematicaInstance(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, s.rebind(`DELETE FROM schematica_instances WHERE id = ?`), id)

	return err
}

// parseStoredTime reads a timestamp written by formatTime (or the older RFC 3339 form);
// an unparsable value yields the zero time.
func parseStoredTime(raw string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}
	}

	return t.UTC()
}

// SaveBundle writes the collections, folders, requests and environments of bundle in a single
// transaction: either every entity is stored or none is, so a failed import cannot leave a
// half-overwritten workspace behind.
func (s *Store) SaveBundle(ctx context.Context, bundle ports.WorkspaceBundle) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback() }()

	for _, c := range bundle.Collections {
		if _, err := s.upsertCollection(ctx, tx, c); err != nil {
			return fmt.Errorf("save collection %q: %w", c.Name, err)
		}
	}

	for _, f := range bundle.Folders {
		if _, err := s.upsertFolder(ctx, tx, f); err != nil {
			return fmt.Errorf("save folder %q: %w", f.Name, err)
		}
	}

	for _, r := range bundle.Requests {
		if _, err := s.upsertRequest(ctx, tx, r); err != nil {
			return fmt.Errorf("save request %q: %w", r.Name, err)
		}
	}

	for _, e := range bundle.Environments {
		if _, err := s.upsertEnvironment(ctx, tx, e); err != nil {
			return fmt.Errorf("save environment %q: %w", e.Name, err)
		}
	}

	return tx.Commit()
}

// GetCollection returns one collection by ID, or (nil, nil) when it does not exist.
func (s *Store) GetCollection(ctx context.Context, id string) (*domain.Collection, error) {
	return getPayload[domain.Collection](ctx, s.db, "collections", s.rebind(`SELECT id, payload_json FROM collections WHERE id = ?`), id)
}

// GetFolder returns one folder by ID, or (nil, nil) when it does not exist.
func (s *Store) GetFolder(ctx context.Context, id string) (*domain.Folder, error) {
	return getPayload[domain.Folder](ctx, s.db, "folders", s.rebind(`SELECT id, payload_json FROM folders WHERE id = ?`), id)
}

// GetRequest returns one request by ID, or (nil, nil) when it does not exist.
func (s *Store) GetRequest(ctx context.Context, id string) (*domain.Request, error) {
	return getPayload[domain.Request](ctx, s.db, "requests", s.rebind(`SELECT id, payload_json FROM requests WHERE id = ?`), id)
}
