package routes_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type sessionStatusFakeQueries struct {
	session      sqlc.Session
	sessionErr   error
	sessionToken string

	user    sqlc.User
	userErr error
}

func (f *sessionStatusFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.sessionToken = token
	return f.session, f.sessionErr
}

func (f *sessionStatusFakeQueries) GetUser(ctx context.Context, id int32) (sqlc.User, error) {
	return f.user, f.userErr
}

func TestSessionStatus(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		cookies  []*http.Cookie
		queries  *sessionStatusFakeQueries
		wantCode int
		check    func(t *testing.T, w *httptest.ResponseRecorder, q *sessionStatusFakeQueries)
	}{
		{
			name:     "no session",
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, _ *sessionStatusFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "No session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
			},
		},
		{
			name:     "invalid session",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &sessionStatusFakeQueries{sessionErr: sql.ErrNoRows},
			wantCode: http.StatusUnauthorized,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *sessionStatusFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "Invalid session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
				if q.sessionToken != auth.HashToken("token") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
			},
		},
		{
			name:     "session lookup db error",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &sessionStatusFakeQueries{sessionErr: errors.New("db error")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *sessionStatusFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "failed to fetch session" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
				if q.sessionToken != auth.HashToken("token") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
			},
		},
		{
			name:     "user lookup db error",
			cookies:  []*http.Cookie{{Name: "session_token", Value: "token"}},
			queries:  &sessionStatusFakeQueries{session: sqlc.Session{UserID: 1}, userErr: errors.New("db error")},
			wantCode: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *sessionStatusFakeQueries) {
				var resp map[string]string
				parseResponse(t, w, &resp)
				if resp["error"] != "User not found" {
					t.Fatalf("unexpected error message: %v", resp["error"])
				}
				if q.sessionToken != auth.HashToken("token") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
			},
		},
		{
			name: "success",
			cookies: []*http.Cookie{
				{Name: "session_token", Value: "token"},
			},
			queries: &sessionStatusFakeQueries{
				session: sqlc.Session{UserID: 1},
				user:    sqlc.User{ID: 1, Username: "tester", Balance: 100, IsAdmin: true},
			},
			wantCode: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder, q *sessionStatusFakeQueries) {
				var resp map[string]interface{}
				parseResponse(t, w, &resp)
				if resp["username"] != "tester" || resp["balance"].(float64) != 100 || resp["isAdmin"] != true {
					t.Fatalf("unexpected response: %v", resp)
				}
				if q.sessionToken != auth.HashToken("token") {
					t.Fatalf("expected hashed token passed to GetSession")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodGet, "/sessionstatus", "", tt.cookies...)
			routes.SessionStatus(c, tt.queries)
			if w.Code != tt.wantCode {
				t.Fatalf("expected status %d, got %d", tt.wantCode, w.Code)
			}
			tt.check(t, w, tt.queries)
		})
	}
}
