package routes_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/middleware"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type adminFakeStore struct {
	event                sqlc.Event
	eventErr             error
	poolErr              error
	streamSession        sqlc.StreamSession
	streamSessionErr     error
	hasActive            bool
	hasActiveErr         error
	finishedNoWinner     []sqlc.ListFinishedEventsNoWinnerRow
	finishedNoWinnerErr  error
	eventCalled          bool
	poolCallCount        int
	poolCalls            []sqlc.CreateActiveEventPoolParams
	createEventArg       sqlc.CreateEventParams
	songSearchEnabled    bool
	songSearchErr        error
	clearSongSearchErr   error
	clearPlayedSongsErr  error
	songSearchSetCalled  bool
	songRequestsCleared  bool
	playedSongsCleared   bool
	randomSongRequest    sqlc.GetRandomSongRequestRow
	randomSongRequestErr error
}

var registerOnce sync.Once

func (f *adminFakeStore) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	registerOnce.Do(func() { sql.Register("admintest", adminDummyDriver{}) })
	db, _ := sql.Open("admintest", "")
	tx, _ := db.Begin()
	return tx, nil
}

func (f *adminFakeStore) GetActiveStreamSession(ctx context.Context) (sqlc.StreamSession, error) {
	if f.streamSessionErr != nil {
		return sqlc.StreamSession{}, f.streamSessionErr
	}
	return f.streamSession, nil
}

func (f *adminFakeStore) HasActiveEvent(ctx context.Context) (bool, error) {
	if f.hasActiveErr != nil {
		return false, f.hasActiveErr
	}
	return f.hasActive, nil
}

func (f *adminFakeStore) ListFinishedEventsNoWinner(ctx context.Context) ([]sqlc.ListFinishedEventsNoWinnerRow, error) {
	if f.finishedNoWinnerErr != nil {
		return nil, f.finishedNoWinnerErr
	}
	return f.finishedNoWinner, nil
}

func (f *adminFakeStore) CreateEventTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateEventParams) (sqlc.Event, error) {
	f.eventCalled = true
	f.createEventArg = arg
	if f.eventErr != nil {
		return sqlc.Event{}, f.eventErr
	}
	return f.event, nil
}

func (f *adminFakeStore) CreateActiveEventPoolTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateActiveEventPoolParams) (sqlc.ActiveEventPool, error) {
	f.poolCallCount++
	f.poolCalls = append(f.poolCalls, arg)
	if f.poolErr != nil {
		return sqlc.ActiveEventPool{}, f.poolErr
	}
	return sqlc.ActiveEventPool{}, nil
}

func (f *adminFakeStore) SongSearchEnabled(ctx context.Context) (bool, error) {
	if f.songSearchErr != nil {
		return false, f.songSearchErr
	}
	return f.songSearchEnabled, nil
}

func (f *adminFakeStore) SetSongSearchEnabled(ctx context.Context, enabled bool) error {
	if f.songSearchErr != nil {
		return f.songSearchErr
	}
	f.songSearchSetCalled = true
	f.songSearchEnabled = enabled
	return nil
}

func (f *adminFakeStore) ClearSongRequests(ctx context.Context) error {
	if f.clearSongSearchErr != nil {
		return f.clearSongSearchErr
	}
	f.songRequestsCleared = true
	return nil
}

func (f *adminFakeStore) ClearPlayedSongRequests(ctx context.Context) error {
	if f.clearPlayedSongsErr != nil {
		return f.clearPlayedSongsErr
	}
	f.playedSongsCleared = true
	return nil
}

func (f *adminFakeStore) GetRandomSongRequest(ctx context.Context) (sqlc.GetRandomSongRequestRow, error) {
	if f.randomSongRequestErr != nil {
		return sqlc.GetRandomSongRequestRow{}, f.randomSongRequestErr
	}
	return f.randomSongRequest, nil
}

type adminDummyDriver struct{}

func (adminDummyDriver) Open(name string) (driver.Conn, error) { return adminDummyConn{}, nil }

type adminDummyConn struct{}

