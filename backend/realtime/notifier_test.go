package realtime_test

import (
	"context"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/realtime"
)

func TestNotifyBroadcastsKeyImmediately(t *testing.T) {
	t.Parallel()

	n := &realtime.Notifier{
		Subs: make(map[string]map[chan struct{}]struct{}),
	}

	eventKey := realtime.EventKey(10)
	eventCh := make(chan struct{}, 1)
	otherCh := make(chan struct{}, 1)

	n.Subs[eventKey] = map[chan struct{}]struct{}{eventCh: {}}
	n.Subs["ignored"] = map[chan struct{}]struct{}{otherCh: {}}

	n.Notify(eventKey)

	assertChanDrained(t, eventCh, "event channel not notified")
	if len(otherCh) != 0 {
		t.Fatalf("unexpected notification on unrelated channel")
	}
}

func TestSubscribeLifecycle(t *testing.T) {
	t.Parallel()

	n := &realtime.Notifier{
		Subs: make(map[string]map[chan struct{}]struct{}),
	}
	ctx, cancel := context.WithCancel(context.Background())
	key := "watch"

	ch := n.Subscribe(ctx, key)
	if ch == nil {
		t.Fatalf("expected channel from Subscribe")
	}
	if subs := n.Subs[key]; len(subs) != 1 {
		t.Fatalf("expected subscription to be registered")
	}

	cancel()
	select {
	case _, ok := <-ch:
		if ok {
			t.Fatalf("expected closed channel after context cancellation")
		}
	case <-time.After(time.Second):
		t.Fatalf("timeout waiting for subscription cleanup")
	}
	if _, ok := n.Subs[key]; ok {
		t.Fatalf("expected subscription map to be cleaned up")
	}
}

func TestSubscribeWithCanceledContext(t *testing.T) {
	t.Parallel()

	n := &realtime.Notifier{
		Subs: make(map[string]map[chan struct{}]struct{}),
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	ch := n.Subscribe(ctx, "key")
	select {
	case _, ok := <-ch:
		if ok {
			t.Fatalf("expected closed channel")
		}
	case <-time.After(time.Second):
		t.Fatalf("timeout waiting for closed channel")
	}
	if len(n.Subs) != 0 {
		t.Fatalf("expected no subscriptions to be stored")
	}
}

func TestKeyHelpers(t *testing.T) {
	t.Parallel()

	if got := realtime.FeaturedEventsKey(); got != "featured-events" {
		t.Fatalf("unexpected featured key: %s", got)
	}
	if got := realtime.EventKey(12); got != "event:12" {
		t.Fatalf("unexpected event key: %s", got)
	}
	if got := realtime.UserKey(5); got != "user:5" {
		t.Fatalf("unexpected user key: %s", got)
	}
	if got := realtime.UserEventKey(5, 12); got != "user:5:event:12" {
		t.Fatalf("unexpected user event key: %s", got)
	}
}

func pointerTo[T any](v T) *T {
	return &v
}

func assertChanDrained(t *testing.T, ch <-chan struct{}, msg string) {
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatalf("%s", msg)
	}
}
