package main

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/ipc"
)

// routedExecutor runs each agent command inside the desktop app when it is open, so the change
// shows up in its window at once and one process owns the database. When the app is not running it
// opens the workspace in this process, the first time a command needs it.
type routedExecutor struct {
	defs     *commands.Registry
	endpoint func() (ipc.Endpoint, error)
	open     func(ctx context.Context) (*commands.Registry, func(), error)

	mu    sync.Mutex
	local *commands.Registry
	done  func()
}

// newRoutedExecutor describes commands from defs (which never runs one) and reaches the desktop
// app at endpoint; open builds the in-process registry for when the app is closed.
func newRoutedExecutor(
	defs *commands.Registry,
	endpoint func() (ipc.Endpoint, error),
	open func(ctx context.Context) (*commands.Registry, func(), error),
) *routedExecutor {
	return &routedExecutor{defs: defs, endpoint: endpoint, open: open}
}

// Commands lists every agent command.
func (e *routedExecutor) Commands() []commands.Command { return e.defs.Commands() }

// Execute runs name in the desktop app, or in this process when the app is closed.
func (e *routedExecutor) Execute(ctx context.Context, call commands.CallContext, name string, rawArgs json.RawMessage) (any, error) {
	if ep, err := e.endpoint(); err == nil {
		if client, dialErr := ipc.DialDefault(ep); dialErr == nil {
			res, _, callErr := client.Call(ctx, call.ClientName, name, rawArgs)

			return res, callErr
		}
	}

	reg, err := e.localRegistry(ctx)
	if err != nil {
		return nil, err
	}

	return reg.Execute(ctx, call, name, rawArgs)
}

func (e *routedExecutor) localRegistry(ctx context.Context) (*commands.Registry, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.local != nil {
		return e.local, nil
	}

	reg, done, err := e.open(ctx)
	if err != nil {
		return nil, err
	}

	e.local, e.done = reg, done

	return reg, nil
}

// Close releases the in-process workspace if one was opened.
func (e *routedExecutor) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.done != nil {
		e.done()
		e.done, e.local = nil, nil
	}
}