func (adminDummyConn) Prepare(query string) (driver.Stmt, error) { return nil, nil }
func (adminDummyConn) Close() error                              { return nil }
func (adminDummyConn) Begin() (driver.Tx, error)                 { return adminDummyTx{}, nil }

type adminDummyTx struct{}

func (adminDummyTx) Commit() error   { return nil }
func (adminDummyTx) Rollback() error { return nil }

type payoutFakeStore struct {
	finishedNoWinner    []sqlc.ListFinishedEventsNoWinnerRow
	finishedNoWinnerErr error
	listCalled          bool
	eventID             int32
	winner              string
	err                 error
	called              bool
}

func (p *payoutFakeStore) ListFinishedEventsNoWinner(ctx context.Context) ([]sqlc.ListFinishedEventsNoWinnerRow, error) {
	p.listCalled = true
	if p.finishedNoWinnerErr != nil {
		return nil, p.finishedNoWinnerErr
	}
	return p.finishedNoWinner, nil
}

func (p *payoutFakeStore) PayoutEvent(ctx context.Context, eventID int32, winner string) error {
	p.called = true
	p.eventID = eventID
	p.winner = winner
	return p.err
}

type endSoonFakeStore struct {
	eventID int32
	err     error
	called  bool
}

func (s *endSoonFakeStore) SetActiveEventEndTimeSoon(ctx context.Context) (int32, error) {
	s.called = true
	return s.eventID, s.err
}

type endNowFakeStore struct {
	eventID int32
	err     error
	called  bool
}

func (s *endNowFakeStore) EndActiveEventNow(ctx context.Context) (int32, error) {
	s.called = true
	return s.eventID, s.err
}

type addTimeFakeStore struct {
	eventID int32
	err     error
	called  bool
}

func (s *addTimeFakeStore) AddThirtySecondsToActiveEventEndTime(ctx context.Context) (int32, error) {
	s.called = true
	return s.eventID, s.err
}

type adminPanelAssetAuthQueries struct {
	session sqlc.Session
	user    sqlc.User
}

func (q *adminPanelAssetAuthQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	return q.session, nil
}

func (q *adminPanelAssetAuthQueries) GetUser(ctx context.Context, id int32) (sqlc.User, error) {
	return q.user, nil
}

func TestAdminPanel(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/admin", nil)

	routes.AdminPanel(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "<h1>Create Event</h1>") {
		t.Fatalf("expected HTML form in response")
	}
	if !strings.Contains(w.Body.String(), `name="duration_minutes"`) {
		t.Fatalf("expected duration minutes input in response")
	}
	if strings.Contains(w.Body.String(), `name="start_time"`) {
		t.Fatalf("did not expect legacy start time input")
	}
	if strings.Contains(w.Body.String(), `name="end_time"`) {
		t.Fatalf("did not expect legacy end time input")
	}
	if !strings.Contains(w.Body.String(), `id="endSoonForm"`) {
		t.Fatalf("expected end-soon form in response")
	}
	if !strings.Contains(w.Body.String(), `id="endNowForm"`) {
		t.Fatalf("expected end-now form in response")
	}
	if !strings.Contains(w.Body.String(), `action="/admin/event/end-now"`) {
		t.Fatalf("expected end-now form action in response")
	}
	if !strings.Contains(w.Body.String(), `action="/admin/event/end-soon"`) {
		t.Fatalf("expected end-soon form action in response")
	}
	if !strings.Contains(w.Body.String(), `id="addTimeForm"`) {
		t.Fatalf("expected add-time form in response")
	}
	if !strings.Contains(w.Body.String(), `action="/admin/event/add-time"`) {
		t.Fatalf("expected add-time form action in response")
	}
	if !strings.Contains(w.Body.String(), `id="startStreamSessionForm"`) {
		t.Fatalf("expected start stream session form in response")
	}
	if !strings.Contains(w.Body.String(), `action="/admin/stream-session/start"`) {
		t.Fatalf("expected start stream session action in response")
	}
	if !strings.Contains(w.Body.String(), `id="endStreamSessionForm"`) {
		t.Fatalf("expected end stream session form in response")
	}
	if !strings.Contains(w.Body.String(), `action="/admin/stream-session/end"`) {
		t.Fatalf("expected end stream session action in response")
	}
	if !strings.Contains(w.Body.String(), `src="/admin/assets/admin_panel.js"`) {
		t.Fatalf("expected admin panel JS asset script tag in response")
	}
	if !strings.Contains(w.Body.String(), `id="songSearchStatus"`) {
		t.Fatalf("expected song search status placeholder in response")
	}
	if !strings.Contains(w.Body.String(), `id="enableSongSearchForm"`) {
		t.Fatalf("expected enable song search form in response")
	}
	if !strings.Contains(w.Body.String(), `id="disableSongSearchForm"`) {
		t.Fatalf("expected disable song search form in response")
	}
	if !strings.Contains(w.Body.String(), `id="randomSongRequestDetails"`) {
		t.Fatalf("expected random song request details container in response")
	}
	if !strings.Contains(w.Body.String(), `id="randomSongRequestRefresh"`) {
		t.Fatalf("expected random song request refresh button in response")
	}
	if !strings.Contains(w.Body.String(), `Press the button to pick a random request.`) {
		t.Fatalf("expected idle random song request prompt in response")
	}
	if !strings.Contains(w.Body.String(), `id="randomSongRequestDetails" hidden`) {
		t.Fatalf("expected random song request details to be hidden initially")
	}
}

