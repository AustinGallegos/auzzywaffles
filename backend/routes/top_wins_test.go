package routes_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type topWinsFakeQueries struct {
	leaders    []sqlc.ListTopWinsRow
	leadersErr error
	session    sqlc.Session
	sessionErr error
	rank       int64
	rankErr    error
	wins       int64
	winsErr    error
	token      string
	params     sqlc.ListTopWinsParams
}

func (f *topWinsFakeQueries) ListTopWins(ctx context.Context, arg sqlc.ListTopWinsParams) ([]sqlc.ListTopWinsRow, error) {
	f.params = arg
	return f.leaders, f.leadersErr
}

func (f *topWinsFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.token = token
	return f.session, f.sessionErr
}

func (f *topWinsFakeQueries) GetUserWinRank(ctx context.Context, userID int32) (int64, error) {
	return f.rank, f.rankErr
}

func (f *topWinsFakeQueries) GetUserWins(ctx context.Context, userID int32) (int64, error) {
	return f.wins, f.winsErr
}

func TestTopWins(t *testing.T) {
	t.Parallel()
	leaders := []sqlc.ListTopWinsRow{{Username: "alice", Wins: 12}, {Username: "bob", Wins: 10}}
	tests := []struct {
		name     string
		cookies  []*http.Cookie
		queries  *topWinsFakeQueries
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *topWinsFakeQueries)
	}{
		{
			name:     "success no session",
			queries:  &topWinsFakeQueries{leaders: leaders},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topWinsFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Wins     int64  `json:"wins"`
					} `json:"leaders"`
					HasMore  bool   `json:"hasMore"`
					YourRank *int64 `json:"yourRank"`
					YourWins *int64 `json:"yourWins"`
				}
				parseResponse(t, w, &resp)
				if len(resp.Leaders) != 2 || resp.Leaders[0].Username != "alice" || resp.Leaders[0].Wins != 12 {
					t.Fatalf("unexpected leaders: %#v", resp.Leaders)
				}
				if resp.HasMore {
					t.Fatalf("expected hasMore false")
				}
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank: %v", *resp.YourRank)
				}
				if resp.YourWins != nil {
					t.Fatalf("unexpected yourWins: %v", *resp.YourWins)
				}
				if q.params.Limit != 11 || q.params.Offset != 0 {
					t.Fatalf("unexpected params: %#v", q.params)
				}
			},
		},
		{
			name:     "success with rank",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "tok"}},
			queries:  &topWinsFakeQueries{leaders: leaders, session: sqlc.Session{UserID: 1}, rank: 4, wins: 25},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topWinsFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Wins     int64  `json:"wins"`
					} `json:"leaders"`
					HasMore  bool   `json:"hasMore"`
					YourRank *int64 `json:"yourRank"`
					YourWins *int64 `json:"yourWins"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank == nil || *resp.YourRank != 4 {
					t.Fatalf("expected yourRank 4, got %v", resp.YourRank)
				}
				if resp.YourWins == nil || *resp.YourWins != 25 {
					t.Fatalf("expected yourWins 25, got %v", resp.YourWins)
				}
				if q.token != auth.HashToken("tok") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
			},
		},
		{
			name:     "list error",
			queries:  &topWinsFakeQueries{leadersErr: errors.New("db error")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *topWinsFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] == "" {
					t.Fatalf("expected error message")
				}
			},
		},
		{
			name:     "session error",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "tok"}},
			queries:  &topWinsFakeQueries{leaders: leaders, sessionErr: errors.New("db error")},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topWinsFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Wins     int64  `json:"wins"`
					} `json:"leaders"`
					HasMore  bool   `json:"hasMore"`
					YourRank *int64 `json:"yourRank"`
					YourWins *int64 `json:"yourWins"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank present")
				}
				if resp.YourWins != nil {
					t.Fatalf("unexpected yourWins present")
				}
				if q.token != auth.HashToken("tok") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
			},
		},
		{
			name:     "rank error",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "tok"}},
			queries:  &topWinsFakeQueries{leaders: leaders, session: sqlc.Session{UserID: 1}, rankErr: errors.New("db error")},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *topWinsFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Wins     int64  `json:"wins"`
					} `json:"leaders"`
					HasMore  bool   `json:"hasMore"`
					YourRank *int64 `json:"yourRank"`
					YourWins *int64 `json:"yourWins"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank present")
				}
				if resp.YourWins != nil {
					t.Fatalf("unexpected yourWins present")
				}
			},
		},
		{
			name:     "wins error",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "tok"}},
			queries:  &topWinsFakeQueries{leaders: leaders, session: sqlc.Session{UserID: 1}, rank: 2, winsErr: errors.New("db error")},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *topWinsFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Wins     int64  `json:"wins"`
					} `json:"leaders"`
					HasMore  bool   `json:"hasMore"`
					YourRank *int64 `json:"yourRank"`
					YourWins *int64 `json:"yourWins"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank present")
				}
				if resp.YourWins != nil {
					t.Fatalf("unexpected yourWins present")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodGet, "/top-wins", "", tt.cookies...)
			routes.TopWins(c, tt.queries)
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w, tt.queries)
		})
	}
}
