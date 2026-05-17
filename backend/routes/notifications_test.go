package routes_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/middleware"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type notificationsFakeQueries struct {
	session    sqlc.Session
	sessionErr error

	mu             sync.Mutex
	sessionToken   string
	notifications  []sqlc.ListUnreadNotificationsByUserRow
	listErr        error
	lastListUserID int32
	markCalled     bool
	lastMark       sqlc.MarkNotificationsSeenParams
	markErr        error
}

func (f *notificationsFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.mu.Lock()
	f.sessionToken = token
	f.mu.Unlock()
	return f.session, f.sessionErr
}

func (f *notificationsFakeQueries) ListUnreadNotificationsByUser(ctx context.Context, userID int32) ([]sqlc.ListUnreadNotificationsByUserRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastListUserID = userID
	if f.listErr != nil {
		return nil, f.listErr
	}
	rows := make([]sqlc.ListUnreadNotificationsByUserRow, len(f.notifications))
	copy(rows, f.notifications)
	return rows, nil
}

func (f *notificationsFakeQueries) MarkNotificationsSeen(ctx context.Context, arg sqlc.MarkNotificationsSeenParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.markCalled = true
	f.lastMark = arg
	return f.markErr
}

func (f *notificationsFakeQueries) setNotifications(rows []sqlc.ListUnreadNotificationsByUserRow) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notifications = append([]sqlc.ListUnreadNotificationsByUserRow(nil), rows...)
}

func (f *notificationsFakeQueries) sessionTokenValue() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sessionToken
}

func (f *notificationsFakeQueries) lastListUser() int32 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastListUserID
}

func (f *notificationsFakeQueries) lastMarkParams() (sqlc.MarkNotificationsSeenParams, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastMark, f.markCalled
}

func (f *notificationsFakeQueries) markWasCalled() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.markCalled
}

type streamRecorder struct {
	*httptest.ResponseRecorder
	writes chan struct{}
}

func newStreamRecorder() *streamRecorder {
	return &streamRecorder{
		ResponseRecorder: httptest.NewRecorder(),
		writes:           make(chan struct{}, 10),
	}
}

func (s *streamRecorder) Write(b []byte) (int, error) {
	select {
	case s.writes <- struct{}{}:
	default:
	}
	return s.ResponseRecorder.Write(b)
}

func (s *streamRecorder) Flush() {}

func makeNotificationsStreamRequest(path string) (*gin.Context, *streamRecorder, context.CancelFunc) {
	gin.SetMode(gin.TestMode)
	w := newStreamRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest(http.MethodGet, path, nil)
	ctx, cancel := context.WithCancel(req.Context())
	req = req.WithContext(ctx)
	c.Request = req
	return c, w, cancel
}

func waitForWrites(t *testing.T, recorder *streamRecorder, count int) {
	t.Helper()
	for i := 0; i < count; i++ {
		select {
		case <-recorder.writes:
		case <-time.After(time.Second):
			t.Fatalf("timeout waiting for write %d", i+1)
		}
	}
}

func parseNotificationsSSE(t *testing.T, body string) []map[string]interface{} {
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

func TestNotifications_Unauthorized(t *testing.T) {
	t.Parallel()
	c, w := makeRequest(http.MethodGet, "/notifications", "")
	routes.Notifications(c, &notificationsFakeQueries{}, newStubNotifier(), nil)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("unexpected status: %d", w.Code)
	}
	var resp map[string]string
	parseResponse(t, w, &resp)
	if resp["error"] != "Invalid session" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
}

func TestNotifications_Empty(t *testing.T) {
	t.Parallel()
	queries := &notificationsFakeQueries{
		session: sqlc.Session{UserID: 42},
	}
	notifier := newStubNotifier()

	c, w, cancel := makeNotificationsStreamRequest("/notifications")
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	done := make(chan struct{})
	go func() {
		routes.Notifications(c, queries, notifier, nil)
		close(done)
	}()

	waitForWrites(t, w, 1)
	cancel()
	<-done

	if queries.sessionTokenValue() != auth.HashToken("token") {
		t.Fatalf("expected hashed token to be used")
	}
	if queries.lastListUser() != 42 {
		t.Fatalf("expected ListUnreadNotificationsByUser to be called with userID 42")
	}

	events := parseNotificationsSSE(t, w.Body.String())
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	notifications, ok := events[0]["notifications"].([]interface{})
	if !ok {
		t.Fatalf("notifications payload missing")
	}
	if len(notifications) != 0 {
		t.Fatalf("expected empty notifications, got %v", notifications)
	}
}