func TestAdminPanelJS(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/admin/assets/admin_panel.js", nil)

	routes.AdminPanelJS(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if got := w.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/javascript") {
		t.Fatalf("expected javascript content type, got %q", got)
	}
	if !strings.Contains(w.Body.String(), "function handleSubmit(id, url)") {
		t.Fatalf("expected admin panel JS content in response")
	}
	if !strings.Contains(w.Body.String(), "handleSubmit('endNowForm', '/admin/event/end-now');") {
		t.Fatalf("expected end-now submit handler in admin panel JS")
	}
	if !strings.Contains(w.Body.String(), "loadSongSearchStatus();") {
		t.Fatalf("expected song search status loader in admin panel JS")
	}
	if !strings.Contains(w.Body.String(), "handleSubmit('enableSongSearchForm', '/admin/song-search/enable');") {
		t.Fatalf("expected enable song search handler in admin panel JS")
	}
	if strings.Contains(w.Body.String(), "loadRandomSongRequest();") {
		t.Fatalf("did not expect random song request loader to run on page load")
	}
	if !strings.Contains(w.Body.String(), "randomSongRequestRefresh.addEventListener('click', loadRandomSongRequest);") {
		t.Fatalf("expected random song request refresh handler in admin panel JS")
	}
}

func TestAdminPanelJSRouteAdminAccess(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	queries := &adminPanelAssetAuthQueries{
		session: sqlc.Session{UserID: 1},
		user:    sqlc.User{ID: 1, IsAdmin: true},
	}
	r.GET("/admin/assets/admin_panel.js", middleware.Admin(queries), routes.AdminPanelJS)

	req := httptest.NewRequest(http.MethodGet, "/admin/assets/admin_panel.js", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if got := w.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/javascript") {
		t.Fatalf("expected javascript content type, got %q", got)
	}
	if !strings.Contains(w.Body.String(), "handleSubmit('eventForm', '/admin/event');") {
		t.Fatalf("expected admin panel JS handlers in response")
	}
	if !strings.Contains(w.Body.String(), "handleSubmit('endNowForm', '/admin/event/end-now');") {
		t.Fatalf("expected end-now submit handler in response")
	}
	if !strings.Contains(w.Body.String(), "handleSubmit('disableSongSearchForm', '/admin/song-search/disable');") {
		t.Fatalf("expected disable song search submit handler in response")
	}
	if !strings.Contains(w.Body.String(), "fetch('/admin/song-requests/random'") {
		t.Fatalf("expected random song request fetch in response")
	}
}

