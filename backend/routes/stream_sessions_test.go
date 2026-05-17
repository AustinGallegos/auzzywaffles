package routes_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type streamSessionsFakeStore struct {
	activeSession sqlc.StreamSession
	activeErr     error
	createSession sqlc.StreamSession
	createErr     error
	createCalled  bool
	endSession    sqlc.StreamSession
	endWins       int
	endErr        error
	endCalled     bool

	latestEndedSession sqlc.StreamSession
	latestEndedErr     error
	leaders            []sqlc.ListStreamSessionLeadersRow
	leadersErr         error
	leadersParams      sqlc.ListStreamSessionLeadersParams
	session            sqlc.Session
	sessionErr         error
	token              string
	rank               int64
	rankErr            error
	profit             int64
	profitErr          error
}

func (f *streamSessionsFakeStore) GetActiveStreamSession(ctx context.Context) (sqlc.StreamSession, error) {
	return f.activeSession, f.activeErr
}

func (f *streamSessionsFakeStore) CreateStreamSession(ctx context.Context) (sqlc.StreamSession, error) {
	f.createCalled = true
	return f.createSession, f.createErr
}

func (f *streamSessionsFakeStore) EndActiveStreamSessionAndRecordWinners(ctx context.Context) (sqlc.StreamSession, int, error) {
	f.endCalled = true
	return f.endSession, f.endWins, f.endErr
}

func (f *streamSessionsFakeStore) GetLatestEndedStreamSession(ctx context.Context) (sqlc.StreamSession, error) {
	return f.latestEndedSession, f.latestEndedErr
}

func (f *streamSessionsFakeStore) ListStreamSessionLeaders(ctx context.Context, arg sqlc.ListStreamSessionLeadersParams) ([]sqlc.ListStreamSessionLeadersRow, error) {
	f.leadersParams = arg
	return f.leaders, f.leadersErr
}

func (f *streamSessionsFakeStore) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.token = token
	return f.session, f.sessionErr
}

func (f *streamSessionsFakeStore) GetUserStreamSessionRank(ctx context.Context, arg sqlc.GetUserStreamSessionRankParams) (int64, error) {
	return f.rank, f.rankErr
}

func (f *streamSessionsFakeStore) GetUserStreamSessionProfit(ctx context.Context, arg sqlc.GetUserStreamSessionProfitParams) (int64, error) {
	return f.profit, f.profitErr
}

func TestAdminStartStreamSession(t *testing.T) {
	t.Parallel()

	t.Run("rejects when active session already exists", func(t *testing.T) {
		t.Parallel()
		q := &streamSessionsFakeStore{activeSession: sqlc.StreamSession{ID: 10}}
		c, w := makeRequest(http.MethodPost, "/admin/stream-session/start", "")

		routes.AdminStartStreamSession(c, q)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", w.Code)
		}
		if q.createCalled {
			t.Fatalf("did not expect create call when session is active")
		}
	})

	t.Run("starts a stream session", func(t *testing.T) {
		t.Parallel()
		q := &streamSessionsFakeStore{activeErr: sql.ErrNoRows, createSession: sqlc.StreamSession{ID: 12}}
		c, w := makeRequest(http.MethodPost, "/admin/stream-session/start", "")

		routes.AdminStartStreamSession(c, q)

		if loc := w.Result().Header.Get("Location"); loc != "/admin" {
			t.Fatalf("expected redirect to /admin, got %q", loc)
		}
		if !q.createCalled {
			t.Fatalf("expected create stream session call")
		}
	})
}

func TestAdminEndStreamSession(t *testing.T) {
	t.Parallel()

	t.Run("returns bad request when no active session", func(t *testing.T) {
		t.Parallel()
		q := &streamSessionsFakeStore{endErr: sql.ErrNoRows}
		c, w := makeRequest(http.MethodPost, "/admin/stream-session/end", "")

		routes.AdminEndStreamSession(c, q)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", w.Code)
		}
		if !q.endCalled {
			t.Fatalf("expected end call")
		}
	})

	t.Run("ends a stream session", func(t *testing.T) {
		t.Parallel()
		q := &streamSessionsFakeStore{
			endSession: sqlc.StreamSession{ID: 2, EndedAt: sql.NullTime{Time: time.Now(), Valid: true}},
			endWins:    3,
		}
		c, w := makeRequest(http.MethodPost, "/admin/stream-session/end", "")

		routes.AdminEndStreamSession(c, q)

		if loc := w.Result().Header.Get("Location"); loc != "/admin" {
			t.Fatalf("expected redirect to /admin, got %q", loc)
		}
	})
}

