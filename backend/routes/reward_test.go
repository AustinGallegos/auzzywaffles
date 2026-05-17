package routes_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type rewardFakeQueries struct {
	session         sqlc.Session
	sessionErr      error
	sessionToken    string
	latestRewardAt  time.Time
	latestRewardErr error
	latestCalled    bool
	user            sqlc.User
	addErr          error
	addBalanceArg   sqlc.AddUserBalanceParams
	addCalled       bool
	createTxnArg    sqlc.CreateTransactionParams
	createTxnErr    error
	createTxnCalled bool
}

type rewardFakeLiveChecker struct {
	state routes.RewardLiveState
	err   error
}

func (f *rewardFakeLiveChecker) LiveState(context.Context) (routes.RewardLiveState, error) {
	return f.state, f.err
}

func (f *rewardFakeQueries) GetSession(_ context.Context, token string) (sqlc.Session, error) {
	f.sessionToken = token
	return f.session, f.sessionErr
}

func (f *rewardFakeQueries) LatestRewardTransactionTime(context.Context, int32) (time.Time, error) {
	f.latestCalled = true
	return f.latestRewardAt, f.latestRewardErr
}

func (f *rewardFakeQueries) AddUserBalance(_ context.Context, arg sqlc.AddUserBalanceParams) (sqlc.User, error) {
	f.addCalled = true
	f.addBalanceArg = arg
	return f.user, f.addErr
}

func (f *rewardFakeQueries) CreateTransaction(_ context.Context, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
	f.createTxnCalled = true
	f.createTxnArg = arg
	return sqlc.Transaction{}, f.createTxnErr
}

func TestReward(t *testing.T) {
	t.Parallel()
	now := time.Now()

	tests := []struct {
		name     string
		cookies  []*http.Cookie
		queries  *rewardFakeQueries
		checker  *rewardFakeLiveChecker
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries)
	}{
		{
			name:     "no session",
			checker:  &rewardFakeLiveChecker{state: routes.RewardLiveState{IsLive: true, StreamStartedAt: now.Add(-time.Minute)}},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *rewardFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid session" {
					t.Fatalf("unexpected error: %v", resp["error"])
				}
			},
		},
		{
			name:     "offline",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{session: sqlc.Session{UserID: 1}},
			checker:  &rewardFakeLiveChecker{state: routes.RewardLiveState{}},
			wantCode: http.StatusForbidden,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Rewards are only available while stream is live" {
					t.Fatalf("unexpected error: %v", resp["error"])
				}
				if q.latestCalled || q.addCalled || q.createTxnCalled {
					t.Fatalf("reward mutation should not run while offline")
				}
			},
		},
		{
			name:    "first claim in stream awards 1000",
			cookies: []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries: &rewardFakeQueries{
				session:         sqlc.Session{UserID: 1},
				latestRewardErr: sql.ErrNoRows,
				user:            sqlc.User{ID: 1, Balance: 1100},
			},
			checker:  &rewardFakeLiveChecker{state: routes.RewardLiveState{IsLive: true, StreamStartedAt: now.Add(-time.Minute)}},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
				var resp map[string]interface{}
				parseResponse(t, w, &resp)
				if q.addBalanceArg.Balance != 1000 || q.createTxnArg.Amount != 1000 {
					t.Fatalf("expected 1000 payout, got add=%d txn=%d", q.addBalanceArg.Balance, q.createTxnArg.Amount)
				}
				if resp["awarded"].(float64) != 1000 {
					t.Fatalf("unexpected awarded: %v", resp["awarded"])
				}
				if resp["nextAmount"].(float64) != 250 {
					t.Fatalf("unexpected nextAmount: %v", resp["nextAmount"])
				}
			},
		},
		{
			name:    "cooldown blocks claim",
			cookies: []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries: &rewardFakeQueries{
				session:        sqlc.Session{UserID: 1},
				latestRewardAt: now.Add(-2 * time.Minute),
			},
			checker:  &rewardFakeLiveChecker{state: routes.RewardLiveState{IsLive: true, StreamStartedAt: now.Add(-time.Hour)}},
			wantCode: http.StatusTooManyRequests,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
				var resp map[string]interface{}
				parseResponse(t, w, &resp)
				if resp["error"] != "Reward is on cooldown" {
					t.Fatalf("unexpected error: %v", resp["error"])
				}
				if _, ok := resp["next"]; !ok {
					t.Fatalf("expected next field in cooldown response")
				}
				if q.addCalled || q.createTxnCalled {
					t.Fatalf("should not mutate during cooldown")
				}
			},
		},
		{
			name:    "followup claim awards 250",
			cookies: []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries: &rewardFakeQueries{
				session:        sqlc.Session{UserID: 1},
				latestRewardAt: now.Add(-20 * time.Minute),
				user:           sqlc.User{ID: 1, Balance: 5000},
			},
			checker:  &rewardFakeLiveChecker{state: routes.RewardLiveState{IsLive: true, StreamStartedAt: now.Add(-time.Hour)}},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *rewardFakeQueries) {
				var resp map[string]interface{}
				parseResponse(t, w, &resp)
				if q.addBalanceArg.Balance != 250 || q.createTxnArg.Amount != 250 {
					t.Fatalf("expected 250 payout, got add=%d txn=%d", q.addBalanceArg.Balance, q.createTxnArg.Amount)
				}
				if resp["awarded"].(float64) != 250 {
					t.Fatalf("unexpected awarded: %v", resp["awarded"])
				}
			},
		},
		{
			name:    "add balance error",
			cookies: []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries: &rewardFakeQueries{
				session:         sqlc.Session{UserID: 1},
				latestRewardErr: sql.ErrNoRows,
				addErr:          errors.New("boom"),
			},
			checker:  &rewardFakeLiveChecker{state: routes.RewardLiveState{IsLive: true, StreamStartedAt: now.Add(-time.Minute)}},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *rewardFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Failed to update balance" {
					t.Fatalf("unexpected error: %v", resp["error"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodPost, "/reward", "", tt.cookies...)
			routes.Reward(c, tt.queries, tt.checker)
			if w.Code != tt.wantCode {
				t.Fatalf("expected %d got %d", tt.wantCode, w.Code)
			}
			if len(tt.cookies) > 0 && tt.queries != nil && tt.queries.sessionToken != auth.HashToken("token") {
				t.Fatalf("expected hashed session token")
			}
			tt.check(t, w, tt.queries)
		})
	}
}