func TestAdminRandomSongRequest(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{
		randomSongRequest: sqlc.GetRandomSongRequestRow{
			SpotifyTrackID: "track-1",
			TrackName:      "Cruel Summer",
			ArtistNames:    "Taylor Swift",
			AlbumName:      "Lover",
			Username:       "alice",
		},
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/admin/song-requests/random", nil)

	routes.AdminRandomSongRequest(c, store)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["trackName"] != "Cruel Summer" || resp["artistName"] != "Taylor Swift" || resp["albumName"] != "Lover" || resp["userName"] != "alice" {
		t.Fatalf("unexpected response payload: %#v", resp)
	}
}

func TestAdminRandomSongRequestNotFound(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{randomSongRequestErr: sql.ErrNoRows}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/admin/song-requests/random", nil)

	routes.AdminRandomSongRequest(c, store)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "No song requests available" {
		t.Fatalf("unexpected response payload: %#v", resp)
	}
}

func TestAdminRandomSongRequestServerError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{randomSongRequestErr: errors.New("boom")}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/admin/song-requests/random", nil)

	routes.AdminRandomSongRequest(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "Failed to load random song request" {
		t.Fatalf("unexpected response payload: %#v", resp)
	}
}

func TestAdminSongSearchStatus(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{songSearchEnabled: true}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/admin/song-search/status", nil)

	routes.AdminSongSearchStatus(c, store)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp map[string]bool
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if !resp["enabled"] {
		t.Fatalf("expected enabled true, got %#v", resp)
	}
}

type adminSongSearchNotifier struct {
	keys []string
}

func (n *adminSongSearchNotifier) Notify(key string) {
	n.keys = append(n.keys, key)
}

func TestAdminEnableSongSearch(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{}
	notifier := &adminSongSearchNotifier{}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/song-search/enable", nil)

	routes.AdminEnableSongSearch(c, store, notifier)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected status 303, got %d", w.Code)
	}
	if !store.songSearchSetCalled || !store.songSearchEnabled {
		t.Fatalf("expected song search enabled to be persisted")
	}
	if len(notifier.keys) != 1 {
		t.Fatalf("expected notifier call, got %v", notifier.keys)
	}
}

func TestAdminDisableSongSearch(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{songSearchEnabled: true}
	notifier := &adminSongSearchNotifier{}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/song-search/disable", nil)

	routes.AdminDisableSongSearch(c, store, notifier)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected status 303, got %d", w.Code)
	}
	if !store.songSearchSetCalled || store.songSearchEnabled {
		t.Fatalf("expected song search disabled to be persisted")
	}
	if !store.songRequestsCleared {
		t.Fatalf("expected song requests to be cleared")
	}
	if !store.playedSongsCleared {
		t.Fatalf("expected played song requests to be cleared")
	}
	if len(notifier.keys) != 1 {
		t.Fatalf("expected notifier call, got %v", notifier.keys)
	}
}

func TestAdminDisableSongSearchClearRequestsFailure(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{
		songSearchEnabled:  true,
		clearSongSearchErr: errors.New("boom"),
	}
	notifier := &adminSongSearchNotifier{}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/song-search/disable", nil)

	routes.AdminDisableSongSearch(c, store, notifier)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	if !store.songSearchSetCalled || store.songSearchEnabled {
		t.Fatalf("expected song search disabled before clear failure")
	}
	if store.songRequestsCleared {
		t.Fatalf("expected song requests clear to fail")
	}
	if len(notifier.keys) != 0 {
		t.Fatalf("expected no notifier call, got %v", notifier.keys)
	}
}

func TestAdminDisableSongSearchClearPlayedSongsFailure(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{
		songSearchEnabled:   true,
		clearPlayedSongsErr: errors.New("boom"),
	}
	notifier := &adminSongSearchNotifier{}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/song-search/disable", nil)

	routes.AdminDisableSongSearch(c, store, notifier)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	if !store.songSearchSetCalled || store.songSearchEnabled {
		t.Fatalf("expected song search disabled before clear failure")
	}
	if !store.songRequestsCleared {
		t.Fatalf("expected queued song requests to be cleared before played song failure")
	}
	if store.playedSongsCleared {
		t.Fatalf("expected played song request clear to fail")
	}
	if len(notifier.keys) != 0 {
		t.Fatalf("expected no notifier call, got %v", notifier.keys)
	}
}

