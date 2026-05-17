package routes_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	testdb "github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

func createStreamSessionTestUser(t *testing.T, store *db.Store, username string) sqlc.User {
	t.Helper()

	user, err := store.CreateUser(context.Background(), sqlc.CreateUserParams{
		Username:    username,
		IsAdmin:     false,
		TwitchID:    username + "-twitch",
		TwitchLogin: username,
	})
	if err != nil {
		t.Fatalf("create user %q: %v", username, err)
	}
	return user
}

func createStreamSessionTestTransaction(t *testing.T, store *db.Store, userID int32, amount int64, txType string) {
	t.Helper()

	if _, err := store.CreateTransaction(context.Background(), sqlc.CreateTransactionParams{
		UserID: userID,
		Amount: amount,
		Type:   txType,
	}); err != nil {
		t.Fatalf("create transaction %q for user %d: %v", txType, userID, err)
	}
}

func TestStreamSessionStandingsExcludeNonGameplayCredits(t *testing.T) {
	t.Parallel()

	conn, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	store := db.NewStore(conn)
	ctx := context.Background()

	alice := createStreamSessionTestUser(t, store, "alice")
	bob := createStreamSessionTestUser(t, store, "bob")
	carol := createStreamSessionTestUser(t, store, "carol")

	streamSession, err := store.CreateStreamSession(ctx)
	if err != nil {
		t.Fatalf("create stream session: %v", err)
	}

	createStreamSessionTestTransaction(t, store, alice.ID, 500, routes.TransactionTypePurchase)
	createStreamSessionTestTransaction(t, store, alice.ID, -50, routes.TransactionTypeSongRequest)
	createStreamSessionTestTransaction(t, store, alice.ID, -100, routes.TransactionTypeBet)
	createStreamSessionTestTransaction(t, store, alice.ID, 300, routes.TransactionTypeWin)

	createStreamSessionTestTransaction(t, store, bob.ID, 1000, routes.TransactionTypeAdReward)
	createStreamSessionTestTransaction(t, store, bob.ID, -50, routes.TransactionTypeBet)
	createStreamSessionTestTransaction(t, store, bob.ID, 120, routes.TransactionTypeWin)
	createStreamSessionTestTransaction(t, store, bob.ID, 50, "Refund")

	createStreamSessionTestTransaction(t, store, carol.ID, 2000, routes.TransactionTypeSignupBonus)
	createStreamSessionTestTransaction(t, store, carol.ID, 5000, routes.TransactionTypePurchase)

	leaders, err := store.ListStreamSessionLeaders(ctx, sqlc.ListStreamSessionLeadersParams{
		ID:     streamSession.ID,
		Limit:  9,
		Offset: 0,
	})
	if err != nil {
		t.Fatalf("list stream session leaders: %v", err)
	}
	if len(leaders) != 2 {
		t.Fatalf("expected 2 leaders with gameplay transactions, got %#v", leaders)
	}
	if leaders[0].Username != "alice" || leaders[0].Profit != 200 {
		t.Fatalf("unexpected first leader: %#v", leaders[0])
	}
	if leaders[1].Username != "bob" || leaders[1].Profit != 120 {
		t.Fatalf("unexpected second leader: %#v", leaders[1])
	}

	aliceProfit, err := store.GetUserStreamSessionProfit(ctx, sqlc.GetUserStreamSessionProfitParams{
		ID:     streamSession.ID,
		UserID: alice.ID,
	})
	if err != nil {
		t.Fatalf("get alice profit: %v", err)
	}
	if aliceProfit != 200 {
		t.Fatalf("expected alice profit 200, got %d", aliceProfit)
	}

	bobProfit, err := store.GetUserStreamSessionProfit(ctx, sqlc.GetUserStreamSessionProfitParams{
		ID:     streamSession.ID,
		UserID: bob.ID,
	})
	if err != nil {
		t.Fatalf("get bob profit: %v", err)
	}
	if bobProfit != 120 {
		t.Fatalf("expected bob profit 120, got %d", bobProfit)
	}

	carolProfit, err := store.GetUserStreamSessionProfit(ctx, sqlc.GetUserStreamSessionProfitParams{
		ID:     streamSession.ID,
		UserID: carol.ID,
	})
	if err != nil {
		t.Fatalf("get carol profit: %v", err)
	}
	if carolProfit != 0 {
		t.Fatalf("expected carol profit 0, got %d", carolProfit)
	}

	aliceRank, err := store.GetUserStreamSessionRank(ctx, sqlc.GetUserStreamSessionRankParams{
		ID:     streamSession.ID,
		UserID: alice.ID,
	})
	if err != nil {
		t.Fatalf("get alice rank: %v", err)
	}
	if aliceRank != 1 {
		t.Fatalf("expected alice rank 1, got %d", aliceRank)
	}

	bobRank, err := store.GetUserStreamSessionRank(ctx, sqlc.GetUserStreamSessionRankParams{
		ID:     streamSession.ID,
		UserID: bob.ID,
	})
	if err != nil {
		t.Fatalf("get bob rank: %v", err)
	}
	if bobRank != 2 {
		t.Fatalf("expected bob rank 2, got %d", bobRank)
	}

	_, err = store.GetUserStreamSessionRank(ctx, sqlc.GetUserStreamSessionRankParams{
		ID:     streamSession.ID,
		UserID: carol.ID,
	})
	if err == nil || err != sql.ErrNoRows {
		t.Fatalf("expected no rank for user without gameplay transactions, got %v", err)
	}

	endedSession, winnerCount, err := store.EndActiveStreamSessionAndRecordWinners(ctx)
	if err != nil {
		t.Fatalf("end active stream session: %v", err)
	}
	if endedSession.ID != streamSession.ID {
		t.Fatalf("expected ended session %d, got %d", streamSession.ID, endedSession.ID)
	}
	if winnerCount != 1 {
		t.Fatalf("expected one winner, got %d", winnerCount)
	}

	aliceWins, err := store.GetUserWins(ctx, alice.ID)
	if err != nil {
		t.Fatalf("get alice wins: %v", err)
	}
	if aliceWins != 1 {
		t.Fatalf("expected alice to have 1 win, got %d", aliceWins)
	}

	bobWins, err := store.GetUserWins(ctx, bob.ID)
	if err != nil {
		t.Fatalf("get bob wins: %v", err)
	}
	if bobWins != 0 {
		t.Fatalf("expected bob to have 0 wins, got %d", bobWins)
	}

	carolWins, err := store.GetUserWins(ctx, carol.ID)
	if err != nil {
		t.Fatalf("get carol wins: %v", err)
	}
	if carolWins != 0 {
		t.Fatalf("expected carol to have 0 wins, got %d", carolWins)
	}
}

