package routes_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type myBetsFakeQueries struct {
	mu sync.Mutex

	session      sqlc.Session
	sessionErr   error
	sessionToken string

	activeEvent sqlc.Event
	activeErr   error

	event    sqlc.Event
	eventErr error

	bets    []sqlc.Bet
	betsErr error

	activeTotals    []sqlc.ListActiveEventPoolTotalsRow
	activeTotalsErr error

	totals    []sqlc.ListEventPoolTotalsRow
	totalsErr error
}

func (f *myBetsFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessionToken = token
	return f.session, f.sessionErr
}

func (f *myBetsFakeQueries) GetActiveEvent(ctx context.Context) (sqlc.Event, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.activeEvent, f.activeErr
}

func (f *myBetsFakeQueries) GetEvent(ctx context.Context, id int32) (sqlc.Event, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.event, f.eventErr
}

func (f *myBetsFakeQueries) GetBetsByUserEvent(ctx context.Context, arg sqlc.GetBetsByUserEventParams) ([]sqlc.Bet, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.betsErr != nil {
		return nil, f.betsErr
	}
	out := make([]sqlc.Bet, len(f.bets))
	copy(out, f.bets)
	return out, nil
}

func (f *myBetsFakeQueries) ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.activeTotalsErr != nil {
		return nil, f.activeTotalsErr
	}
	out := make([]sqlc.ListActiveEventPoolTotalsRow, len(f.activeTotals))
	copy(out, f.activeTotals)
	return out, nil
}

func (f *myBetsFakeQueries) ListEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListEventPoolTotalsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.totalsErr != nil {
		return nil, f.totalsErr
	}
	out := make([]sqlc.ListEventPoolTotalsRow, len(f.totals))
	copy(out, f.totals)
	return out, nil
}

func (f *myBetsFakeQueries) setBets(bets []sqlc.Bet) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.bets = append([]sqlc.Bet(nil), bets...)
}

func (f *myBetsFakeQueries) sessionTokenValue() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sessionToken
}

func makeMyBetsStreamRequest(path string) (*gin.Context, *streamRecorder, context.CancelFunc) {
	gin.SetMode(gin.TestMode)
	w := newStreamRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest(http.MethodGet, path, nil)
	ctx, cancel := context.WithCancel(req.Context())
	req = req.WithContext(ctx)
	c.Request = req
	return c, w, cancel
}

func parseMyBetsSSE(t *testing.T, body string) []map[string]interface{} {
	t.Helper()
	var events []map[string]interface{}
	chunks := strings.Split(strings.TrimSpace(body), "\n\n")
	for _, chunk := range chunks {
		if chunk == "" {
			continue
		}
		if !strings.HasPrefix(chunk, "data: ") {
			t.Fatalf("unexpected chunk: %q", chunk)
		}
		var payload map[string]interface{}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(chunk, "data: ")), &payload); err != nil {
			t.Fatalf("failed to unmarshal chunk: %v", err)
		}
		events = append(events, payload)
	}
	return events
}

func TestMyBetsUnauthorized(t *testing.T) {
	t.Parallel()

	c, w := makeRequest(http.MethodGet, "/mybets", "")
	routes.MyBets(c, &myBetsFakeQueries{}, nil, nil)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestMyBetsInvalidSession(t *testing.T) {
	t.Parallel()

	queries := &myBetsFakeQueries{sessionErr: sql.ErrNoRows}
	c, w := makeRequest(http.MethodGet, "/mybets", "", &http.Cookie{Name: "session_token", Value: "token"})
	routes.MyBets(c, queries, nil, nil)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
	if queries.sessionTokenValue() != auth.HashToken("token") {
		t.Fatalf("expected hashed token")
	}
}

func TestMyBetsSessionLookupDBError(t *testing.T) {
	t.Parallel()

	queries := &myBetsFakeQueries{sessionErr: errors.New("db unavailable")}
	c, w := makeRequest(http.MethodGet, "/mybets", "", &http.Cookie{Name: "session_token", Value: "token"})
	routes.MyBets(c, queries, nil, nil)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusInternalServerError)
	}
	var resp map[string]string
	parseResponse(t, w, &resp)
	if resp["error"] != "failed to fetch session" {
		t.Fatalf("unexpected error message: %q", resp["error"])
	}
	if queries.sessionTokenValue() != auth.HashToken("token") {
		t.Fatalf("expected hashed token")
	}
}

