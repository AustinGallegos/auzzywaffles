package routes_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"
	"time"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type placeBetFakeStore struct {
	session    sqlc.Session
	sessionErr error

	activeEvent    sqlc.Event
	activeEventErr error

	event    sqlc.Event
	eventErr error

	beginErr error
}

func (f *placeBetFakeStore) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	return f.session, f.sessionErr
}

func (f *placeBetFakeStore) GetEvent(ctx context.Context, id int32) (sqlc.Event, error) {
	return f.event, f.eventErr
}

func (f *placeBetFakeStore) GetActiveEvent(ctx context.Context) (sqlc.Event, error) {
	return f.activeEvent, f.activeEventErr
}

func (f *placeBetFakeStore) ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error) {
	return nil, nil
}

func (f *placeBetFakeStore) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	if f.beginErr != nil {
		return nil, f.beginErr
	}
	return nil, nil
}

func (f *placeBetFakeStore) DebitUserBalanceIfSufficientTx(ctx context.Context, tx *sql.Tx, arg sqlc.DebitUserBalanceIfSufficientParams) (sqlc.User, error) {
	return sqlc.User{}, dbpkg.ErrInsufficientFunds
}

func (f *placeBetFakeStore) CreateBetTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateBetParams) (sqlc.Bet, error) {
	return sqlc.Bet{}, errors.New("unexpected call")
}

func (f *placeBetFakeStore) AddActiveEventPoolTx(ctx context.Context, tx *sql.Tx, arg sqlc.AddActiveEventPoolParams) (sqlc.ActiveEventPool, error) {
	return sqlc.ActiveEventPool{}, errors.New("unexpected call")
}

func (f *placeBetFakeStore) CreateTransactionTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error) {
	return sqlc.Transaction{}, errors.New("unexpected call")
}

func TestPlaceBetValidationAndAuthBranches(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		path   string
		body   string
		store  *placeBetFakeStore
		cookie *http.Cookie
		want   int
	}{
		{
			name:  "invalid json",
			path:  "/bet",
			body:  `{"side":`,
			store: &placeBetFakeStore{},
			want:  http.StatusBadRequest,
		},
		{
			name:  "non-positive amount",
			path:  "/bet",
			body:  `{"side":"A","amount":0}`,
			store: &placeBetFakeStore{},
			want:  http.StatusBadRequest,
		},
		{
			name:  "missing session cookie",
			path:  "/bet",
			body:  `{"side":"A","amount":10}`,
			store: &placeBetFakeStore{},
			want:  http.StatusUnauthorized,
		},
		{
			name: "session not found",
			path: "/bet",
			body: `{"side":"A","amount":10}`,
			store: &placeBetFakeStore{
				sessionErr: sql.ErrNoRows,
			},
			cookie: &http.Cookie{Name: "session_token", Value: "token"},
			want:   http.StatusUnauthorized,
		},
		{
			name: "session lookup error",
			path: "/bet",
			body: `{"side":"A","amount":10}`,
			store: &placeBetFakeStore{
				sessionErr: errors.New("db error"),
			},
			cookie: &http.Cookie{Name: "session_token", Value: "token"},
			want:   http.StatusInternalServerError,
		},
		{
			name: "invalid event id query",
			path: "/bet?eventId=abc",
			body: `{"side":"A","amount":10}`,
			store: &placeBetFakeStore{
				session: sqlc.Session{UserID: 1},
			},
			cookie: &http.Cookie{Name: "session_token", Value: "token"},
			want:   http.StatusBadRequest,
		},
		{
			name: "event not found",
			path: "/bet?eventId=10",
			body: `{"side":"A","amount":10}`,
			store: &placeBetFakeStore{
				session:  sqlc.Session{UserID: 1},
				eventErr: sql.ErrNoRows,
			},
			cookie: &http.Cookie{Name: "session_token", Value: "token"},
			want:   http.StatusBadRequest,
		},
		{
			name: "event id is ended",
			path: "/bet?eventId=10",
			body: `{"side":"A","amount":10}`,
			store: &placeBetFakeStore{
				session: sqlc.Session{UserID: 1},
				event: sqlc.Event{
					ID:        10,
					StartTime: time.Now().Add(-2 * time.Hour),
					EndTime:   time.Now().Add(-time.Minute),
				},
			},
			cookie: &http.Cookie{Name: "session_token", Value: "token"},
			want:   http.StatusBadRequest,
		},
		{
			name: "event id has not started",
			path: "/bet?eventId=10",
			body: `{"side":"A","amount":10}`,
			store: &placeBetFakeStore{
				session: sqlc.Session{UserID: 1},
				event: sqlc.Event{
					ID:        10,
					StartTime: time.Now().Add(time.Hour),
					EndTime:   time.Now().Add(2 * time.Hour),
				},
			},
			cookie: &http.Cookie{Name: "session_token", Value: "token"},
			want:   http.StatusBadRequest,
		},
		{
			name: "active event id continues normal flow",
			path: "/bet?eventId=10",
			body: `{"side":"A","amount":10}`,
			store: &placeBetFakeStore{
				session: sqlc.Session{UserID: 1},
				event: sqlc.Event{
					ID:        10,
					StartTime: time.Now().Add(-time.Hour),
					EndTime:   time.Now().Add(time.Hour),
				},
				beginErr: errors.New("tx fail"),
			},
			cookie: &http.Cookie{Name: "session_token", Value: "token"},
			want:   http.StatusInternalServerError,
		},
		{
			name: "no active event",
			path: "/bet",
			body: `{"side":"A","amount":10}`,
			store: &placeBetFakeStore{
				session:        sqlc.Session{UserID: 1},
				activeEventErr: sql.ErrNoRows,
			},
			cookie: &http.Cookie{Name: "session_token", Value: "token"},
			want:   http.StatusBadRequest,
		},
		{
			name: "insufficient balance",
			path: "/bet",
			body: `{"side":"A","amount":10}`,
			store: &placeBetFakeStore{
				session:     sqlc.Session{UserID: 1},
				activeEvent: sqlc.Event{ID: 2},
			},
			cookie: &http.Cookie{Name: "session_token", Value: "token"},
			want:   http.StatusBadRequest,
		},
		{
			name: "begin tx failure",
			path: "/bet",
			body: `{"side":"A","amount":10}`,
			store: &placeBetFakeStore{
				session:     sqlc.Session{UserID: 1},
				activeEvent: sqlc.Event{ID: 2},
				beginErr:    errors.New("tx fail"),
			},
			cookie: &http.Cookie{Name: "session_token", Value: "token"},
			want:   http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.cookie != nil {
				c, w := makeRequest(http.MethodPost, tt.path, tt.body, tt.cookie)
				routes.PlaceBet(c, tt.store)
				if w.Code != tt.want {
					t.Fatalf("status = %d, want %d", w.Code, tt.want)
				}
				return
			}

			c, w := makeRequest(http.MethodPost, tt.path, tt.body)
			routes.PlaceBet(c, tt.store)
			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}
