package realtime

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestNewTestNotifierDispatchesQueuedKeys(t *testing.T) {
	n := NewTestNotifier()
	defer func() {
		if err := n.Close(); err != nil {
			t.Fatalf("Close error: %v", err)
		}
	}()

	featuredKey := FeaturedEventsKey()
	eventKey := EventKey(10)
	userEventKey := UserEventKey(5, 10)

	featuredCh := make(chan struct{}, 1)
	eventCh := make(chan struct{}, 1)
	userEventCh := make(chan struct{}, 1)
	otherCh := make(chan struct{}, 1)

	n.Subs[featuredKey] = map[chan struct{}]struct{}{featuredCh: {}}
	n.Subs[eventKey] = map[chan struct{}]struct{}{eventCh: {}}
	n.Subs[userEventKey] = map[chan struct{}]struct{}{userEventCh: {}}
	n.Subs["ignored"] = map[chan struct{}]struct{}{otherCh: {}}

	n.HandleNotification(EventsChannel, string(marshalPayload(t, NotificationPayload{
		EventID: pointerTo(int32(10)),
		UserID:  pointerTo(int32(5)),
	})))

	assertChanDrained(t, featuredCh, "featured events channel not notified")
	assertChanDrained(t, eventCh, "event channel not notified")
	assertChanDrained(t, userEventCh, "user event channel not notified")
	if len(otherCh) != 0 {
		t.Fatalf("unexpected notification on unrelated channel")
	}
	assertQueueEmptyEventually(t, n)
}

func TestHandleNotificationCoalescesDuplicatePendingKey(t *testing.T) {
	n := NewTestNotifier()
	defer func() {
		if err := n.Close(); err != nil {
			t.Fatalf("Close error: %v", err)
		}
	}()

	eventKey := EventKey(10)
	ch := make(chan struct{}, 2)
	n.Subs[eventKey] = map[chan struct{}]struct{}{ch: {}}

	data := string(marshalPayload(t, NotificationPayload{
		EventID: pointerTo(int32(10)),
	}))

	n.HandleNotification(NotificationsChannel, data)
	n.HandleNotification(NotificationsChannel, data)

	assertChanDrained(t, ch, "event channel not notified")
	assertNoSignal(t, ch, "expected one broadcast for duplicate pending key")
	assertQueueEmptyEventually(t, n)
}

func TestHandleNotificationQueuesDistinctKeysFromSeparateNotifications(t *testing.T) {
	n := NewTestNotifier()
	defer func() {
		if err := n.Close(); err != nil {
			t.Fatalf("Close error: %v", err)
		}
	}()

	userKey := UserKey(7)
	eventKey := EventKey(10)
	userCh := make(chan struct{}, 1)
	eventCh := make(chan struct{}, 1)
	n.Subs[userKey] = map[chan struct{}]struct{}{userCh: {}}
	n.Subs[eventKey] = map[chan struct{}]struct{}{eventCh: {}}

	n.HandleNotification(NotificationsChannel, string(marshalPayload(t, NotificationPayload{
		UserID: pointerTo(int32(7)),
	})))
	n.HandleNotification(NotificationsChannel, string(marshalPayload(t, NotificationPayload{
		EventID: pointerTo(int32(10)),
	})))

	assertChanDrained(t, userCh, "user channel not notified")
	assertChanDrained(t, eventCh, "event channel not notified")
	assertQueueEmptyEventually(t, n)
}