func TestMyBetsInvalidEventID(t *testing.T) {
	t.Parallel()

	queries := &myBetsFakeQueries{
		session: sqlc.Session{UserID: 7},
	}
	c, w := makeRequest(http.MethodGet, "/mybets?eventID=abc", "", &http.Cookie{Name: "session_token", Value: "token"})
	routes.MyBets(c, queries, nil, nil)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
	if queries.sessionTokenValue() != auth.HashToken("token") {
		t.Fatalf("expected hashed token")
	}
}

func TestMyBetsEventNotFound(t *testing.T) {
	t.Parallel()

	queries := &myBetsFakeQueries{
		session:  sqlc.Session{UserID: 7},
		eventErr: sql.ErrNoRows,
	}
	c, w := makeRequest(http.MethodGet, "/mybets?eventID=42", "", &http.Cookie{Name: "session_token", Value: "token"})
	routes.MyBets(c, queries, nil, nil)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestMyBetsActiveEventDBError(t *testing.T) {
	t.Parallel()

	queries := &myBetsFakeQueries{
		session:   sqlc.Session{UserID: 7},
		activeErr: errors.New("db error"),
	}
	c, w := makeRequest(http.MethodGet, "/mybets", "", &http.Cookie{Name: "session_token", Value: "token"})
	routes.MyBets(c, queries, nil, nil)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusInternalServerError)
	}
	var resp map[string]string
	parseResponse(t, w, &resp)
	if resp["error"] != "failed to fetch event" {
		t.Fatalf("unexpected error message: %q", resp["error"])
	}
}

func TestMyBetsEndedEventFallsBackToActiveTotals(t *testing.T) {
	t.Parallel()

	now := time.Now()
	queries := &myBetsFakeQueries{
		session: sqlc.Session{UserID: 10},
		event: sqlc.Event{
			ID:      3,
			EndTime: now.Add(-time.Minute),
		},
		bets:   []sqlc.Bet{{ID: 5, Side: "A", Amount: 10}},
		totals: []sqlc.ListEventPoolTotalsRow{},
		activeTotals: []sqlc.ListActiveEventPoolTotalsRow{
			{Side: "A", Amount: 20},
			{Side: "B", Amount: 80},
		},
	}

	c, w, _ := makeMyBetsStreamRequest("/mybets?eventID=3")
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	routes.MyBets(c, queries, nil, nil)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}

	events := parseMyBetsSSE(t, w.Body.String())
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	bets, ok := events[0]["bets"].([]interface{})
	if !ok || len(bets) != 1 {
		t.Fatalf("expected one bet payload, got %v", events[0]["bets"])
	}
	bet, ok := bets[0].(map[string]interface{})
	if !ok {
		t.Fatalf("unexpected bet payload shape")
	}
	if got := int64(bet["payout"].(float64)); got != 50 {
		t.Fatalf("payout = %d, want 50", got)
	}
}

func TestMyBetsStreamUpdatesOnNotification(t *testing.T) {
	t.Parallel()

	event := sqlc.Event{
		ID:      11,
		EndTime: time.Now().Add(time.Hour),
	}
	queries := &myBetsFakeQueries{
		session:     sqlc.Session{UserID: 4},
		activeEvent: event,
		event:       event,
		bets:        []sqlc.Bet{{ID: 1, Side: "A", Amount: 10}},
		activeTotals: []sqlc.ListActiveEventPoolTotalsRow{
			{Side: "A", Amount: 10},
			{Side: "B", Amount: 90},
		},
	}
	notifier := newStubNotifier()

	c, w, cancel := makeMyBetsStreamRequest("/mybets")
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	done := make(chan struct{})
	go func() {
		routes.MyBets(c, queries, notifier, nil)
		close(done)
	}()

	waitForWrites(t, w, 1)

	queries.setBets([]sqlc.Bet{{ID: 1, Side: "A", Amount: 20}})
	notifier.Notify(realtime.EventKey(event.ID))

	waitForWrites(t, w, 1)
	cancel()
	<-done

	if queries.sessionTokenValue() != auth.HashToken("token") {
		t.Fatalf("expected hashed token")
	}

	events := parseMyBetsSSE(t, w.Body.String())
	if len(events) < 2 {
		t.Fatalf("expected at least 2 SSE events, got %d", len(events))
	}
	secondBets, ok := events[1]["bets"].([]interface{})
	if !ok || len(secondBets) != 1 {
		t.Fatalf("unexpected second payload: %v", events[1])
	}
	secondBet, ok := secondBets[0].(map[string]interface{})
	if !ok {
		t.Fatalf("unexpected second bet payload")
	}
	if got := int64(secondBet["amount"].(float64)); got != 20 {
		t.Fatalf("amount = %d, want 20", got)
	}
}
