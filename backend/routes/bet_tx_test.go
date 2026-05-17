package routes_test

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	testdb "github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

func setupBetEnv(t *testing.T) (*db.Store, sqlc.Event, sqlc.User, string, func()) {
	t.Helper()

	conn, cleanup := testdb.SetupTestDB(t)
	store := db.NewStore(conn)
	ctx := context.Background()

	user, err := store.CreateUser(ctx, sqlc.CreateUserParams{
		Username:    "user",
		IsAdmin:     false,
		TwitchID:    "twitch-user-1",
		TwitchLogin: "user",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	user, err = store.AddUserBalance(ctx, sqlc.AddUserBalanceParams{ID: user.ID, Balance: 100})
	if err != nil {
		t.Fatalf("add balance: %v", err)
	}
	token := "tok"
	_, err = store.CreateSession(ctx, sqlc.CreateSessionParams{UserID: user.ID, Token: auth.HashToken(token), CsrfToken: "csrf"})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	event, err := store.CreateEvent(ctx, sqlc.CreateEventParams{Name: "e", StartTime: time.Now().Add(-time.Hour), EndTime: time.Now().Add(time.Hour), SideA: "A", SideB: "B"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}
	for i := 0; i < 100; i++ {
		_, err = store.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "A", Bucket: int32(i), Amount: 0})
		if err != nil {
			t.Fatalf("create pool A: %v", err)
		}
		_, err = store.CreateActiveEventPool(ctx, sqlc.CreateActiveEventPoolParams{EventID: event.ID, Side: "B", Bucket: int32(i), Amount: 0})
		if err != nil {
			t.Fatalf("create pool B: %v", err)
		}
	}
	return store, event, user, token, cleanup
}

func TestPlaceBetTransaction(t *testing.T) {
	t.Parallel()
	t.Run("commit on success", func(t *testing.T) {
		t.Parallel()
		store, event, user, token, cleanup := setupBetEnv(t)
		defer cleanup()
		c, w := makeRequest(http.MethodPost, "/bet", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: token})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusOK {
			t.Fatalf("expected status OK, got %d", w.Code)
		}
		bets, err := store.GetBetsByUserEvent(context.Background(), sqlc.GetBetsByUserEventParams{UserID: user.ID, EventID: event.ID})
		if err != nil || len(bets) != 1 {
			t.Fatalf("expected 1 bet, got %v err %v", len(bets), err)
		}
		totals, err := store.ListActiveEventPoolTotals(context.Background(), event.ID)
		if err != nil {
			t.Fatalf("totals: %v", err)
		}
		var totalA int64
		for _, trow := range totals {
			if trow.Side == "A" {
				totalA = trow.Amount
			}
		}
		if totalA != 10 {
			t.Fatalf("expected totalA 10, got %v", totalA)
		}
		u, err := store.GetUser(context.Background(), user.ID)
		if err != nil {
			t.Fatalf("get user: %v", err)
		}
		if u.Balance != 90 {
			t.Fatalf("expected balance 90, got %d", u.Balance)
		}
	})

	t.Run("rollback on failure", func(t *testing.T) {
		t.Parallel()
		store, event, user, token, cleanup := setupBetEnv(t)
		defer cleanup()
		c, w := makeRequest(http.MethodPost, "/bet", `{"side":"X","amount":10}`, &http.Cookie{Name: "session_token", Value: token})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected bad request, got %d", w.Code)
		}
		bets, err := store.GetBetsByUserEvent(context.Background(), sqlc.GetBetsByUserEventParams{UserID: user.ID, EventID: event.ID})
		if err != nil {
			t.Fatalf("get bets: %v", err)
		}
		if len(bets) != 0 {
			t.Fatalf("expected 0 bets, got %d", len(bets))
		}
		totals, err := store.ListActiveEventPoolTotals(context.Background(), event.ID)
		if err != nil {
			t.Fatalf("totals: %v", err)
		}
		for _, tr := range totals {
			if tr.Amount != 0 {
				t.Fatalf("expected zero totals, got %v", tr.Amount)
			}
		}
		u, err := store.GetUser(context.Background(), user.ID)
		if err != nil {
			t.Fatalf("get user: %v", err)
		}
		if u.Balance != 100 {
			t.Fatalf("expected balance 100, got %d", u.Balance)
		}
	})

	t.Run("insufficient balance writes nothing", func(t *testing.T) {
		t.Parallel()
		store, event, user, token, cleanup := setupBetEnv(t)
		defer cleanup()

		u, err := store.GetUser(context.Background(), user.ID)
		if err != nil {
			t.Fatalf("get user: %v", err)
		}
		if _, err := store.AddUserBalance(context.Background(), sqlc.AddUserBalanceParams{
			ID:      user.ID,
			Balance: -u.Balance + 5,
		}); err != nil {
			t.Fatalf("set low balance: %v", err)
		}

		c, w := makeRequest(http.MethodPost, "/bet", `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: token})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected bad request, got %d", w.Code)
		}

		bets, err := store.GetBetsByUserEvent(context.Background(), sqlc.GetBetsByUserEventParams{UserID: user.ID, EventID: event.ID})
		if err != nil {
			t.Fatalf("get bets: %v", err)
		}
		if len(bets) != 0 {
			t.Fatalf("expected 0 bets, got %d", len(bets))
		}

		txs, err := store.ListTransactionsByUser(context.Background(), sqlc.ListTransactionsByUserParams{UserID: user.ID, Offset: 0})
		if err != nil {
			t.Fatalf("list transactions: %v", err)
		}
		if len(txs) != 0 {
			t.Fatalf("expected 0 transactions, got %d", len(txs))
		}

		u, err = store.GetUser(context.Background(), user.ID)
		if err != nil {
			t.Fatalf("get user after failed bet: %v", err)
		}
		if u.Balance != 5 {
			t.Fatalf("expected balance 5, got %d", u.Balance)
		}
	})

	t.Run("event id path rejects after end-now", func(t *testing.T) {
		t.Parallel()
		store, event, _, token, cleanup := setupBetEnv(t)
		defer cleanup()

		endedEventID, err := store.EndActiveEventNow(context.Background())
		if err != nil {
			t.Fatalf("end active event now: %v", err)
		}
		if endedEventID != event.ID {
			t.Fatalf("expected ended event id %d, got %d", event.ID, endedEventID)
		}

		c, w := makeRequest(http.MethodPost, "/bet?eventId="+strconv.Itoa(int(event.ID)), `{"side":"A","amount":10}`, &http.Cookie{Name: "session_token", Value: token})
		routes.PlaceBet(c, store)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected bad request after end-now, got %d", w.Code)
		}
	})
}
