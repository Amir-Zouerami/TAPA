package services

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/keyring"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

type fakeWorkspaceHost struct {
	mu      sync.Mutex
	rootDir string
	state   domain.WorkspaceListState
	secrets ports.SecretStore
	failID  string
	removed []string
}

func newFakeWorkspaceHost(t *testing.T) *fakeWorkspaceHost {
	t.Helper()
	dir := t.TempDir()
	return &fakeWorkspaceHost{
		rootDir: dir,
		secrets: keyring.NewStoreAt(filepath.Join(dir, "secrets")),
		state: domain.WorkspaceListState{
			ActiveID: domain.DefaultWorkspaceID,
			Profiles: []domain.WorkspaceProfile{
				{ID: domain.DefaultWorkspaceID, Name: "Default Workspace"},
			},
		},
	}
}

func (f *fakeWorkspaceHost) Load() (domain.WorkspaceListState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.state
	out.Profiles = append([]domain.WorkspaceProfile(nil), f.state.Profiles...)
	return out, nil
}

func (f *fakeWorkspaceHost) Save(state domain.WorkspaceListState) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state = state
	f.state.Profiles = append([]domain.WorkspaceProfile(nil), state.Profiles...)
	return nil
}

func (f *fakeWorkspaceHost) Open(ctx context.Context, id string) (WorkspaceBundle, error) {
	f.mu.Lock()
	shouldFail := f.failID != "" && f.failID == id
	root := f.rootDir
	base := f.secrets
	f.mu.Unlock()

	if shouldFail {
		return WorkspaceBundle{}, errors.New("simulated open failure")
	}

	dbPath := filepath.Join(root, id+".sqlite")
	st, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		return WorkspaceBundle{}, err
	}

	return WorkspaceBundle{
		Workspace: st,
		History:   st,
		Settings:  st,
		Secrets:   keyring.NewScopedStore(base, id),
		Close:     st.Close,
	}, nil
}

func (f *fakeWorkspaceHost) Remove(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removed = append(f.removed, id)
	return nil
}

func newWorkspaceTestService(t *testing.T) (*Suite, *fakeWorkspaceHost) {
	t.Helper()
	ctx := context.Background()
	host := newFakeWorkspaceHost(t)
	bundle, err := host.Open(ctx, domain.DefaultWorkspaceID)
	require.NoError(t, err)

	svc := NewSuite(
		bundle.Workspace,
		bundle.History,
		bundle.Settings,
		bundle.Secrets,
		httpx.NewExecutor(),
		scripting.NewGojaRunner(),
		testAdapters(),
	)
	AttachWorkspaceHost(svc, host, bundle.Close)
	t.Cleanup(func() { Shutdown(ctx, svc) })
	return svc, host
}

func TestWorkspaces_CreateSwitchIsolation(t *testing.T) {
	ctx := context.Background()
	svc, _ := newWorkspaceTestService(t)

	_, err := svc.SaveCollection(ctx, domain.Collection{Name: "Col In Default"})
	require.NoError(t, err)

	wsB, err := svc.CreateWorkspace("Billing", "#2f5fe6")
	require.NoError(t, err)

	snapB, err := svc.SwitchWorkspace(ctx, wsB.ID)
	require.NoError(t, err)
	for _, c := range snapB.Collections {
		assert.NotEqual(t, "Col In Default", c.Name)
	}

	_, err = svc.SaveCollection(ctx, domain.Collection{Name: "Col In Billing"})
	require.NoError(t, err)

	snapDefault, err := svc.SwitchWorkspace(ctx, domain.DefaultWorkspaceID)
	require.NoError(t, err)
	var defaultNames []string
	for _, c := range snapDefault.Collections {
		defaultNames = append(defaultNames, c.Name)
	}
	assert.Contains(t, defaultNames, "Col In Default")
	assert.NotContains(t, defaultNames, "Col In Billing")
}

