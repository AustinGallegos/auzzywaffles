package routes_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type featuredEventFakeQueries struct {
	activeEvents      []sqlc.Event
	previousEvents    []sqlc.Event
	activeErr         error
	previousErr       error
	activeArgs        []sqlc.ListActiveEventsParams
	previousArgs      []sqlc.ListPreviousEventsParams
	activePoolTotals  []sqlc.ListActiveEventPoolTotalsRow
	poolTotals        []sqlc.ListEventPoolTotalsRow
	songSearchEnabled bool
}

type featuredEventLiveCheckerStub struct {
	state routes.RewardLiveState
	err   error
}

func (s *featuredEventLiveCheckerStub) LiveState(ctx context.Context) (routes.RewardLiveState, error) {
	return s.state, s.err
}

func (f *featuredEventFakeQueries) ListActiveEvents(ctx context.Context, arg sqlc.ListActiveEventsParams) ([]sqlc.Event, error) {
	f.activeArgs = append(f.activeArgs, arg)
	return f.activeEvents, f.activeErr
}

func (f *featuredEventFakeQueries) ListPreviousEvents(ctx context.Context, arg sqlc.ListPreviousEventsParams) ([]sqlc.Event, error) {
	f.previousArgs = append(f.previousArgs, arg)
	return f.previousEvents, f.previousErr
}

func (f *featuredEventFakeQueries) ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error) {
	return f.activePoolTotals, nil
}

func (f *featuredEventFakeQueries) ListEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListEventPoolTotalsRow, error) {
	return f.poolTotals, nil
}

func (f *featuredEventFakeQueries) SongSearchEnabled(ctx context.Context) (bool, error) {
	return f.songSearchEnabled, nil
}

func makeFeaturedEventStreamRequest(path string) (*gin.Context, *signalRecorder, context.CancelFunc) {
	gin.SetMode(gin.TestMode)
	w := newSignalRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest(http.MethodGet, path, nil)
	ctx, cancel := context.WithCancel(req.Context())
	req = req.WithContext(ctx)
	c.Request = req
	return c, w, cancel
}

type signalRecorder struct {
	*httptest.ResponseRecorder
	wrote chan struct{}
}

func newSignalRecorder() *signalRecorder {
	return &signalRecorder{
		ResponseRecorder: httptest.NewRecorder(),
		wrote:            make(chan struct{}, 1),
	}
}

func (r *signalRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseRecorder.Write(b)
	select {
	case r.wrote <- struct{}{}:
	default:
	}
	return n, err
}

func (r *signalRecorder) Flush() {}

func parseSSE(t *testing.T, body string) map[string]any {
	t.Helper()
	const prefix = "data: "
	idx := strings.Index(body, prefix)
	if idx < 0 {
		t.Fatalf("missing data prefix in body: %q", body)
	}
	line := body[idx+len(prefix):]
	if end := strings.Index(line, "\n"); end >= 0 {
		line = line[:end]
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(line), &out); err != nil {
		t.Fatalf("unmarshal sse payload: %v", err)
	}
	return out
}