func TestAdminCreateEventSuccess(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{event: sqlc.Event{ID: 1}, streamSession: sqlc.StreamSession{ID: 1, Status: "active"}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Test Event")
	form.Set("description", "Desc")
	form.Set("duration_minutes", "60")
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)
	res := w.Result()

	if loc := res.Header.Get("Location"); loc != "/admin" {
		t.Fatalf("expected redirect to /admin, got %s", loc)
	}
	if !store.eventCalled {
		t.Fatalf("expected CreateEventTx to be called")
	}
	if store.poolCallCount != 200 {
		t.Fatalf("expected 200 CreateActiveEventPoolTx calls, got %d", store.poolCallCount)
	}

	const expectedSeedAmount int64 = 1000
	seedCounts := map[string]int{}
	for _, call := range store.poolCalls {
		if call.Amount == expectedSeedAmount {
			seedCounts[call.Side]++
			if call.Bucket != 0 {
				t.Fatalf("expected seeded bucket 0, got %d", call.Bucket)
			}
		} else if call.Amount != 0 {
			t.Fatalf("expected non-seed buckets to be zero, got %d", call.Amount)
		}
	}
	if len(seedCounts) != 2 || seedCounts["A"] != 1 || seedCounts["B"] != 1 {
		t.Fatalf("expected exactly one seeded bucket per side, got %#v", seedCounts)
	}

	if store.createEventArg.SideAColor != "#3b82f6" {
		t.Fatalf("expected default Side A color, got %s", store.createEventArg.SideAColor)
	}
	if store.createEventArg.SideBColor != "#ef4444" {
		t.Fatalf("expected default Side B color, got %s", store.createEventArg.SideBColor)
	}
	if !store.createEventArg.EndTime.After(store.createEventArg.StartTime) {
		t.Fatalf("expected end time to be after start time")
	}
	duration := store.createEventArg.EndTime.Sub(store.createEventArg.StartTime)
	if duration < 59*time.Minute || duration > 61*time.Minute {
		t.Fatalf("expected duration close to 60 minutes, got %s", duration)
	}
}