func TestNotifications_StreamUpdates(t *testing.T) {
	t.Parallel()
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	queries := &notificationsFakeQueries{
		session: sqlc.Session{UserID: 7},
	}
	queries.setNotifications([]sqlc.ListUnreadNotificationsByUserRow{{
		UserID:    7,
		EventID:   10,
		BetID:     20,
		Result:    "win",
		NetAmount: 1500,
		Seen:      false,
		CreatedAt: now,
		UpdatedAt: now,
		EventName: "First Event",
		StartTime: now,
		EndTime:   now.Add(time.Hour),
		SideA:     "Alpha",
		SideB:     "Beta",
		Side:      "Alpha",
	}})

	notifier := newStubNotifier()

	c, w, cancel := makeNotificationsStreamRequest("/notifications")
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	done := make(chan struct{})
	go func() {
		routes.Notifications(c, queries, notifier, nil)
		close(done)
	}()

	waitForWrites(t, w, 1)

	queries.setNotifications([]sqlc.ListUnreadNotificationsByUserRow{{
		UserID:    7,
		EventID:   10,
		BetID:     20,
		Result:    "win",
		NetAmount: 2000,
		Seen:      false,
		CreatedAt: now,
		UpdatedAt: now.Add(2 * time.Minute),
		EventName: "Updated Event",
		StartTime: now,
		EndTime:   now.Add(time.Hour),
		SideA:     "Alpha",
		SideB:     "Beta",
		Side:      "Alpha",
	}})
	notifier.Notify(realtime.UserKey(7))

	waitForWrites(t, w, 1)
	cancel()
	<-done

	events := parseNotificationsSSE(t, w.Body.String())
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}

	first := events[0]["notifications"].([]interface{})
	if len(first) != 1 {
		t.Fatalf("expected 1 notification in first event, got %d", len(first))
	}
	firstNotif := first[0].(map[string]interface{})
	if firstNotif["net_amount"].(float64) != 1500 {
		t.Fatalf("unexpected net_amount: %v", firstNotif["net_amount"])
	}
	betIDs, ok := firstNotif["bet_ids"].([]interface{})
	if !ok {
		t.Fatalf("bet_ids missing or wrong type")
	}
	if len(betIDs) != 1 || int(betIDs[0].(float64)) != 20 {
		t.Fatalf("unexpected bet_ids: %v", betIDs)
	}
	if firstNotif["side"].(string) != "Alpha" {
		t.Fatalf("unexpected side: %v", firstNotif["side"])
	}
	eventMeta := firstNotif["event"].(map[string]interface{})
	if eventMeta["name"].(string) != "First Event" {
		t.Fatalf("unexpected event name: %v", eventMeta["name"])
	}

	second := events[1]["notifications"].([]interface{})
	if len(second) != 1 {
		t.Fatalf("expected 1 notification in second event, got %d", len(second))
	}
	secondNotif := second[0].(map[string]interface{})
	if secondNotif["net_amount"].(float64) != 2000 {
		t.Fatalf("unexpected net_amount after update: %v", secondNotif["net_amount"])
	}
	if secondNotif["updated_at"].(string) == firstNotif["updated_at"].(string) {
		t.Fatalf("expected updated_at to change")
	}
	updatedBetIDs, ok := secondNotif["bet_ids"].([]interface{})
	if !ok {
		t.Fatalf("bet_ids missing after update")
	}
	if len(updatedBetIDs) != 1 || int(updatedBetIDs[0].(float64)) != 20 {
		t.Fatalf("unexpected bet_ids after update: %v", updatedBetIDs)
	}

	if queries.sessionTokenValue() != auth.HashToken("token") {
		t.Fatalf("expected hashed token to be used")
	}
}