func TestWorkspaces_DeleteActiveFallsBackAndPurgesSecrets(t *testing.T) {
	ctx := context.Background()
	svc, host := newWorkspaceTestService(t)

	// Save a secret in the default workspace.
	defEnv, err := svc.SaveEnvironment(ctx, domain.Environment{
		Name: "Default Env",
		Variables: []domain.KeyValue{
			{ID: "d1", Key: "TOKEN", Value: "default-secret", Enabled: true, IsSecret: true},
		},
	})
	require.NoError(t, err)

	// Create and switch to workspace B, saving a scoped secret there.
	wsB, err := svc.CreateWorkspace("Temp WS", "")
	require.NoError(t, err)
	_, err = svc.SwitchWorkspace(ctx, wsB.ID)
	require.NoError(t, err)

	envB, err := svc.SaveEnvironment(ctx, domain.Environment{
		Name: "B Env",
		Variables: []domain.KeyValue{
			{ID: "b1", Key: "TOKEN", Value: "b-secret", Enabled: true, IsSecret: true},
		},
	})
	require.NoError(t, err)

	colB, err := svc.SaveCollection(ctx, domain.Collection{
		Name:       "B Col",
		SharedAuth: domain.AuthConfig{Type: domain.AuthBearer, BearerToken: "b-col-token"},
	})
	require.NoError(t, err)

	scopedB := keyring.NewScopedStore(host.secrets, wsB.ID)
	valB, err := scopedB.GetSecret(ctx, envSecretKey(envB.ID, "TOKEN"))
	require.NoError(t, err)
	assert.Equal(t, "b-secret", valB)

	colKey := authSecretKey(secretEntityCollection, colB.ID, "bearerToken")
	colVal, err := scopedB.GetSecret(ctx, colKey)
	require.NoError(t, err)
	assert.Equal(t, "b-col-token", colVal)

	// Delete the active workspace: must fall back to default, remove folder, and purge all of B's secrets.
	require.NoError(t, svc.DeleteWorkspace(ctx, wsB.ID))

	list, err := svc.ListWorkspaces()
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultWorkspaceID, list.ActiveID)
	assert.Contains(t, host.removed, wsB.ID)

	_, err = scopedB.GetSecret(ctx, envSecretKey(envB.ID, "TOKEN"))
	assert.ErrorIs(t, err, ports.ErrSecretNotFound)

	_, err = scopedB.GetSecret(ctx, colKey)
	assert.ErrorIs(t, err, ports.ErrSecretNotFound)

	// Default workspace secret must remain untouched.
	defVal, err := host.secrets.GetSecret(ctx, envSecretKey(defEnv.ID, "TOKEN"))
	require.NoError(t, err)
	assert.Equal(t, "default-secret", defVal)
}

func TestWorkspaces_FailedSwitchLeavesCurrentIntact(t *testing.T) {
	ctx := context.Background()
	svc, host := newWorkspaceTestService(t)

	_, err := svc.SaveCollection(ctx, domain.Collection{Name: "Stay Put"})
	require.NoError(t, err)

	wsB, err := svc.CreateWorkspace("Broken", "")
	require.NoError(t, err)

	host.mu.Lock()
	host.failID = wsB.ID
	host.mu.Unlock()

	_, err = svc.SwitchWorkspace(ctx, wsB.ID)
	require.Error(t, err)

	list, err := svc.ListWorkspaces()
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultWorkspaceID, list.ActiveID)

	snap, err := svc.GetWorkspaceSnapshot(ctx)
	require.NoError(t, err)
	var names []string
	for _, c := range snap.Collections {
		names = append(names, c.Name)
	}
	assert.Contains(t, names, "Stay Put")
}

func TestWorkspaces_ConcurrentSnapshotAndSwitchNoRace(t *testing.T) {
	ctx := context.Background()
	svc, _ := newWorkspaceTestService(t)

	wsB, err := svc.CreateWorkspace("Race Test", "")
	require.NoError(t, err)

	var wg sync.WaitGroup
	done := make(chan struct{})

	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				default:
					_, snapErr := svc.GetWorkspaceSnapshot(ctx)
					assert.NoError(t, snapErr)
				}
			}
		}()
	}

	for range 10 {
		_, err = svc.SwitchWorkspace(ctx, wsB.ID)
		require.NoError(t, err)
		_, err = svc.SwitchWorkspace(ctx, domain.DefaultWorkspaceID)
		require.NoError(t, err)
	}

	close(done)
	wg.Wait()
}