func TestHandleNotificationDropsDuplicateKeyButKeepsDistinctMixedKey(t *testing.T) {
	n := NewTestNotifier()
	defer func() {
		if err := n.Close(); err != nil {
			t.Fatalf("Close error: %v", err)
		}
	}()

	eventKey := EventKey(10)
	userEventKey := UserEventKey(6, 10)
	eventCh := make(chan struct{}, 2)
	userEventCh := make(chan struct{}, 1)
	n.Subs[eventKey] = map[chan struct{}]struct{}{eventCh: {}}
	n.Subs[userEventKey] = map[chan struct{}]struct{}{userEventCh: {}}

	n.HandleNotification(NotificationsChannel, string(marshalPayload(t, NotificationPayload{
		EventID: pointerTo(int32(10)),
	})))
	n.HandleNotification(NotificationsChannel, string(marshalPayload(t, NotificationPayload{
		EventID: pointerTo(int32(10)),
		UserID:  pointerTo(int32(6)),
	})))

	assertChanDrained(t, eventCh, "event channel not notified")
	assertNoSignal(t, eventCh, "expected duplicate event key to be dropped while pending")
	assertChanDrained(t, userEventCh, "user event channel not notified")
	assertQueueEmptyEventually(t, n)
}

func TestHandleNotificationIgnoresEmptyOrInvalidPayload(t *testing.T) {
	n := NewTestNotifier()
	defer func() {
		if err := n.Close(); err != nil {
			t.Fatalf("Close error: %v", err)
		}
	}()

	n.HandleNotification(EventsChannel, "")
	n.HandleNotification(EventsChannel, "not json")
	assertQueueEmptyEventually(t, n)
}

func TestNotificationKeysExpansion(t *testing.T) {
	data := marshalPayload(t, NotificationPayload{
		EventID: pointerTo(int32(10)),
		UserID:  pointerTo(int32(5)),
	})

	keys := notificationKeys(EventsChannel, string(data))
	if len(keys) != 3 {
		t.Fatalf("len(keys) = %d, want 3", len(keys))
	}
	if keys[0] != FeaturedEventsKey() {
		t.Fatalf("keys[0] = %q, want %q", keys[0], FeaturedEventsKey())
	}
	if keys[1] != EventKey(10) {
		t.Fatalf("keys[1] = %q, want %q", keys[1], EventKey(10))
	}
	if keys[2] != UserEventKey(5, 10) {
		t.Fatalf("keys[2] = %q, want %q", keys[2], UserEventKey(5, 10))
	}
}

func TestNewTestNotifierCloseIdempotentAndSubscribeAfterClose(t *testing.T) {
	n := NewTestNotifier()

	if err := n.Close(); err != nil {
		t.Fatalf("first close error: %v", err)
	}
	if err := n.Close(); err != nil {
		t.Fatalf("second close error: %v", err)
	}

	ch := n.Subscribe(context.Background(), "k")
	select {
	case _, ok := <-ch:
		if ok {
			t.Fatalf("expected closed channel")
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("timeout waiting for closed channel")
	}
}

func TestCloseWhileKeysQueuedDoesNotPanic(t *testing.T) {
	n := &Notifier{
		Subs:    make(map[string]map[chan struct{}]struct{}),
		pending: make(map[string]struct{}),
		stop:    make(chan struct{}),
		wake:    make(chan struct{}, 1),
	}

	n.enqueue(EventKey(10))
	if got := len(n.queue); got != 1 {
		t.Fatalf("queue length = %d, want 1", got)
	}
	if err := n.Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}
}

func marshalPayload(t *testing.T, payload NotificationPayload) []byte {
	t.Helper()

	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}
	return data
}

func assertQueueEmptyEventually(t *testing.T, n *Notifier) {
	t.Helper()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		n.mu.RLock()
		queueLen := len(n.queue)
		pendingLen := len(n.pending)
		n.mu.RUnlock()
		if queueLen == 0 && pendingLen == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	n.mu.RLock()
	defer n.mu.RUnlock()
	t.Fatalf("queue not drained: queue=%d pending=%d", len(n.queue), len(n.pending))
}

func assertChanDrained(t *testing.T, ch <-chan struct{}, msg string) {
	t.Helper()

	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatalf("%s", msg)
	}
}

func assertNoSignal(t *testing.T, ch <-chan struct{}, msg string) {
	t.Helper()

	select {
	case <-ch:
		t.Fatalf("%s", msg)
	default:
	}
}

func pointerTo[T any](v T) *T {
	return &v
}
