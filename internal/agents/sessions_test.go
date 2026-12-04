package agents_test

import (
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/agents"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/events"
)

func TestSessionTracker_LifecycleAndDisconnectAll(t *testing.T) {
	bus := events.NewBus()
	ch, unsub := bus.Subscribe()
	defer unsub()

	tracker := agents.NewSessionTracker(bus)
	var canceled atomic.Int32

	id1 := tracker.Register("claude", "ipc", func() { canceled.Add(1) })
	id2 := tracker.Register("", "", func() { canceled.Add(1) })

	tracker.Touch(id1)
	list := tracker.List()
	require.Len(t, list, 2)
	assert.Equal(t, "claude", list[0].ClientName)
	assert.Equal(t, 1, list[0].Calls)
	assert.Equal(t, "mcp-client", list[1].ClientName)
	assert.Equal(t, "ipc", list[1].Transport)

	tracker.Unregister(id2)
	assert.Len(t, tracker.List(), 1)

	disconnected := tracker.DisconnectAll()
	assert.Equal(t, 1, disconnected)
	assert.Equal(t, int32(1), canceled.Load())
	assert.Empty(t, tracker.List())

	// Confirm events flowed through the bus.
	ev := <-ch
	assert.Equal(t, domain.TopicAgents, ev.Topic)
}