func TestRewardStatus(t *testing.T) {
	t.Parallel()
	now := time.Now()
	tests := []struct {
		name     string
		cookies  []*http.Cookie
		queries  *rewardFakeQueries
		checker  *rewardFakeLiveChecker
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder)
	}{
		{
			name:     "offline status",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{session: sqlc.Session{UserID: 1}, latestRewardErr: sql.ErrNoRows},
			checker:  &rewardFakeLiveChecker{state: routes.RewardLiveState{}},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]interface{}
				parseResponse(t, w, &resp)
				if resp["isLive"] != false || resp["canClaim"] != false {
					t.Fatalf("unexpected offline status: %v", resp)
				}
			},
		},
		{
			name:     "live and first claim available",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{session: sqlc.Session{UserID: 1}, latestRewardErr: sql.ErrNoRows},
			checker:  &rewardFakeLiveChecker{state: routes.RewardLiveState{IsLive: true, StreamStartedAt: now.Add(-time.Minute)}},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]interface{}
				parseResponse(t, w, &resp)
				if resp["isLive"] != true || resp["canClaim"] != true {
					t.Fatalf("unexpected status: %v", resp)
				}
				if resp["nextAmount"].(float64) != 1000 {
					t.Fatalf("unexpected nextAmount: %v", resp["nextAmount"])
				}
			},
		},
		{
			name:     "live but cooldown active",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &rewardFakeQueries{session: sqlc.Session{UserID: 1}, latestRewardAt: now.Add(-3 * time.Minute)},
			checker:  &rewardFakeLiveChecker{state: routes.RewardLiveState{IsLive: true, StreamStartedAt: now.Add(-time.Hour)}},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp map[string]interface{}
				parseResponse(t, w, &resp)
				if resp["isLive"] != true || resp["canClaim"] != false {
					t.Fatalf("unexpected status: %v", resp)
				}
				if _, ok := resp["next"]; !ok {
					t.Fatalf("expected next timestamp in cooldown status")
				}
				if resp["nextAmount"].(float64) != 250 {
					t.Fatalf("unexpected nextAmount: %v", resp["nextAmount"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodGet, "/reward", "", tt.cookies...)
			routes.RewardStatus(c, tt.queries, tt.checker)
			if w.Code != tt.wantCode {
				t.Fatalf("expected %d got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w)
		})
	}
}
