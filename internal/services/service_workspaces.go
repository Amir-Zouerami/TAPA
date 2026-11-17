package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// WorkspaceBundle holds the isolated ports opened for a single workspace.
type WorkspaceBundle struct {
	Workspace ports.WorkspaceStore
	History   ports.HistoryStore
	Settings  ports.SettingsStore
	Secrets   ports.SecretStore
	Close     func() error
}

// WorkspaceHost persists the workspace list and opens/removes isolated workspace databases.
type WorkspaceHost interface {
	Load() (domain.WorkspaceListState, error)
	Save(state domain.WorkspaceListState) error
	Open(ctx context.Context, id string) (WorkspaceBundle, error)
	Remove(id string) error
}

// purgeWorkspaceSecrets removes every keychain secret owned by a workspace's environments,
// collections, folders, and requests before its database folder is deleted.
func purgeWorkspaceSecrets(ctx context.Context, ws ports.WorkspaceStore, secrets ports.SecretStore) {
	if ws == nil || secrets == nil {
		return
	}

	deleteSlots := func(slots []secretSlot) {
		for _, slot := range slots {
			if slot.key != "" {
				_ = secrets.DeleteSecret(ctx, slot.key)
			}
		}
	}

	if envs, err := ws.ListEnvironments(ctx); err == nil {
		for i := range envs {
			deleteSlots(envSecretSlots(&envs[i]))
		}
	}

	if cols, err := ws.ListCollections(ctx); err == nil {
		for i := range cols {
			deleteSlots(collectionSlots(&cols[i], false))
		}
	}

	if folders, err := ws.ListFolders(ctx); err == nil {
		for i := range folders {
			deleteSlots(folderSlots(&folders[i], false))
		}
	}

	if reqs, err := ws.ListRequests(ctx); err == nil {
		for i := range reqs {
			deleteSlots(requestSlots(&reqs[i], false))
		}
	}

	if instances, err := ws.ListSchematicaInstances(ctx); err == nil {
		for _, inst := range instances {
			_ = secrets.DeleteSecret(ctx, schematicaTokenKey(inst.ID))
		}
	}

	_ = secrets.DeleteSecret(ctx, byobTokenKey)
	_ = secrets.DeleteSecret(ctx, byobPassphraseKey)
	_ = secrets.DeleteSecret(ctx, domain.PostgresDSNSecretKey)
}

// ListWorkspaces returns all registered workspaces and which one is currently active.
func (s *WorkspaceService) ListWorkspaces() (domain.WorkspaceListState, error) {
	host := s.workspaces.getHost()
	if host == nil {
		return domain.WorkspaceListState{
			ActiveID: domain.DefaultWorkspaceID,
			Profiles: []domain.WorkspaceProfile{
				{
					ID:        domain.DefaultWorkspaceID,
					Name:      "Default Workspace",
					CreatedAt: time.Now().UTC().Format(time.RFC3339),
				},
			},
		}, nil
	}

	return host.Load()
}

