package db_test

import (
	"context"
	"database/sql"
	"testing"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

func TestPaidSongRequestTransactionFlow(t *testing.T) {
	t.Parallel()

	conn, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	store := dbpkg.NewStore(conn)
	ctx := context.Background()

	user, err := store.CreateUser(ctx, sqlc.CreateUserParams{
		Username:    "alice",
		IsAdmin:     false,
		TwitchID:    "alice-twitch",
		TwitchLogin: "alice",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if _, err := store.AddUserBalance(ctx, sqlc.AddUserBalanceParams{ID: user.ID, Balance: 200}); err != nil {
		t.Fatalf("seed user balance: %v", err)
	}

	const quantity = int64(3)
	totalCost := quantity * 50

	tx, err := store.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer tx.Rollback()

	updatedUser, err := store.DebitUserBalanceIfSufficientTx(ctx, tx, sqlc.DebitUserBalanceIfSufficientParams{
		ID:      user.ID,
		Balance: totalCost,
	})
	if err != nil {
		t.Fatalf("deduct balance: %v", err)
	}
	if updatedUser.Balance != 50 {
		t.Fatalf("updated balance = %d, want 50", updatedUser.Balance)
	}

	if _, err := store.CreateTransactionTx(ctx, tx, sqlc.CreateTransactionParams{
		UserID: user.ID,
		Amount: -totalCost,
		Type:   routes.TransactionTypeSongRequest,
	}); err != nil {
		t.Fatalf("create transaction: %v", err)
	}

	for i := int64(0); i < quantity; i += 1 {
		if err := store.CreateSongRequestTx(ctx, tx, dbpkg.SongRequestParams{
			UserID:         user.ID,
			SpotifyTrackID: "track-1",
			TrackName:      "Cruel Summer",
			ArtistNames:    "Taylor Swift",
			AlbumName:      "Lover",
			ImageURL:       "https://image.example/cover.jpg",
			ExternalURL:    "https://open.spotify.com/track/track-1",
		}); err != nil {
			t.Fatalf("create song request: %v", err)
		}
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("commit tx: %v", err)
	}

	refetchedUser, err := store.GetUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if refetchedUser.Balance != 50 {
		t.Fatalf("persisted balance = %d, want 50", refetchedUser.Balance)
	}

	txs, err := store.ListTransactionsByUser(ctx, sqlc.ListTransactionsByUserParams{
		UserID: user.ID,
		Offset: 0,
	})
	if err != nil {
		t.Fatalf("list transactions: %v", err)
	}
	if len(txs) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(txs))
	}
	if txs[0].Type != routes.TransactionTypeSongRequest || txs[0].Amount != -totalCost {
		t.Fatalf("unexpected transaction: %#v", txs[0])
	}

	var requestCount int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM song_requests WHERE user_id = $1`, user.ID).Scan(&requestCount); err != nil {
		t.Fatalf("count song requests: %v", err)
	}
	if requestCount != int(quantity) {
		t.Fatalf("expected %d song request rows, got %d", quantity, requestCount)
	}
}

func TestPaidSongRequestTransactionRollbackRestoresBalance(t *testing.T) {
	t.Parallel()

	conn, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	store := dbpkg.NewStore(conn)
	ctx := context.Background()

	user, err := store.CreateUser(ctx, sqlc.CreateUserParams{
		Username:    "rollback_song",
		IsAdmin:     false,
		TwitchID:    "rollback-song-twitch",
		TwitchLogin: "rollback_song",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if _, err := store.AddUserBalance(ctx, sqlc.AddUserBalanceParams{ID: user.ID, Balance: 200}); err != nil {
		t.Fatalf("seed user balance: %v", err)
	}

	tx, err := store.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer tx.Rollback()

	if _, err := store.DebitUserBalanceIfSufficientTx(ctx, tx, sqlc.DebitUserBalanceIfSufficientParams{
		ID:      user.ID,
		Balance: 50,
	}); err != nil {
		t.Fatalf("debit balance: %v", err)
	}

	if err := store.CreateSongRequestTx(ctx, tx, dbpkg.SongRequestParams{
		UserID:         user.ID + 9999,
		SpotifyTrackID: "track-bad",
		TrackName:      "Broken Song",
		ArtistNames:    "Test Artist",
		AlbumName:      "Broken Album",
		ImageURL:       "https://image.example/cover.jpg",
		ExternalURL:    "https://open.spotify.com/track/track-bad",
	}); err == nil {
		t.Fatalf("expected create song request to fail")
	}

	refetchedUser, err := store.GetUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user before rollback: %v", err)
	}
	if refetchedUser.Balance != 200 {
		t.Fatalf("balance visible outside tx = %d, want 200", refetchedUser.Balance)
	}

	if err := tx.Rollback(); err != nil {
		t.Fatalf("rollback tx: %v", err)
	}

	refetchedUser, err = store.GetUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user after rollback: %v", err)
	}
	if refetchedUser.Balance != 200 {
		t.Fatalf("persisted balance after rollback = %d, want 200", refetchedUser.Balance)
	}
}

func TestClearSongRequests(t *testing.T) {
	t.Parallel()

	conn, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	store := dbpkg.NewStore(conn)
	ctx := context.Background()

	user, err := store.CreateUser(ctx, sqlc.CreateUserParams{
		Username:    "clearuser",
		IsAdmin:     false,
		TwitchID:    "cleartwitch",
		TwitchLogin: "clearlogin",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	for i := 0; i < 2; i++ {
		if err := store.CreateSongRequest(ctx, dbpkg.SongRequestParams{
			UserID:         user.ID,
			SpotifyTrackID: "track-clear",
			TrackName:      "Reset Song Search",
			ArtistNames:    "Test Artist",
			AlbumName:      "Test Album",
			ImageURL:       "https://image.example/cover.jpg",
			ExternalURL:    "https://open.spotify.com/track/track-clear",
		}); err != nil {
			t.Fatalf("create song request %d: %v", i, err)
		}
	}

	if err := store.ClearSongRequests(ctx); err != nil {
		t.Fatalf("clear song requests: %v", err)
	}

	var requestCount int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM song_requests`).Scan(&requestCount); err != nil {
		t.Fatalf("count song requests: %v", err)
	}
	if requestCount != 0 {
		t.Fatalf("expected song requests to be cleared, got %d rows", requestCount)
	}
}

