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

type topBalancesFakeQueries struct {
	leaders    []sqlc.ListTopBalancesRow
	leadersErr error
	session    sqlc.Session
	sessionErr error
	rank       int64
	rankErr    error
	token      string
	user       sqlc.User
	userErr    error
	params     sqlc.ListTopBalancesParams
}

func (f *topBalancesFakeQueries) ListTopBalances(ctx context.Context, arg sqlc.ListTopBalancesParams) ([]sqlc.ListTopBalancesRow, error) {
	f.params = arg
	return f.leaders, f.leadersErr
}

func (f *topBalancesFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.token = token
	return f.session, f.sessionErr
}

func (f *topBalancesFakeQueries) GetUserRank(ctx context.Context, id int32) (int64, error) {
	return f.rank, f.rankErr
}

func (f *topBalancesFakeQueries) GetUser(ctx context.Context, id int32) (sqlc.User, error) {
	return f.user, f.userErr
}

func TestTopBalances(t *testing.T) {
	t.Parallel()
	leaders := []sqlc.ListTopBalancesRow{{Username: "alice", Balance: 100}, {Username: "bob", Balance: 80}}
	tests := []struct {
		name     string
		cookies  []*http.Cookie
		queries  *topBalancesFakeQueries
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *topBalancesFakeQueries)
	}{
		{
			name:     "success no session",
			queries:  &topBalancesFakeQueries{leaders: leaders},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topBalancesFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Balance  int64  `json:"balance"`
					} `json:"leaders"`
					HasMore     bool   `json:"hasMore"`
					YourRank    *int64 `json:"yourRank"`
					YourBalance *int64 `json:"yourBalance"`
				}
				parseResponse(t, w, &resp)
				if len(resp.Leaders) != 2 || resp.Leaders[0].Username != "alice" || resp.Leaders[0].Balance != 100 {
					t.Fatalf("unexpected leaders: %#v", resp.Leaders)
				}
				if resp.HasMore {
					t.Fatalf("expected hasMore false")
				}
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank: %v", *resp.YourRank)
				}
				if resp.YourBalance != nil {
					t.Fatalf("unexpected yourBalance: %v", *resp.YourBalance)
				}
				if q.params.Limit != 11 || q.params.Offset != 0 {
					t.Fatalf("unexpected params: %#v", q.params)
				}
			},
		},
		{
			name:     "success with rank",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "tok"}},
			queries:  &topBalancesFakeQueries{leaders: leaders, session: sqlc.Session{UserID: 1}, rank: 3, user: sqlc.User{Balance: 500}},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topBalancesFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Balance  int64  `json:"balance"`
					} `json:"leaders"`
					HasMore     bool   `json:"hasMore"`
					YourRank    *int64 `json:"yourRank"`
					YourBalance *int64 `json:"yourBalance"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank == nil || *resp.YourRank != 3 {
					t.Fatalf("expected yourRank 3, got %v", resp.YourRank)
				}
				if resp.YourBalance == nil || *resp.YourBalance != 500 {
					t.Fatalf("expected yourBalance 500, got %v", resp.YourBalance)
				}
				if q.token != auth.HashToken("tok") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
			},
		},
		{
			name:     "list error",
			queries:  &topBalancesFakeQueries{leadersErr: errors.New("db error")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *topBalancesFakeQueries) {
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
			queries:  &topBalancesFakeQueries{leaders: leaders, sessionErr: errors.New("db error")},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *topBalancesFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Balance  int64  `json:"balance"`
					} `json:"leaders"`
					HasMore     bool   `json:"hasMore"`
					YourRank    *int64 `json:"yourRank"`
					YourBalance *int64 `json:"yourBalance"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank present")
				}
				if resp.YourBalance != nil {
					t.Fatalf("unexpected yourBalance present")
				}
				if q.token != auth.HashToken("tok") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
			},
		},
		{
			name:     "rank error",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "tok"}},
			queries:  &topBalancesFakeQueries{leaders: leaders, session: sqlc.Session{UserID: 1}, rankErr: errors.New("db error")},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *topBalancesFakeQueries) {
				var resp struct {
					Leaders []struct {
						Username string `json:"username"`
						Balance  int64  `json:"balance"`
					} `json:"leaders"`
					HasMore     bool   `json:"hasMore"`
					YourRank    *int64 `json:"yourRank"`
					YourBalance *int64 `json:"yourBalance"`
				}
				parseResponse(t, w, &resp)
				if resp.YourRank != nil {
					t.Fatalf("unexpected yourRank present")
				}
				if resp.YourBalance != nil {
					t.Fatalf("unexpected yourBalance present")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodGet, "/top-balances", "", tt.cookies...)
			routes.TopBalances(c, tt.queries)
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w, tt.queries)
		})
	}
}
