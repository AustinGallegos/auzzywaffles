package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/internal/testdb"
)

func TestCurrentSchemaSmoke(t *testing.T) {
	t.Parallel()

	db, cleanup := testdb.SetupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	q := sqlc.New(db)

	user, err := q.CreateUser(ctx, sqlc.CreateUserParams{
		Username:    "alice",
		IsAdmin:     false,
		TwitchID:    "twitch-alice-1",
		TwitchLogin: "alice",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	event, err := q.CreateEvent(ctx, sqlc.CreateEventParams{
		Name:       "match",
		StartTime:  time.Now().Add(-time.Minute),
		EndTime:    time.Now().Add(time.Hour),
		SideA:      "A",
		SideB:      "B",
		SideAColor: "#3b82f6",
		SideBColor: "#ef4444",
	})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}

	if _, err := q.CreateBet(ctx, sqlc.CreateBetParams{
		UserID:  user.ID,
		EventID: event.ID,
		Side:    "A",
		Amount:  25,
	}); err != nil {
		t.Fatalf("create bet: %v", err)
	}

	session, err := q.CreateSession(ctx, sqlc.CreateSessionParams{
		UserID:    user.ID,
		Token:     "session-token",
		CsrfToken: "csrf-token",
	})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if session.UserID != user.ID {
		t.Fatalf("session user_id = %d, want %d", session.UserID, user.ID)
	}

	if _, err := q.GetSession(ctx, "session-token"); err != nil {
		t.Fatalf("get session: %v", err)
	}

	if _, err := db.ExecContext(ctx, `
INSERT INTO song_requests (user_id, spotify_track_id, track_name, artist_names, album_name, image_url, external_url)
VALUES ($1, $2, $3, $4, $5, $6, $7)
`, user.ID, "track-1", "Cruel Summer", "Taylor Swift", "Lover", "https://image.example/cover.jpg", "https://open.spotify.com/track/track-1"); err != nil {
		t.Fatalf("insert song request: %v", err)
	}
}