func TestGetRandomSongRequest(t *testing.T) {
	t.Parallel()

	conn, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	store := dbpkg.NewStore(conn)
	ctx := context.Background()

	user, err := store.CreateUser(ctx, sqlc.CreateUserParams{
		Username:    "randomuser",
		IsAdmin:     false,
		TwitchID:    "random-twitch",
		TwitchLogin: "randomlogin",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if err := store.CreateSongRequest(ctx, dbpkg.SongRequestParams{
		UserID:         user.ID,
		SpotifyTrackID: "track-random",
		TrackName:      "Random Song",
		ArtistNames:    "Random Artist",
		AlbumName:      "Random Album",
		ImageURL:       "https://image.example/random.jpg",
		ExternalURL:    "https://open.spotify.com/track/track-random",
	}); err != nil {
		t.Fatalf("create song request: %v", err)
	}

	otherUser, err := store.CreateUser(ctx, sqlc.CreateUserParams{
		Username:    "otheruser",
		IsAdmin:     false,
		TwitchID:    "other-twitch",
		TwitchLogin: "otherlogin",
	})
	if err != nil {
		t.Fatalf("create other user: %v", err)
	}

	if err := store.CreateSongRequest(ctx, dbpkg.SongRequestParams{
		UserID:         otherUser.ID,
		SpotifyTrackID: "track-random",
		TrackName:      "Random Song",
		ArtistNames:    "Random Artist",
		AlbumName:      "Random Album",
		ImageURL:       "https://image.example/random2.jpg",
		ExternalURL:    "https://open.spotify.com/track/track-random",
	}); err != nil {
		t.Fatalf("create duplicate song request: %v", err)
	}

	if err := store.CreateSongRequest(ctx, dbpkg.SongRequestParams{
		UserID:         user.ID,
		SpotifyTrackID: "track-other",
		TrackName:      "Other Song",
		ArtistNames:    "Other Artist",
		AlbumName:      "Other Album",
		ImageURL:       "https://image.example/other.jpg",
		ExternalURL:    "https://open.spotify.com/track/track-other",
	}); err != nil {
		t.Fatalf("create other song request: %v", err)
	}

	row, err := store.GetRandomSongRequest(ctx)
	if err != nil {
		t.Fatalf("get random song request: %v", err)
	}
	if row.SpotifyTrackID != "track-random" || row.TrackName != "Random Song" || row.ArtistNames != "Random Artist" || row.AlbumName != "Random Album" {
		t.Fatalf("unexpected random song request row: %#v", row)
	}
	if row.Username != "randomuser" && row.Username != "otheruser" {
		t.Fatalf("unexpected username in random song request row: %#v", row)
	}

	var duplicateCount int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM song_requests WHERE spotify_track_id = $1`, "track-random").Scan(&duplicateCount); err != nil {
		t.Fatalf("count duplicate song requests: %v", err)
	}
	if duplicateCount != 0 {
		t.Fatalf("expected duplicate song requests to be removed, got %d rows", duplicateCount)
	}

	var otherCount int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM song_requests WHERE spotify_track_id = $1`, "track-other").Scan(&otherCount); err != nil {
		t.Fatalf("count other song requests: %v", err)
	}
	if otherCount != 1 {
		t.Fatalf("expected unrelated song requests to remain, got %d rows", otherCount)
	}

	played, err := store.SongAlreadyPlayed(ctx, "track-random")
	if err != nil {
		t.Fatalf("check played song request: %v", err)
	}
	if !played {
		t.Fatalf("expected selected song to be marked as played")
	}
}

func TestGetRandomSongRequestEmpty(t *testing.T) {
	t.Parallel()

	conn, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	store := dbpkg.NewStore(conn)
	ctx := context.Background()

	if _, err := store.GetRandomSongRequest(ctx); err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestClearPlayedSongRequests(t *testing.T) {
	t.Parallel()

	conn, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	store := dbpkg.NewStore(conn)
	ctx := context.Background()

	if err := store.Queries.CreatePlayedSongRequest(ctx, sqlc.CreatePlayedSongRequestParams{
		SpotifyTrackID: "played-track",
		TrackName:      "Played Song",
		ArtistNames:    "Played Artist",
		AlbumName:      "Played Album",
	}); err != nil {
		t.Fatalf("create played song request: %v", err)
	}

	played, err := store.SongAlreadyPlayed(ctx, "played-track")
	if err != nil {
		t.Fatalf("check played song request before clear: %v", err)
	}
	if !played {
		t.Fatalf("expected played song request to exist before clear")
	}

	if err := store.ClearPlayedSongRequests(ctx); err != nil {
		t.Fatalf("clear played song requests: %v", err)
	}

	played, err = store.SongAlreadyPlayed(ctx, "played-track")
	if err != nil {
		t.Fatalf("check played song request after clear: %v", err)
	}
	if played {
		t.Fatalf("expected played song request to be cleared")
	}
}
