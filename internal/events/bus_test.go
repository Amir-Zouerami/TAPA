package events_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/events"
)

func TestBus_FanOutUnsubscribeAndNonBlockingSlowSubscriber(t *testing.T) {
	bus := events.NewBus()
	ch1, unsub1 := bus.Subscribe()
	ch2, unsub2 := bus.Subscribe()
	defer unsub2()

	ev := domain.ChangeEvent{Topic: domain.TopicCollections, EntityID: "col-1", Action: "saved"}
	bus.Emit(ev)

	select {
	case got := <-ch1:
		assert.Equal(t, ev, got)
	case <-time.After(time.Second):
		t.Fatal("subscriber 1 did not receive event")
	}

	select {
	case got := <-ch2:
		assert.Equal(t, ev, got)
	case <-time.After(time.Second):
		t.Fatal("subscriber 2 did not receive event")
	}

	// Unsubscribing closes the channel and is idempotent.
	unsub1()
	unsub1()
	_, open := <-ch1
	assert.False(t, open)

	// Overflowing ch2 (buffer 64) must not block Emit.
	for i := 0; i < 100; i++ {
		bus.Emit(domain.ChangeEvent{Topic: domain.TopicHistory})
	}
}