func TestFeaturedEvent_StreamFindsActive(t *testing.T) {
	t.Parallel()

	now := time.Now()
	queries := &featuredEventFakeQueries{
		activeEvents: []sqlc.Event{
			{
				ID:        11,
				Name:      "Main Event",
				StartTime: now.Add(-10 * time.Minute),
				EndTime:   now.Add(30 * time.Minute),
			},
		},
	}

	c, w, cancel := makeFeaturedEventStreamRequest("/featured-event")
	done := make(chan struct{})
	go func() {
		routes.FeaturedEvent(c, queries, nil, nil, nil)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	resp := parseSSE(t, w.Body.String())
	if resp["eventType"] != "active" {
		t.Fatalf("expected active event type, got %v", resp["eventType"])
	}
	if got, ok := resp["songSearchEnabled"].(bool); !ok || got {
		t.Fatalf("expected songSearchEnabled false, got %v", resp["songSearchEnabled"])
	}

	if len(queries.activeArgs) != 1 {
		t.Fatalf("expected one active lookup, got %d", len(queries.activeArgs))
	}
	for _, arg := range queries.activeArgs {
		if arg.PageLimit != 1 || arg.PageOffset != 0 {
			t.Fatalf("unexpected active query args: %+v", arg)
		}
	}
}

func TestFeaturedEvent_StreamIncludesSongSearchEnabled(t *testing.T) {
	t.Parallel()

	now := time.Now()
	queries := &featuredEventFakeQueries{
		songSearchEnabled: true,
		activeEvents: []sqlc.Event{
			{
				ID:        11,
				Name:      "Main Event",
				StartTime: now.Add(-10 * time.Minute),
				EndTime:   now.Add(30 * time.Minute),
			},
		},
	}

	c, w, cancel := makeFeaturedEventStreamRequest("/featured-event")
	done := make(chan struct{})
	go func() {
		routes.FeaturedEvent(c, queries, nil, nil, nil)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	resp := parseSSE(t, w.Body.String())
	if got, ok := resp["songSearchEnabled"].(bool); !ok || !got {
		t.Fatalf("expected songSearchEnabled true, got %v", resp["songSearchEnabled"])
	}
}

func TestFeaturedEvent_StreamFallsBackToPrevious(t *testing.T) {
	t.Parallel()

	now := time.Now()
	queries := &featuredEventFakeQueries{
		previousEvents: []sqlc.Event{
			{
				ID:        22,
				Name:      "Previous Event",
				Winner:    sql.NullString{String: "Side A", Valid: true},
				StartTime: now.Add(-2 * time.Hour),
				EndTime:   now.Add(-time.Hour),
			},
		},
	}

	c, w, cancel := makeFeaturedEventStreamRequest("/featured-event")
	done := make(chan struct{})
	go func() {
		routes.FeaturedEvent(c, queries, nil, nil, nil)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	resp := parseSSE(t, w.Body.String())
	if resp["eventType"] != "previous" {
		t.Fatalf("expected previous event type, got %v", resp["eventType"])
	}

	if len(queries.previousArgs) != 1 {
		t.Fatalf("expected one previous lookup, got %d", len(queries.previousArgs))
	}
	for _, arg := range queries.previousArgs {
		if arg.PageLimit != 1 || arg.PageOffset != 0 {
			t.Fatalf("unexpected previous query args: %+v", arg)
		}
	}
}

func TestFeaturedEvent_StreamIncludesLiveTrue(t *testing.T) {
	t.Parallel()

	now := time.Now()
	queries := &featuredEventFakeQueries{
		activeEvents: []sqlc.Event{
			{
				ID:        11,
				Name:      "Main Event",
				StartTime: now.Add(-10 * time.Minute),
				EndTime:   now.Add(30 * time.Minute),
			},
		},
	}

	liveChecker := &featuredEventLiveCheckerStub{
		state: routes.RewardLiveState{IsLive: true, StreamStartedAt: now.Add(-time.Minute)},
	}

	c, w, cancel := makeFeaturedEventStreamRequest("/featured-event")
	done := make(chan struct{})
	go func() {
		routes.FeaturedEvent(c, queries, liveChecker, nil, nil)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	resp := parseSSE(t, w.Body.String())
	if got, ok := resp["isLive"].(bool); !ok || !got {
		t.Fatalf("expected isLive true, got %v", resp["isLive"])
	}
}

func TestFeaturedEvent_StreamIncludesLiveFalse(t *testing.T) {
	t.Parallel()

	now := time.Now()
	queries := &featuredEventFakeQueries{
		activeEvents: []sqlc.Event{
			{
				ID:        11,
				Name:      "Main Event",
				StartTime: now.Add(-10 * time.Minute),
				EndTime:   now.Add(30 * time.Minute),
			},
		},
	}

	liveChecker := &featuredEventLiveCheckerStub{
		state: routes.RewardLiveState{IsLive: false},
	}

	c, w, cancel := makeFeaturedEventStreamRequest("/featured-event")
	done := make(chan struct{})
	go func() {
		routes.FeaturedEvent(c, queries, liveChecker, nil, nil)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	resp := parseSSE(t, w.Body.String())
	if got, ok := resp["isLive"].(bool); !ok || got {
		t.Fatalf("expected isLive false, got %v", resp["isLive"])
	}
}

func TestFeaturedEvent_StreamFallsBackToNotLiveOnLiveCheckerError(t *testing.T) {
	t.Parallel()

	now := time.Now()
	queries := &featuredEventFakeQueries{
		activeEvents: []sqlc.Event{
			{
				ID:        11,
				Name:      "Main Event",
				StartTime: now.Add(-10 * time.Minute),
				EndTime:   now.Add(30 * time.Minute),
			},
		},
	}

	liveChecker := &featuredEventLiveCheckerStub{
		err: errors.New("twitch unavailable"),
	}

	c, w, cancel := makeFeaturedEventStreamRequest("/featured-event")
	done := make(chan struct{})
	go func() {
		routes.FeaturedEvent(c, queries, liveChecker, nil, nil)
		close(done)
	}()

	<-w.wrote
	cancel()
	<-done

	resp := parseSSE(t, w.Body.String())
	if got, ok := resp["isLive"].(bool); !ok || got {
		t.Fatalf("expected isLive false on checker error, got %v", resp["isLive"])
	}
}