func TestStreamStandings(t *testing.T) {
	t.Parallel()

	leaders := []sqlc.ListStreamSessionLeadersRow{{Username: "alice", Profit: 100}, {Username: "bob", Profit: 50}}

	t.Run("uses active stream session for current standings", func(t *testing.T) {
		t.Parallel()
		q := &streamSessionsFakeStore{
			activeSession: sqlc.StreamSession{ID: 9, Status: "active"},
			leaders:       leaders,
		}
		c, w := makeRequest(http.MethodGet, "/stream-standings", "")

		routes.StreamStandings(c, q)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", w.Code)
		}

		var resp struct {
			Mode    string `json:"mode"`
			Title   string `json:"title"`
			Leaders []struct {
				Username string `json:"username"`
				Profit   int64  `json:"profit"`
			} `json:"leaders"`
		}
		parseResponse(t, w, &resp)

		if resp.Mode != "current" || resp.Title != "Current Standings" {
			t.Fatalf("unexpected header: mode=%q title=%q", resp.Mode, resp.Title)
		}
		if len(resp.Leaders) != 2 || resp.Leaders[0].Username != "alice" {
			t.Fatalf("unexpected leaders: %#v", resp.Leaders)
		}
		if q.leadersParams.ID != 9 || q.leadersParams.Limit != 9 || q.leadersParams.Offset != 0 {
			t.Fatalf("unexpected leaders params: %#v", q.leadersParams)
		}
	})

	t.Run("falls back to prior standings", func(t *testing.T) {
		t.Parallel()
		q := &streamSessionsFakeStore{
			activeErr:          sql.ErrNoRows,
			latestEndedSession: sqlc.StreamSession{ID: 4, Status: "ended", EndedAt: sql.NullTime{Time: time.Now(), Valid: true}},
			leaders:            leaders,
		}
		c, w := makeRequest(http.MethodGet, "/stream-standings", "")

		routes.StreamStandings(c, q)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", w.Code)
		}
		var resp struct {
			Mode     string `json:"mode"`
			Subtitle string `json:"subtitle"`
		}
		parseResponse(t, w, &resp)
		if resp.Mode != "prior" || resp.Subtitle != "From Previous Stream" {
			t.Fatalf("unexpected mode/subtitle: %#v", resp)
		}
	})

	t.Run("returns empty list when no sessions exist", func(t *testing.T) {
		t.Parallel()
		q := &streamSessionsFakeStore{activeErr: sql.ErrNoRows, latestEndedErr: sql.ErrNoRows}
		c, w := makeRequest(http.MethodGet, "/stream-standings", "")

		routes.StreamStandings(c, q)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", w.Code)
		}
		var resp struct {
			Leaders []map[string]any `json:"leaders"`
		}
		parseResponse(t, w, &resp)
		if len(resp.Leaders) != 0 {
			t.Fatalf("expected empty leaders, got %#v", resp.Leaders)
		}
	})

	t.Run("includes logged-in user rank and profit", func(t *testing.T) {
		t.Parallel()
		q := &streamSessionsFakeStore{
			activeSession: sqlc.StreamSession{ID: 9, Status: "active"},
			leaders:       leaders,
			session:       sqlc.Session{UserID: 44},
			rank:          2,
			profit:        -15,
		}
		c, w := makeRequest(http.MethodGet, "/stream-standings", "", &http.Cookie{Name: "session_token", Value: "tok"})

		routes.StreamStandings(c, q)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", w.Code)
		}
		var resp struct {
			YourRank   *int64 `json:"yourRank"`
			YourProfit *int64 `json:"yourProfit"`
		}
		parseResponse(t, w, &resp)
		if resp.YourRank == nil || *resp.YourRank != 2 {
			t.Fatalf("unexpected yourRank: %v", resp.YourRank)
		}
		if resp.YourProfit == nil || *resp.YourProfit != -15 {
			t.Fatalf("unexpected yourProfit: %v", resp.YourProfit)
		}
		if q.token != auth.HashToken("tok") {
			t.Fatalf("expected hashed token, got %q", q.token)
		}
	})

	t.Run("returns server error when active query fails", func(t *testing.T) {
		t.Parallel()
		q := &streamSessionsFakeStore{activeErr: errors.New("db exploded")}
		c, w := makeRequest(http.MethodGet, "/stream-standings", "")

		routes.StreamStandings(c, q)

		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", w.Code)
		}
		var resp map[string]string
		parseResponse(t, w, &resp)
		if resp["error"] == "" {
			t.Fatalf("expected error response")
		}
	})
}
