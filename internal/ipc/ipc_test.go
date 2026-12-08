package ipc_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/agents"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/events"
	"github.com/Amir-Zouerami/TAPA/internal/ipc"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
	"github.com/Amir-Zouerami/TAPA/internal/services"
	"github.com/Amir-Zouerami/TAPA/internal/wiring"
)

type noopSecrets struct{}

func (noopSecrets) GetSecret(context.Context, string) (string, error) {
	return "", ports.ErrSecretNotFound
}
func (noopSecrets) SetSecret(context.Context, string, string) error { return nil }
func (noopSecrets) DeleteSecret(context.Context, string) error      { return nil }

func TestIPC_RoutesCommandTracksSessionAndDisconnects(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "ipc.sqlite"))
	require.NoError(t, err)
	defer func() { _ = store.Close() }()

	svc := services.NewSuite(store, store, store, noopSecrets{}, httpx.NewExecutor(), scripting.NewGojaRunner(), wiring.Adapters())
	defer services.Shutdown(ctx, svc)

	bus := events.NewBus()
	ch, unsub := bus.Subscribe()
	defer unsub()

	sessions := agents.NewSessionTracker(bus)
	reg := commands.NewRegistry(svc, commands.WithAuditStore(store))

	ep, err := ipc.DefaultEndpoint(t.TempDir())
	require.NoError(t, err)

	srv, err := ipc.Start(ctx, ep, reg, sessions)
	require.NoError(t, err)
	defer func() { _ = srv.Close() }()

	client, err := ipc.DialDefault(ep)
	require.NoError(t, err)

	res, code, err := client.Call(ctx, "ipc-tester", "collections_list", json.RawMessage("{}"))
	require.NoError(t, err)
	assert.Equal(t, commands.ExitOK, code)
	assert.NotNil(t, res)

	select {
	case ev := <-ch:
		assert.Equal(t, domain.TopicAgents, ev.Topic)
	case <-time.After(time.Second):
		t.Fatal("expected agent session event on event bus")
	}

	// Verify ErrNotRunning for an empty directory (headless fallback trigger).
	emptyEP, err := ipc.DefaultEndpoint(t.TempDir())
	require.NoError(t, err)
	_, err = ipc.DialDefault(emptyEP)
	assert.ErrorIs(t, err, ipc.ErrNotRunning)

	// Kill-switch disconnect clears all active sessions.
	sessions.DisconnectAll()
	assert.Empty(t, sessions.List())

	// Starting a second IPC server on the same live socket must fail instead of unlinking it.
	_, err = ipc.Start(ctx, ep, reg, sessions)
	assert.Error(t, err)
}
