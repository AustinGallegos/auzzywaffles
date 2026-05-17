package routes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTwitchRewardLiveCheckerCachesLiveStatus(t *testing.T) {
	origTokenURL := twitchTokenURL
	origStreamsURL := twitchStreamsURL
	defer func() {
		twitchTokenURL = origTokenURL
		twitchStreamsURL = origStreamsURL
	}()

	tokenCalls := 0
	streamCalls := 0
	streamLive := true
	streamStartedAt := "2024-01-01T11:00:00Z"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth2/token":
			tokenCalls++
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "app-token",
				"expires_in":   3600,
			})
		case "/helix/streams":
			streamCalls++
			if streamLive {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]string{{"id": "stream-1", "started_at": streamStartedAt}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	twitchTokenURL = srv.URL + "/oauth2/token"
	twitchStreamsURL = srv.URL + "/helix/streams"

	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	checker := NewTwitchRewardLiveChecker(TwitchConfig{
		ClientID:           "cid",
		ClientSecret:       "secret",
		RewardChannelLogin: "auzzywaffles",
	})
	checker.client = srv.Client()
	checker.now = func() time.Time { return now }

	state, err := checker.LiveState(context.Background())
	if err != nil {
		t.Fatalf("LiveState() error = %v", err)
	}
	if !state.IsLive {
		t.Fatalf("expected live status true")
	}
	expectedStartedAt, _ := time.Parse(time.RFC3339, streamStartedAt)
	if !state.StreamStartedAt.Equal(expectedStartedAt) {
		t.Fatalf("unexpected started_at: %v", state.StreamStartedAt)
	}
	if tokenCalls != 1 || streamCalls != 1 {
		t.Fatalf("unexpected call counts token=%d stream=%d", tokenCalls, streamCalls)
	}

	streamLive = false
	state, err = checker.LiveState(context.Background())
	if err != nil {
		t.Fatalf("LiveState() cached error = %v", err)
	}
	if !state.IsLive {
		t.Fatalf("expected cached live status true")
	}
	if tokenCalls != 1 || streamCalls != 1 {
		t.Fatalf("cache should prevent new requests token=%d stream=%d", tokenCalls, streamCalls)
	}

	now = now.Add(rewardLiveCacheTTL + time.Second)
	state, err = checker.LiveState(context.Background())
	if err != nil {
		t.Fatalf("LiveState() refresh error = %v", err)
	}
	if state.IsLive {
		t.Fatalf("expected refreshed live status false")
	}
	if tokenCalls != 1 || streamCalls != 2 {
		t.Fatalf("unexpected refresh call counts token=%d stream=%d", tokenCalls, streamCalls)
	}
}
