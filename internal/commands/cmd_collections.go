package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

type collectionDetailOutput struct {
	Collection domain.Collection `json:"collection"`
	Folders    []domain.Folder   `json:"folders"`
	Requests   []domain.Request  `json:"requests"`
}

type collectionCreateInput struct {
	workspaceArg
	Name        string `json:"name" jsonschema:"Collection name"`
	Description string `json:"description,omitempty" jsonschema:"Optional description"`
}

type collectionUpdateInput struct {
	workspaceArg
	ID            string             `json:"id" jsonschema:"Collection ID"`
	Name          *string            `json:"name,omitempty" jsonschema:"Collection name"`
	Description   *string            `json:"description,omitempty" jsonschema:"Optional description"`
	Variables     *[]kvInput         `json:"variables,omitempty" jsonschema:"Replace the collection variables; send the redaction marker back to keep a stored secret"`
	SharedHeaders *[]kvInput         `json:"sharedHeaders,omitempty" jsonschema:"Replace the headers every request in the collection sends"`
	SharedAuth    *domain.AuthConfig `json:"sharedAuth,omitempty" jsonschema:"Replace the authentication requests inherit; send the redaction marker back to keep a stored credential"`
}

type collectionRunInput struct {
	workspaceArg
	CollectionID  string `json:"collectionId" jsonschema:"Collection ID or name"`
	EnvironmentID string `json:"environmentId,omitempty" jsonschema:"Optional environment ID or name"`
	Data          string `json:"data,omitempty" jsonschema:"Optional CSV or JSON array payload for data-driven runs"`
}

func collectionCommands() []Command {
	return []Command{
		Define("collections_list", "List all API collections in the workspace (shared auth and secret variables redacted).", `{}`, domain.AgentScopeRead, handleCollectionsList),
		Define("collections_get", "Get one collection with its folders and requests (secrets redacted).", `{"id":"col-123"}`, domain.AgentScopeRead, handleCollectionsGet),
		Define("collections_create", "Create a new API collection.", `{"name":"Users API","description":"Account endpoints"}`, domain.AgentScopeEdit, handleCollectionsCreate),
		Define("collections_update", "Update an existing collection: name, description, variables, shared headers or shared auth.", `{"id":"col-123","name":"Users API v2"}`, domain.AgentScopeEdit, handleCollectionsUpdate),
		Define("collections_duplicate", "Duplicate a collection along with its folders and requests.", `{"id":"col-123"}`, domain.AgentScopeEdit, handleCollectionsDuplicate),
		Define("collections_delete", "Delete a collection and its contained folders and requests.", `{"id":"col-123"}`, domain.AgentScopeEdit, handleCollectionsDelete),
		Define("collections_run", "Run every request in a collection and return scrubbed assertion results and diffs.", `{"collectionId":"col-123","environmentId":"staging"}`, domain.AgentScopeExecute, handleCollectionsRun),
	}
}

func handleCollectionsList(ctx context.Context, r *Registry, _ CallContext, _ workspaceArg) ([]domain.Collection, error) {
	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]domain.Collection, 0, len(snap.Collections))
	for _, c := range snap.Collections {
		out = append(out, redact.ScrubCollection(c))
	}

	return out, nil
}

func handleCollectionsGet(ctx context.Context, r *Registry, _ CallContext, in idInput) (collectionDetailOutput, error) {
	colID, err := resolveCollectionID(ctx, r, in.ID)
	if err != nil {
		return collectionDetailOutput{}, err
	}

	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return collectionDetailOutput{}, err
	}

	var out collectionDetailOutput
	for _, c := range snap.Collections {
		if c.ID == colID {
			out.Collection = redact.ScrubCollection(c)
			break
		}
	}
	for _, f := range snap.Folders {
		if f.CollectionID == colID {
			out.Folders = append(out.Folders, redact.ScrubFolder(f))
		}
	}
	for _, req := range snap.Requests {
		if req.CollectionID == colID {
			out.Requests = append(out.Requests, redact.ScrubRequestSecrets(req))
		}
	}

	return out, nil
}

func handleCollectionsCreate(ctx context.Context, r *Registry, _ CallContext, in collectionCreateInput) (domain.Collection, error) {
	if strings.TrimSpace(in.Name) == "" {
		return domain.Collection{}, usageErrorf("name is required")
	}

	saved, err := r.svc.SaveCollection(ctx, domain.Collection{
		ID:          domain.NewID("col-"),
		Name:        in.Name,
		Description: in.Description,
	})
	if err != nil {
		return domain.Collection{}, err
	}

	return redact.ScrubCollection(saved), nil
}

func handleCollectionsUpdate(ctx context.Context, r *Registry, _ CallContext, in collectionUpdateInput) (domain.Collection, error) {
	if strings.TrimSpace(in.ID) == "" {
		return domain.Collection{}, usageErrorf("id is required")
	}

	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return domain.Collection{}, err
	}

	for _, c := range snap.Collections {
		if c.ID != in.ID {
			continue
		}
		if in.Name != nil && strings.TrimSpace(*in.Name) != "" {
			c.Name = *in.Name
		}
		if in.Description != nil {
			c.Description = *in.Description
		}
		if in.Variables != nil {
			c.Variables = applyKVInput(c.Variables, *in.Variables)
		}
		if in.SharedHeaders != nil {
			c.SharedHeaders = applyKVInput(c.SharedHeaders, *in.SharedHeaders)
		}
		if in.SharedAuth != nil {
			c.SharedAuth = mergeAuthPlaceholders(c.SharedAuth, *in.SharedAuth)
		}

		saved, err := r.svc.SaveCollection(ctx, c)
		if err != nil {
			return domain.Collection{}, err
		}

		return redact.ScrubCollection(saved), nil
	}

	return domain.Collection{}, fmt.Errorf("collection %q not found", in.ID)
}

func handleCollectionsDuplicate(ctx context.Context, r *Registry, _ CallContext, in idInput) (domain.Collection, error) {
	if strings.TrimSpace(in.ID) == "" {
		return domain.Collection{}, usageErrorf("id is required")
	}

	dup, err := r.svc.DuplicateCollection(ctx, in.ID)
	if err != nil {
		return domain.Collection{}, err
	}

	return redact.ScrubCollection(dup), nil
}

func handleCollectionsDelete(ctx context.Context, r *Registry, _ CallContext, in idInput) (deletedOutput, error) {
	if strings.TrimSpace(in.ID) == "" {
		return deletedOutput{}, usageErrorf("id is required")
	}

	if err := r.svc.DeleteCollection(ctx, in.ID); err != nil {
		return deletedOutput{}, err
	}

	return deletedOutput{Deleted: in.ID}, nil
}

func handleCollectionsRun(ctx context.Context, r *Registry, _ CallContext, in collectionRunInput) (domain.CollectionRunReport, error) {
	colID, err := resolveCollectionID(ctx, r, in.CollectionID)
	if err != nil {
		return domain.CollectionRunReport{}, err
	}

	envID := resolveEnvIDByNameOrID(ctx, r, in.EnvironmentID)
	report, err := r.svc.RunCollectionWithData(ctx, colID, envID, "", in.Data)
	if err != nil {
		return domain.CollectionRunReport{}, err
	}

	return redact.ScrubCollectionRunReport(report), nil
}