func TestStreamSessionStandingsTreatRefundAsNeutralGameplay(t *testing.T) {
	t.Parallel()

	conn, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	store := db.NewStore(conn)
	ctx := context.Background()

	alice := createStreamSessionTestUser(t, store, "alice")
	bob := createStreamSessionTestUser(t, store, "bob")

	streamSession, err := store.CreateStreamSession(ctx)
	if err != nil {
		t.Fatalf("create stream session: %v", err)
	}

	createStreamSessionTestTransaction(t, store, alice.ID, -100, routes.TransactionTypeBet)
	createStreamSessionTestTransaction(t, store, alice.ID, 100, "Refund")
	createStreamSessionTestTransaction(t, store, bob.ID, -50, routes.TransactionTypeBet)
	createStreamSessionTestTransaction(t, store, bob.ID, 120, routes.TransactionTypeWin)

	leaders, err := store.ListStreamSessionLeaders(ctx, sqlc.ListStreamSessionLeadersParams{
		ID:     streamSession.ID,
		Limit:  9,
		Offset: 0,
	})
	if err != nil {
		t.Fatalf("list stream session leaders: %v", err)
	}
	if len(leaders) != 2 {
		t.Fatalf("expected 2 leaders with gameplay transactions, got %#v", leaders)
	}
	if leaders[0].Username != "bob" || leaders[0].Profit != 70 {
		t.Fatalf("unexpected first leader: %#v", leaders[0])
	}
	if leaders[1].Username != "alice" || leaders[1].Profit != 0 {
		t.Fatalf("unexpected second leader: %#v", leaders[1])
	}

	aliceProfit, err := store.GetUserStreamSessionProfit(ctx, sqlc.GetUserStreamSessionProfitParams{
		ID:     streamSession.ID,
		UserID: alice.ID,
	})
	if err != nil {
		t.Fatalf("get alice profit: %v", err)
	}
	if aliceProfit != 0 {
		t.Fatalf("expected alice profit 0, got %d", aliceProfit)
	}

	bobProfit, err := store.GetUserStreamSessionProfit(ctx, sqlc.GetUserStreamSessionProfitParams{
		ID:     streamSession.ID,
		UserID: bob.ID,
	})
	if err != nil {
		t.Fatalf("get bob profit: %v", err)
	}
	if bobProfit != 70 {
		t.Fatalf("expected bob profit 70, got %d", bobProfit)
	}

	aliceRank, err := store.GetUserStreamSessionRank(ctx, sqlc.GetUserStreamSessionRankParams{
		ID:     streamSession.ID,
		UserID: alice.ID,
	})
	if err != nil {
		t.Fatalf("get alice rank: %v", err)
	}
	if aliceRank != 2 {
		t.Fatalf("expected alice rank 2, got %d", aliceRank)
	}

	bobRank, err := store.GetUserStreamSessionRank(ctx, sqlc.GetUserStreamSessionRankParams{
		ID:     streamSession.ID,
		UserID: bob.ID,
	})
	if err != nil {
		t.Fatalf("get bob rank: %v", err)
	}
	if bobRank != 1 {
		t.Fatalf("expected bob rank 1, got %d", bobRank)
	}

	endedSession, winnerCount, err := store.EndActiveStreamSessionAndRecordWinners(ctx)
	if err != nil {
		t.Fatalf("end active stream session: %v", err)
	}
	if endedSession.ID != streamSession.ID {
		t.Fatalf("expected ended session %d, got %d", streamSession.ID, endedSession.ID)
	}
	if winnerCount != 1 {
		t.Fatalf("expected one winner, got %d", winnerCount)
	}

	bobWins, err := store.GetUserWins(ctx, bob.ID)
	if err != nil {
		t.Fatalf("get bob wins: %v", err)
	}
	if bobWins != 1 {
		t.Fatalf("expected bob to have 1 win, got %d", bobWins)
	}

	aliceWins, err := store.GetUserWins(ctx, alice.ID)
	if err != nil {
		t.Fatalf("get alice wins: %v", err)
	}
	if aliceWins != 0 {
		t.Fatalf("expected alice to have 0 wins, got %d", aliceWins)
	}
}
