package realtime

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/eclipse/paho.golang/paho"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubscriptionSet(t *testing.T) {
	var set subscriptionSet

	set.add(paho.SubscribeOptions{Topic: "a/#", QoS: 0})
	set.add(paho.SubscribeOptions{Topic: "b", QoS: 1})
	set.add(paho.SubscribeOptions{Topic: "a/#", QoS: 2}) // replaces, keeps position

	got := set.list()
	require.Len(t, got, 2)
	assert.Equal(t, "a/#", got[0].Topic)
	assert.Equal(t, byte(2), got[0].QoS)

	set.remove("a/#")
	set.remove("missing")

	got = set.list()
	require.Len(t, got, 1)
	assert.Equal(t, "b", got[0].Topic)
}

type fakeSubscriber struct {
	got    *paho.Subscribe
	suback *paho.Suback
	err    error
}

func (f *fakeSubscriber) Subscribe(_ context.Context, s *paho.Subscribe) (*paho.Suback, error) {
	f.got = s
	return f.suback, f.err
}

func TestResubscribeAll_ReplaysEveryFilterInOneRequest(t *testing.T) {
	fake := &fakeSubscriber{suback: &paho.Suback{Reasons: []byte{0, 1}}}
	subs := []paho.SubscribeOptions{{Topic: "a", QoS: 0}, {Topic: "b", QoS: 1}}

	require.NoError(t, resubscribeAll(context.Background(), fake, subs))
	assert.Equal(t, subs, fake.got.Subscriptions)
}

func TestResubscribeAll_Failures(t *testing.T) {
	subs := []paho.SubscribeOptions{{Topic: "a"}}

	err := resubscribeAll(context.Background(), &fakeSubscriber{err: errors.New("down")}, subs)
	assert.ErrorContains(t, err, "down")

	err = resubscribeAll(context.Background(), &fakeSubscriber{suback: &paho.Suback{Reasons: []byte{0x87}}}, subs)
	assert.ErrorContains(t, err, "not authorized")
}

func TestCheckSubackAndPublishResponse(t *testing.T) {
	assert.NoError(t, checkSuback(&paho.Suback{Reasons: []byte{2}}, 1))
	assert.Error(t, checkSuback(&paho.Suback{Reasons: []byte{0x8F}}, 1))
	assert.Error(t, checkSuback(&paho.Suback{}, 1))
	assert.Error(t, checkSuback(nil, 1))

	assert.NoError(t, checkPublishResponse(nil))
	assert.NoError(t, checkPublishResponse(&paho.PublishResponse{ReasonCode: 0x10}))
	assert.ErrorContains(t, checkPublishResponse(&paho.PublishResponse{ReasonCode: 0x87}), "not authorized")
}

func TestMQTTPayloadText(t *testing.T) {
	assert.Equal(t, "hello", mqttPayloadText([]byte("hello")))
	assert.Contains(t, mqttPayloadText([]byte{0xff, 0xfe}), "2 bytes")
}

func TestSession_ReconnectResubscribesAndLogs(t *testing.T) {
	sess := newSession("mqtt", "mqtt", "x", "open", func() {})
	fake := &fakeSubscriber{suback: &paho.Suback{Reasons: []byte{0}}}

	// First connection: nothing to replay.
	sess.onMQTTConnectionUp(fake)
	assert.Nil(t, fake.got)

	sess.mu.Lock()
	sess.subs.add(paho.SubscribeOptions{Topic: "t/1"})
	sess.mu.Unlock()

	sess.onMQTTDown("lost")
	assert.False(t, sess.snapshot().Connected)

	// Reconnect: the filter is subscribed again and the user sees it in the log.
	sess.onMQTTConnectionUp(fake)
	assert.True(t, sess.snapshot().Connected)

	require.Eventually(t, func() bool {
		for _, ev := range sess.snapshot().Events {
			if ev.EventType == "subscribe" {
				return true
			}
		}
		return false
	}, 2*time.Second, 10*time.Millisecond)

	require.NotNil(t, fake.got)
	assert.Equal(t, "t/1", fake.got.Subscriptions[0].Topic)
}

func TestSession_MQTTDownIgnoredAfterClose(t *testing.T) {
	sess := newSession("mqtt", "mqtt", "x", "open", func() {})
	sess.terminate()

	before := len(sess.snapshot().Events)
	sess.onMQTTDown("late callback")

	assert.Len(t, sess.snapshot().Events, before)
}
