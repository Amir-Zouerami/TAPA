package main

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/agents"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/events"
	"github.com/Amir-Zouerami/TAPA/internal/ipc"
	"github.com/Amir-Zouerami/TAPA/internal/services"
	"github.com/Amir-Zouerami/TAPA/internal/wiring"
)

func newTestRegistry(t *testing.T) *commands.Registry {
	t.Helper()

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "route.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	svc := services.NewSuite(store, store, store, stubSecrets{}, httpx.NewExecutor(), scripting.NewGojaRunner(), wiring.Adapters())
	t.Cleanup(func() { services.Shutdown(ctx, svc) })

	return commands.NewRegistry(svc, commands.WithAuditStore(store))
}

func TestRoutedExecutor_UsesTheDesktopAppWhenItIsOpen(t *testing.T) {
	ctx := context.Background()
	app := newTestRegistry(t)

	ep, err := ipc.DefaultEndpoint(t.TempDir())
	require.NoError(t, err)

	srv, err := ipc.Start(ctx, ep, app, agents.NewSessionTracker(events.NewBus()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = srv.Close() })

	opened := false
	route := newRoutedExecutor(
		commands.NewRegistry(nil),
		func() (ipc.Endpoint, error) { return ep, nil },
		func(context.Context) (*commands.Registry, func(), error) {
			opened = true

			return nil, nil, errors.New("must not open the workspace while the app is running")
		},
	)
	t.Cleanup(route.Close)

	assert.Len(t, route.Commands(), len(app.Commands()))

	res, err := route.Execute(ctx, commands.CallContext{ClientName: "test"}, "collections_list", json.RawMessage("{}"))
	require.NoError(t, err)
	assert.NotNil(t, res)
	assert.False(t, opened)
}

func TestRoutedExecutor_OpensTheWorkspaceItselfWhenTheAppIsClosed(t *testing.T) {
	ctx := context.Background()
	local := newTestRegistry(t)

	ep, err := ipc.DefaultEndpoint(t.TempDir()) // nothing listens here
	require.NoError(t, err)

	opens := 0
	route := newRoutedExecutor(
		commands.NewRegistry(nil),
		func() (ipc.Endpoint, error) { return ep, nil },
		func(context.Context) (*commands.Registry, func(), error) {
			opens++

			return local, func() {}, nil
		},
	)
	t.Cleanup(route.Close)

	for range 2 {
		_, err = route.Execute(ctx, commands.CallContext{ClientName: "test"}, "collections_list", json.RawMessage("{}"))
		require.NoError(t, err)
	}

	assert.Equal(t, 1, opens, "the workspace opens once and is reused")
}