func TestWorkspaces_ConcurrentSendEnvSaveAndSwitchNoRace(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	svc, _ := newWorkspaceTestService(t)
	wsB, err := svc.CreateWorkspace("Concurrent WS", "")
	require.NoError(t, err)

	var wg sync.WaitGroup
	done := make(chan struct{})

	// Concurrent snapshot reader.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
				_, _ = svc.GetWorkspaceSnapshot(ctx)
			}
		}
	}()

	// Concurrent environment saver.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
				_, _ = svc.SaveEnvironment(ctx, domain.Environment{
					Name: "Hot Env",
					Variables: []domain.KeyValue{
						{ID: "k1", Key: "KEY", Value: "val", Enabled: true, IsSecret: true},
					},
				})
			}
		}
	}()

	// Concurrent HTTP request sender.
	wg.Add(1)
	go func() {
		defer wg.Done()
		req := domain.Request{
			ID:        "r-race",
			Method:    domain.MethodGET,
			URL:       srv.URL,
			TimeoutMs: 2000,
		}
		for {
			select {
			case <-done:
				return
			default:
				_, _ = svc.ExecuteRequest(ctx, req, "", "")
			}
		}
	}()

	for range 8 {
		_, err = svc.SwitchWorkspace(ctx, wsB.ID)
		require.NoError(t, err)
		_, err = svc.SwitchWorkspace(ctx, domain.DefaultWorkspaceID)
		require.NoError(t, err)
	}

	close(done)
	wg.Wait()
}

func TestWorkspaces_ExplicitWorkspaceIDConcurrentIsolation(t *testing.T) {
	ctx := context.Background()
	svc, _ := newWorkspaceTestService(t)

	wsB, err := svc.CreateWorkspace("Side Workspace", "")
	require.NoError(t, err)

	wsBCtx := WithWorkspaceID(ctx, wsB.ID)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range 10 {
			_, saveErr := svc.SaveCollection(ctx, domain.Collection{
				ID:   "def-col-" + string(rune('a'+i)),
				Name: "Default Col",
			})
			assert.NoError(t, saveErr)
		}
	}()
	go func() {
		defer wg.Done()
		for i := range 10 {
			_, saveErr := svc.SaveCollection(wsBCtx, domain.Collection{
				ID:   "wsb-col-" + string(rune('a'+i)),
				Name: "Side Col",
			})
			assert.NoError(t, saveErr)
		}
	}()
	wg.Wait()

	// Active/last-opened workspace must remain default.
	list, err := svc.ListWorkspaces()
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultWorkspaceID, list.ActiveID)

	defSnap, err := svc.GetWorkspaceSnapshot(ctx)
	require.NoError(t, err)
	for _, c := range defSnap.Collections {
		assert.NotEqual(t, "Side Col", c.Name)
	}

	bSnap, err := svc.GetWorkspaceSnapshot(wsBCtx)
	require.NoError(t, err)
	sideCount := 0
	for _, c := range bSnap.Collections {
		assert.NotEqual(t, "Default Col", c.Name)
		if c.Name == "Side Col" {
			sideCount++
		}
	}
	assert.Equal(t, 10, sideCount)

	// Deleting wsB while default workspace is actively queried must succeed cleanly.
	done := make(chan struct{})
	var readerWG sync.WaitGroup
	readerWG.Add(1)
	go func() {
		defer readerWG.Done()
		for {
			select {
			case <-done:
				return
			default:
				_, snapErr := svc.GetWorkspaceSnapshot(ctx)
				assert.NoError(t, snapErr)
			}
		}
	}()

	require.NoError(t, svc.DeleteWorkspace(ctx, wsB.ID))
	close(done)
	readerWG.Wait()
}