func TestAdminCreateEventPreservesExplicitColors(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{event: sqlc.Event{ID: 1}, streamSession: sqlc.StreamSession{ID: 1, Status: "active"}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Color Override Event")
	form.Set("duration_minutes", "60")
	form.Set("sideA", "New England Patriots")
	form.Set("sideB", "Miami Dolphins")
	form.Set("sideAColor", "#ffffff")
	form.Set("sideBColor", "#000000")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if store.createEventArg.SideAColor != "#ffffff" {
		t.Fatalf("expected explicit side A color to be preserved, got %s", store.createEventArg.SideAColor)
	}
	if store.createEventArg.SideBColor != "#000000" {
		t.Fatalf("expected explicit side B color to be preserved, got %s", store.createEventArg.SideBColor)
	}
}

func TestAdminCreateEventMissingFields(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", nil)
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "missing required fields" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
}

func TestAdminCreateEventInvalidDurationMinutes(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Test Event")
	form.Set("duration_minutes", "bad-value")
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "invalid duration minutes" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
}

func TestAdminCreateEventDurationMinutesOutOfRange(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Test Event")
	form.Set("duration_minutes", "241")
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "duration minutes must be between 1 and 240" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
}

func TestAdminCreateEventPoolError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{event: sqlc.Event{ID: 1}, poolErr: errors.New("boom"), streamSession: sqlc.StreamSession{ID: 1, Status: "active"}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Test Event")
	form.Set("duration_minutes", "60")
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "boom" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.poolCallCount != 1 {
		t.Fatalf("expected first pool creation to fail")
	}
}

func TestAdminCreateEventActiveEventExists(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{hasActive: true, streamSession: sqlc.StreamSession{ID: 1, Status: "active"}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Another Event")
	form.Set("duration_minutes", "120")
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "cannot create event while another active event exists" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.eventCalled {
		t.Fatalf("CreateEventTx should not be called when active event exists")
	}
}

func TestAdminCreateEventActiveEventExistsBlocksShortDuration(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{hasActive: true, streamSession: sqlc.StreamSession{ID: 1, Status: "active"}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Past Event")
	form.Set("duration_minutes", "1")
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "cannot create event while another active event exists" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.eventCalled {
		t.Fatalf("CreateEventTx should not be called when active event exists")
	}
}

func TestAdminCreateEventActiveEventCheckError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{hasActiveErr: errors.New("db check failed"), streamSession: sqlc.StreamSession{ID: 1, Status: "active"}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Another Event")
	form.Set("duration_minutes", "120")
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "db check failed" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.eventCalled {
		t.Fatalf("CreateEventTx should not be called when active check fails")
	}
}

func TestAdminCreateEventBlocksWhenPreviousEventUnpaid(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{
		finishedNoWinner: []sqlc.ListFinishedEventsNoWinnerRow{{ID: 99, Name: "Ended Event"}},
		streamSession:    sqlc.StreamSession{ID: 1, Status: "active"},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Another Event")
	form.Set("duration_minutes", "120")
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "cannot create event until previous event is paid out" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.eventCalled {
		t.Fatalf("CreateEventTx should not be called when previous event is unpaid")
	}
}

func TestAdminCreateEventNoActiveStreamSession(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{streamSessionErr: sql.ErrNoRows}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Another Event")
	form.Set("duration_minutes", "120")
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "cannot create event without an active stream session" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.eventCalled {
		t.Fatalf("CreateEventTx should not be called when no active stream session exists")
	}
}

func TestAdminCreateEventActiveStreamSessionCheckError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &adminFakeStore{streamSessionErr: errors.New("failed to check active stream session")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("name", "Another Event")
	form.Set("duration_minutes", "120")
	form.Set("sideA", "A")
	form.Set("sideB", "B")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminCreateEvent(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "failed to check active stream session" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.eventCalled {
		t.Fatalf("CreateEventTx should not be called when stream session check fails")
	}
}

func TestAdminPayoutEventSuccess(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{finishedNoWinner: []sqlc.ListFinishedEventsNoWinnerRow{{ID: 1, Name: "Ended"}}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("winner", "A")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)
	res := w.Result()

	if loc := res.Header.Get("Location"); loc != "/admin" {
		t.Fatalf("expected redirect to /admin, got %s", loc)
	}
	if !store.called {
		t.Fatalf("expected PayoutEvent to be called")
	}
	if !store.listCalled {
		t.Fatalf("expected ListFinishedEventsNoWinner to be called")
	}
	if store.eventID != 1 || store.winner != "A" {
		t.Fatalf("unexpected arguments: id=%d winner=%s", store.eventID, store.winner)
	}
}

func TestAdminPayoutEventMissingFields(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", nil)
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "missing required fields" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.called {
		t.Fatalf("PayoutEvent should not be called on missing fields")
	}
	if store.listCalled {
		t.Fatalf("ListFinishedEventsNoWinner should not be called on missing fields")
	}
}

func TestAdminPayoutEventNoPendingEvent(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("winner", "A")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "no event pending payout" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.called {
		t.Fatalf("PayoutEvent should not be called when there is no pending event")
	}
	if !store.listCalled {
		t.Fatalf("ListFinishedEventsNoWinner should be called")
	}
}

func TestAdminPayoutEventFetchPendingEventError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{finishedNoWinnerErr: errors.New("boom")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("winner", "A")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "failed to fetch pending payout event" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if store.called {
		t.Fatalf("PayoutEvent should not be called when pending event fetch fails")
	}
	if !store.listCalled {
		t.Fatalf("ListFinishedEventsNoWinner should be called")
	}
}

func TestAdminPayoutEventStoreError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{
		finishedNoWinner: []sqlc.ListFinishedEventsNoWinnerRow{{ID: 1, Name: "Ended"}},
		err:              errors.New("boom"),
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("winner", "A")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "failed to payout event" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected PayoutEvent to be called")
	}
	if !store.listCalled {
		t.Fatalf("expected ListFinishedEventsNoWinner to be called")
	}
}

func TestAdminPayoutEventInvalidSide(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{
		finishedNoWinner: []sqlc.ListFinishedEventsNoWinnerRow{{ID: 1, Name: "Ended"}},
		err:              dbpkg.ErrInvalidWinnerSide,
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("winner", "C")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "invalid winner side" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected PayoutEvent to be called")
	}
	if !store.listCalled {
		t.Fatalf("expected ListFinishedEventsNoWinner to be called")
	}
}

func TestAdminPayoutEventAlreadyPaid(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &payoutFakeStore{
		finishedNoWinner: []sqlc.ListFinishedEventsNoWinnerRow{{ID: 1, Name: "Ended"}},
		err:              dbpkg.ErrEventAlreadyPaidOut,
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	form := url.Values{}
	form.Set("winner", "A")

	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/payout", strings.NewReader(form.Encode()))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminPayoutEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "event already paid out" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected PayoutEvent to be called")
	}
	if !store.listCalled {
		t.Fatalf("expected ListFinishedEventsNoWinner to be called")
	}
}

func TestAdminEndActiveEventSoonSuccess(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &endSoonFakeStore{eventID: 77}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event/end-soon", strings.NewReader(""))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminEndActiveEventSoon(c, store)
	res := w.Result()

	if loc := res.Header.Get("Location"); loc != "/admin" {
		t.Fatalf("expected redirect to /admin, got %s", loc)
	}
	if !store.called {
		t.Fatalf("expected SetActiveEventEndTimeSoon to be called")
	}
}

func TestAdminEndActiveEventSoonNoActiveEvent(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &endSoonFakeStore{err: sql.ErrNoRows}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event/end-soon", strings.NewReader(""))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminEndActiveEventSoon(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "no active event" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected SetActiveEventEndTimeSoon to be called")
	}
}

func TestAdminEndActiveEventSoonStoreError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &endSoonFakeStore{err: errors.New("boom")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event/end-soon", strings.NewReader(""))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminEndActiveEventSoon(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "failed to update active event end time" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected SetActiveEventEndTimeSoon to be called")
	}
}