func TestNotifications_AggregatesMultipleBets(t *testing.T) {
	t.Parallel()
	base := time.Date(2024, 2, 1, 12, 0, 0, 0, time.UTC)
	queries := &notificationsFakeQueries{
		session: sqlc.Session{UserID: 11},
	}
	queries.setNotifications([]sqlc.ListUnreadNotificationsByUserRow{
		{
			UserID:    11,
			EventID:   99,
			BetID:     30,
			Result:    "win",
			NetAmount: 750,
			Seen:      false,
			CreatedAt: base.Add(-1 * time.Minute),
			UpdatedAt: base,
			EventName: "Championship",
			StartTime: base,
			EndTime:   base.Add(2 * time.Hour),
			SideA:     "Wolves",
			SideB:     "Kings",
			Side:      "Wolves",
		},
		{
			UserID:    11,
			EventID:   99,
			BetID:     31,
			Result:    "win",
			NetAmount: 250,
			Seen:      false,
			CreatedAt: base.Add(-2 * time.Minute),
			UpdatedAt: base.Add(5 * time.Minute),
			EventName: "Championship",
			StartTime: base,
			EndTime:   base.Add(2 * time.Hour),
			SideA:     "Wolves",
			SideB:     "Kings",
			Side:      "Wolves",
		},
	})

	notifier := newStubNotifier()

	c, w, cancel := makeNotificationsStreamRequest("/notifications")
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	done := make(chan struct{})
	go func() {
		routes.Notifications(c, queries, notifier, nil)
		close(done)
	}()

	waitForWrites(t, w, 1)
	cancel()
	<-done

	events := parseNotificationsSSE(t, w.Body.String())
	if len(events) != 1 {
		t.Fatalf("expected 1 SSE event, got %d", len(events))
	}

	notifications, ok := events[0]["notifications"].([]interface{})
	if !ok {
		t.Fatalf("missing notifications payload")
	}
	if len(notifications) != 1 {
		t.Fatalf("expected 1 aggregated notification, got %d", len(notifications))
	}

	notif := notifications[0].(map[string]interface{})
	if notif["net_amount"].(float64) != 1000 {
		t.Fatalf("expected aggregated net_amount of 1000, got %v", notif["net_amount"])
	}
	betIDs, ok := notif["bet_ids"].([]interface{})
	if !ok {
		t.Fatalf("missing bet_ids in aggregated payload")
	}
	if len(betIDs) != 2 {
		t.Fatalf("expected 2 bet_ids, got %d", len(betIDs))
	}
	if int(betIDs[0].(float64)) != 30 || int(betIDs[1].(float64)) != 31 {
		t.Fatalf("unexpected bet_ids order: %v", betIDs)
	}
	if notif["side"].(string) != "Wolves" {
		t.Fatalf("unexpected side: %v", notif["side"])
	}

	createdAt := notif["created_at"].(string)
	if createdAt != base.Add(-2*time.Minute).Format(time.RFC3339Nano) {
		t.Fatalf("unexpected created_at: %s", createdAt)
	}
	updatedAt := notif["updated_at"].(string)
	if updatedAt != base.Add(5*time.Minute).Format(time.RFC3339Nano) {
		t.Fatalf("unexpected updated_at: %s", updatedAt)
	}
}

func TestMarkNotificationSeen_CSRFRequired(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	queries := &notificationsFakeQueries{
		session: sqlc.Session{UserID: 5, CsrfToken: auth.HashToken("valid")},
	}

	router := gin.New()
	router.Use(middleware.CSRF(queries))
	router.POST("/notifications/:id/dismiss", func(c *gin.Context) { routes.MarkNotificationSeen(c, queries) })

	body := strings.NewReader(`{"bet_ids":[1]}`)
	req := httptest.NewRequest(http.MethodPost, "/notifications/12/dismiss", body)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", w.Code)
	}
	if queries.markWasCalled() {
		t.Fatalf("MarkNotificationSeen should not be called when CSRF missing")
	}
}

func TestMarkNotificationSeen_Success(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	queries := &notificationsFakeQueries{
		session: sqlc.Session{UserID: 9, CsrfToken: auth.HashToken("csrf-token")},
	}

	router := gin.New()
	router.Use(middleware.CSRF(queries))
	router.POST("/notifications/:id/dismiss", func(c *gin.Context) { routes.MarkNotificationSeen(c, queries) })

	body := strings.NewReader(`{"bet_ids":[33,44]}`)
	req := httptest.NewRequest(http.MethodPost, "/notifications/21/dismiss", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", "csrf-token")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", w.Code)
	}
	mark, ok := queries.lastMarkParams()
	if !ok {
		t.Fatalf("MarkNotificationSeen not called")
	}
	if mark.UserID != 9 || mark.EventID != 21 {
		t.Fatalf("unexpected MarkNotificationSeen params: %+v", mark)
	}
	if len(mark.BetIds) != 2 || mark.BetIds[0] != 33 || mark.BetIds[1] != 44 {
		t.Fatalf("unexpected bet IDs: %v", mark.BetIds)
	}
	if queries.sessionTokenValue() != auth.HashToken("token") {
		t.Fatalf("expected hashed token to be used for session lookup")
	}
}
