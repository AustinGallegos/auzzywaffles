package db_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
)

func createBalanceTestUser(t *testing.T, store *dbpkg.Store, ctx context.Context, username, twitchID, twitchLogin string, balance int64) sqlc.User {
	t.Helper()

	user, err := store.CreateUser(ctx, sqlc.CreateUserParams{
		Username:    username,
		IsAdmin:     false,
		TwitchID:    twitchID,
		TwitchLogin: twitchLogin,
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if balance > 0 {
		user, err = store.AddUserBalance(ctx, sqlc.AddUserBalanceParams{ID: user.ID, Balance: balance})
		if err != nil {
			t.Fatalf("seed user balance: %v", err)
		}
	}

	return user
}

func TestDebitUserBalanceIfSufficientTx(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		starting      int64
		debit         int64
		wantBalance   int64
		wantErr       error
	}{
		{
			name:        "exact balance",
			starting:    50,
			debit:       50,
			wantBalance: 0,
		},
		{
			name:        "more than enough balance",
			starting:    80,
			debit:       50,
			wantBalance: 30,
		},
		{
			name:        "insufficient balance",
			starting:    40,
			debit:       50,
			wantBalance: 40,
			wantErr:     dbpkg.ErrInsufficientFunds,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			conn, cleanup := testdb.SetupTestDB(t)
			defer cleanup()

			store := dbpkg.NewStore(conn)
			ctx := context.Background()
			var username string
			var twitchID string
			var twitchLogin string
			switch tt.name {
			case "exact balance":
				username, twitchID, twitchLogin = "bal_exact", "twitch-exact-balance", "bal_exact"
			case "more than enough balance":
				username, twitchID, twitchLogin = "bal_excess", "twitch-more-than-enough", "bal_excess"
			default:
				username, twitchID, twitchLogin = "bal_short", "twitch-insufficient-balance", "bal_short"
			}
			user := createBalanceTestUser(t, store, ctx, username, twitchID, twitchLogin, tt.starting)

			tx, err := store.BeginTx(ctx, nil)
			if err != nil {
				t.Fatalf("begin tx: %v", err)
			}
			defer tx.Rollback()

			updatedUser, err := store.DebitUserBalanceIfSufficientTx(ctx, tx, sqlc.DebitUserBalanceIfSufficientParams{
				ID:      user.ID,
				Balance: tt.debit,
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("debit error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && updatedUser.Balance != tt.wantBalance {
				t.Fatalf("updated balance = %d, want %d", updatedUser.Balance, tt.wantBalance)
			}

			if err == nil {
				if err := tx.Commit(); err != nil {
					t.Fatalf("commit tx: %v", err)
				}
			} else if err := tx.Rollback(); err != nil {
				t.Fatalf("rollback tx: %v", err)
			}

			refetchedUser, err := store.GetUser(ctx, user.ID)
			if err != nil {
				t.Fatalf("get user: %v", err)
			}
			if refetchedUser.Balance != tt.wantBalance {
				t.Fatalf("persisted balance = %d, want %d", refetchedUser.Balance, tt.wantBalance)
			}
			if refetchedUser.Balance < 0 {
				t.Fatalf("persisted balance should not be negative: %d", refetchedUser.Balance)
			}
		})
	}
}

func TestUsersBalanceConstraintRejectsNegativeValues(t *testing.T) {
	t.Parallel()

	conn, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	store := dbpkg.NewStore(conn)
	ctx := context.Background()
	user := createBalanceTestUser(t, store, ctx, "negative_guard", "negative-guard-twitch", "negative_guard", 25)

	if _, err := conn.ExecContext(ctx, `UPDATE users SET balance = -1 WHERE id = $1`, user.ID); err == nil {
		t.Fatalf("expected negative balance update to fail")
	}

	refetchedUser, err := store.GetUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if refetchedUser.Balance != 25 {
		t.Fatalf("balance = %d, want 25", refetchedUser.Balance)
	}
}

func TestDebitUserBalanceIfSufficientConcurrent(t *testing.T) {
	t.Parallel()

	conn, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	store := dbpkg.NewStore(conn)
	ctx := context.Background()
	user := createBalanceTestUser(t, store, ctx, "concurrent_balance", "concurrent-balance-twitch", "concurrent_balance", 100)

	var successCount atomic.Int32
	var insufficientCount atomic.Int32
	var unexpectedErr atomic.Value
	var wg sync.WaitGroup

	debit := func(amount int64) {
		defer wg.Done()

		tx, err := store.BeginTx(ctx, nil)
		if err != nil {
			unexpectedErr.Store(err)
			return
		}
		defer tx.Rollback()

		_, err = store.DebitUserBalanceIfSufficientTx(ctx, tx, sqlc.DebitUserBalanceIfSufficientParams{
			ID:      user.ID,
			Balance: amount,
		})
		if err != nil {
			if errors.Is(err, dbpkg.ErrInsufficientFunds) {
				insufficientCount.Add(1)
				return
			}
			unexpectedErr.Store(err)
			return
		}

		if err := tx.Commit(); err != nil {
			unexpectedErr.Store(err)
			return
		}
		successCount.Add(1)
	}

	wg.Add(2)
	go debit(80)
	go debit(30)
	wg.Wait()

	if err, _ := unexpectedErr.Load().(error); err != nil {
		t.Fatalf("unexpected concurrent debit error: %v", err)
	}
	if successCount.Load() != 1 {
		t.Fatalf("success count = %d, want 1", successCount.Load())
	}
	if insufficientCount.Load() != 1 {
		t.Fatalf("insufficient count = %d, want 1", insufficientCount.Load())
	}

	refetchedUser, err := store.GetUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if refetchedUser.Balance != 20 && refetchedUser.Balance != 70 {
		t.Fatalf("final balance = %d, want 20 or 70", refetchedUser.Balance)
	}
	if refetchedUser.Balance < 0 {
		t.Fatalf("final balance should not be negative: %d", refetchedUser.Balance)
	}
}