func TestAdminEndActiveEventNowSuccess(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &endNowFakeStore{eventID: 91}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event/end-now", strings.NewReader(""))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminEndActiveEventNow(c, store)
	res := w.Result()

	if loc := res.Header.Get("Location"); loc != "/admin" {
		t.Fatalf("expected redirect to /admin, got %s", loc)
	}
	if !store.called {
		t.Fatalf("expected EndActiveEventNow to be called")
	}
}

func TestAdminEndActiveEventNowNoActiveEvent(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &endNowFakeStore{err: sql.ErrNoRows}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event/end-now", strings.NewReader(""))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminEndActiveEventNow(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "no active event" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected EndActiveEventNow to be called")
	}
}

func TestAdminEndActiveEventNowStoreError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &endNowFakeStore{err: errors.New("boom")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event/end-now", strings.NewReader(""))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminEndActiveEventNow(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "failed to end active event" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected EndActiveEventNow to be called")
	}
}

func TestAdminAddTimeToActiveEventSuccess(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &addTimeFakeStore{eventID: 88}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event/add-time", strings.NewReader(""))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminAddTimeToActiveEvent(c, store)
	res := w.Result()

	if loc := res.Header.Get("Location"); loc != "/admin" {
		t.Fatalf("expected redirect to /admin, got %s", loc)
	}
	if !store.called {
		t.Fatalf("expected AddThirtySecondsToActiveEventEndTime to be called")
	}
}

func TestAdminAddTimeToActiveEventNoActiveEvent(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &addTimeFakeStore{err: sql.ErrNoRows}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event/add-time", strings.NewReader(""))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminAddTimeToActiveEvent(c, store)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "no active event" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected AddThirtySecondsToActiveEventEndTime to be called")
	}
}

func TestAdminAddTimeToActiveEventStoreError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	store := &addTimeFakeStore{err: errors.New("boom")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/admin/event/add-time", strings.NewReader(""))
	c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	routes.AdminAddTimeToActiveEvent(c, store)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "failed to extend active event end time" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
	if !store.called {
		t.Fatalf("expected AddThirtySecondsToActiveEventEndTime to be called")
	}
}
