package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

type folderListInput struct {
	workspaceArg
	CollectionID string `json:"collectionId,omitempty" jsonschema:"Optional collection ID filter"`
}

type folderCreateInput struct {
	workspaceArg
	CollectionID string `json:"collectionId" jsonschema:"Parent collection ID"`
	ParentID     string `json:"parentId,omitempty" jsonschema:"Optional parent folder ID"`
	Name         string `json:"name" jsonschema:"Folder name"`
}

type folderUpdateInput struct {
	workspaceArg
	ID            string             `json:"id" jsonschema:"Folder ID"`
	Name          *string            `json:"name,omitempty" jsonschema:"New folder name"`
	Description   *string            `json:"description,omitempty" jsonschema:"New description"`
	ParentID      *string            `json:"parentId,omitempty" jsonschema:"Optional new parent folder ID"`
	SharedHeaders *[]kvInput         `json:"sharedHeaders,omitempty" jsonschema:"Replace the headers every request in the folder sends"`
	SharedAuth    *domain.AuthConfig `json:"sharedAuth,omitempty" jsonschema:"Replace the authentication requests in the folder inherit; send the redaction marker back to keep a stored credential"`
}

func folderCommands() []Command {
	return []Command{
		Define("folders_list",
			"List folders, optionally filtered by collectionId.",
			`{"collectionId":"col-123"}`, domain.AgentScopeRead,
			func(ctx context.Context, r *Registry, _ CallContext, in folderListInput) ([]domain.Folder, error) {
				snap, err := r.svc.GetWorkspaceSnapshot(ctx)
				if err != nil {
					return nil, err
				}

				out := make([]domain.Folder, 0, len(snap.Folders))
				for _, f := range snap.Folders {
					if in.CollectionID != "" && f.CollectionID != in.CollectionID {
						continue
					}
					out = append(out, redact.ScrubFolder(f))
				}

				return out, nil
			},
		),
		Define("folders_get",
			"Get a folder by ID (secrets redacted).",
			`{"id":"fld-123"}`, domain.AgentScopeRead,
			func(ctx context.Context, r *Registry, _ CallContext, in idInput) (domain.Folder, error) {
				if strings.TrimSpace(in.ID) == "" {
					return domain.Folder{}, usageErrorf("id is required")
				}

				snap, err := r.svc.GetWorkspaceSnapshot(ctx)
				if err != nil {
					return domain.Folder{}, err
				}

				for _, f := range snap.Folders {
					if f.ID == in.ID {
						return redact.ScrubFolder(f), nil
					}
				}

				return domain.Folder{}, fmt.Errorf("folder %q not found", in.ID)
			},
		),
		Define("folders_create",
			"Create a folder inside a collection.",
			`{"collectionId":"col-123","name":"Auth"}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, in folderCreateInput) (domain.Folder, error) {
				if strings.TrimSpace(in.CollectionID) == "" || strings.TrimSpace(in.Name) == "" {
					return domain.Folder{}, usageErrorf("collectionId and name are required")
				}

				saved, err := r.svc.SaveFolder(ctx, domain.Folder{
					ID:           domain.NewID("fld-"),
					CollectionID: in.CollectionID,
					ParentID:     in.ParentID,
					Name:         in.Name,
				})
				if err != nil {
					return domain.Folder{}, err
				}

				return redact.ScrubFolder(saved), nil
			},
		),
		Define("folders_update",
			"Update a folder: name, description, parent, shared headers or shared auth.",
			`{"id":"fld-123","name":"Authentication"}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, in folderUpdateInput) (domain.Folder, error) {
				if strings.TrimSpace(in.ID) == "" {
					return domain.Folder{}, usageErrorf("id is required")
				}

				snap, err := r.svc.GetWorkspaceSnapshot(ctx)
				if err != nil {
					return domain.Folder{}, err
				}

				for _, f := range snap.Folders {
					if f.ID != in.ID {
						continue
					}
					if in.Name != nil && strings.TrimSpace(*in.Name) != "" {
						f.Name = *in.Name
					}
					if in.Description != nil {
						f.Description = *in.Description
					}
					if in.ParentID != nil {
						f.ParentID = *in.ParentID
					}
					if in.SharedHeaders != nil {
						f.SharedHeaders = applyKVInput(f.SharedHeaders, *in.SharedHeaders)
					}
					if in.SharedAuth != nil {
						f.SharedAuth = mergeAuthPlaceholders(f.SharedAuth, *in.SharedAuth)
					}

					saved, err := r.svc.SaveFolder(ctx, f)
					if err != nil {
						return domain.Folder{}, err
					}

					return redact.ScrubFolder(saved), nil
				}

				return domain.Folder{}, fmt.Errorf("folder %q not found", in.ID)
			},
		),
		Define("folders_delete",
			"Delete a folder by ID.",
			`{"id":"fld-123"}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, in idInput) (deletedOutput, error) {
				if strings.TrimSpace(in.ID) == "" {
					return deletedOutput{}, usageErrorf("id is required")
				}

				if err := r.svc.DeleteFolder(ctx, in.ID); err != nil {
					return deletedOutput{}, err
				}

				return deletedOutput{Deleted: in.ID}, nil
			},
		),
	}
}