// CreateWorkspace registers a new isolated workspace with its own database and secret scope.
func (s *WorkspaceService) CreateWorkspace(name, color string) (domain.WorkspaceProfile, error) {
	host := s.workspaces.getHost()
	if host == nil {
		return domain.WorkspaceProfile{}, errors.New("multi-workspace storage is not available in this host")
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return domain.WorkspaceProfile{}, errors.New("workspace name is required")
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	state, err := host.Load()
	if err != nil {
		return domain.WorkspaceProfile{}, err
	}

	profile := domain.WorkspaceProfile{
		ID:        "ws-" + uuid.NewString()[:8],
		Name:      trimmed,
		Color:     strings.TrimSpace(color),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}

	state.Profiles = append(state.Profiles, profile)
	if err := host.Save(state); err != nil {
		return domain.WorkspaceProfile{}, err
	}

	s.emitChange(domain.TopicWorkspaces, profile.ID, "created")

	return profile, nil
}

// UpdateWorkspace renames or recolours a registered workspace.
func (s *WorkspaceService) UpdateWorkspace(id, name, color string) (domain.WorkspaceProfile, error) {
	host := s.workspaces.getHost()
	if host == nil {
		return domain.WorkspaceProfile{}, errors.New("multi-workspace storage is not available in this host")
	}

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return domain.WorkspaceProfile{}, errors.New("workspace name is required")
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	state, err := host.Load()
	if err != nil {
		return domain.WorkspaceProfile{}, err
	}

	for i := range state.Profiles {
		if state.Profiles[i].ID == id {
			state.Profiles[i].Name = trimmed
			state.Profiles[i].Color = strings.TrimSpace(color)
			if err := host.Save(state); err != nil {
				return domain.WorkspaceProfile{}, err
			}

			s.emitChange(domain.TopicWorkspaces, state.Profiles[i].ID, "updated")

			return state.Profiles[i], nil
		}
	}

	return domain.WorkspaceProfile{}, fmt.Errorf("workspace %q not found", id)
}

// SwitchWorkspace opens the target workspace in the registry (leaving previously open workspaces
// intact for concurrent callers), persists the last-opened ID, and returns its snapshot.
func (s *WorkspaceService) SwitchWorkspace(ctx context.Context, id string) (domain.WorkspaceSnapshot, error) {
	host := s.workspaces.getHost()
	if host == nil {
		return domain.WorkspaceSnapshot{}, errors.New("multi-workspace storage is not available in this host")
	}

	s.writeMu.Lock()
	state, err := host.Load()
	if err != nil {
		s.writeMu.Unlock()
		return domain.WorkspaceSnapshot{}, err
	}

	found := false
	for _, p := range state.Profiles {
		if p.ID == id {
			found = true
			break
		}
	}
	if !found {
		s.writeMu.Unlock()
		return domain.WorkspaceSnapshot{}, fmt.Errorf("workspace %q not found", id)
	}

	if state.ActiveID != id {
		if _, err := s.workspaces.open(ctx, id); err != nil {
			s.writeMu.Unlock()
			return domain.WorkspaceSnapshot{}, err
		}

		state.ActiveID = id
		if err := host.Save(state); err != nil {
			s.writeMu.Unlock()
			return domain.WorkspaceSnapshot{}, err
		}

		s.workspaces.setDefaultID(id)
	}
	s.writeMu.Unlock()

	s.emitChange(domain.TopicWorkspaces, id, "switched")

	return s.getWorkspaceSnapshot(WithWorkspaceID(ctx, id))
}

// DeleteWorkspace removes a non-default workspace, purges its scoped keychain secrets, and deletes
// its on-disk database folder. When deleting the last-opened workspace it switches safely first.
func (s *WorkspaceService) DeleteWorkspace(ctx context.Context, id string) error {
	host := s.workspaces.getHost()
	if host == nil {
		return errors.New("multi-workspace storage is not available in this host")
	}

	if id == domain.DefaultWorkspaceID {
		return errors.New("cannot delete the default workspace")
	}

	s.writeMu.Lock()
	state, err := host.Load()
	if err != nil {
		s.writeMu.Unlock()
		return err
	}

	if len(state.Profiles) <= 1 {
		s.writeMu.Unlock()
		return errors.New("cannot delete the last remaining workspace")
	}

	idx := -1
	for i, p := range state.Profiles {
		if p.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		s.writeMu.Unlock()
		return fmt.Errorf("workspace %q not found", id)
	}

	deletingActive := state.ActiveID == id
	var fallback string
	if deletingActive {
		for _, p := range state.Profiles {
			if p.ID != id {
				fallback = p.ID
				break
			}
		}

		if _, err := s.workspaces.open(ctx, fallback); err != nil {
			s.writeMu.Unlock()
			return fmt.Errorf("open fallback workspace %q: %w", fallback, err)
		}

		state.ActiveID = fallback
	}

	state.Profiles = append(state.Profiles[:idx], state.Profiles[idx+1:]...)
	if err := host.Save(state); err != nil {
		s.writeMu.Unlock()
		return err
	}

	if deletingActive {
		s.workspaces.setDefaultID(fallback)
	}

	if entry := s.workspaces.detach(id); entry != nil {
		purgeWorkspaceSecrets(ctx, entry.ports.workspace, entry.ports.secrets)
		if entry.close != nil {
			_ = entry.close()
		}
	} else if bundle, openErr := host.Open(ctx, id); openErr == nil {
		// Inactive workspace that was never opened: briefly open it to discover and remove secrets.
		purgeWorkspaceSecrets(ctx, bundle.Workspace, bundle.Secrets)
		if bundle.Close != nil {
			_ = bundle.Close()
		}
	}
	s.writeMu.Unlock()

	if err := host.Remove(id); err != nil {
		return err
	}

	s.emitChange(domain.TopicWorkspaces, id, "deleted")

	return nil
}
