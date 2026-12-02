package commands

import (
	"context"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

type workspaceCreateInput struct {
	Name  string `json:"name" jsonschema:"Workspace display name"`
	Color string `json:"color,omitempty" jsonschema:"Optional hex colour for the status bar"`
}

type workspaceUpdateInput struct {
	ID    string `json:"id" jsonschema:"Workspace ID"`
	Name  string `json:"name" jsonschema:"New workspace name"`
	Color string `json:"color,omitempty" jsonschema:"Optional hex colour"`
}

func workspaceCommands() []Command {
	return []Command{
		Define("workspaces_list",
			"List all workspaces and which one is last-opened.",
			`{}`, domain.AgentScopeRead,
			func(_ context.Context, r *Registry, _ CallContext, _ Empty) (domain.WorkspaceListState, error) {
				return r.svc.ListWorkspaces()
			},
		),
		Define("workspaces_create",
			"Create a new isolated workspace with its own database and keychain scope.",
			`{"name":"Billing API","color":"#0ea5e9"}`, domain.AgentScopeEdit,
			func(_ context.Context, r *Registry, _ CallContext, in workspaceCreateInput) (domain.WorkspaceProfile, error) {
				if strings.TrimSpace(in.Name) == "" {
					return domain.WorkspaceProfile{}, usageErrorf("name is required")
				}

				return r.svc.CreateWorkspace(in.Name, in.Color)
			},
		),
		Define("workspaces_update",
			"Rename or recolour an existing workspace.",
			`{"id":"ws-1","name":"Billing v2","color":"#10b981"}`, domain.AgentScopeEdit,
			func(_ context.Context, r *Registry, _ CallContext, in workspaceUpdateInput) (domain.WorkspaceProfile, error) {
				if strings.TrimSpace(in.ID) == "" || strings.TrimSpace(in.Name) == "" {
					return domain.WorkspaceProfile{}, usageErrorf("id and name are required")
				}

				return r.svc.UpdateWorkspace(in.ID, in.Name, in.Color)
			},
		),
		Define("workspaces_delete",
			"Delete a non-default workspace and its isolated data.",
			`{"id":"ws-old"}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, in idInput) (deletedOutput, error) {
				if strings.TrimSpace(in.ID) == "" {
					return deletedOutput{}, usageErrorf("id is required")
				}

				if err := r.svc.DeleteWorkspace(ctx, in.ID); err != nil {
					return deletedOutput{}, err
				}

				return deletedOutput{Deleted: in.ID}, nil
			},
		),
	}
}
