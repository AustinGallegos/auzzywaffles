package routes

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSpotifyCatalogSearcherCachesTokenAndSearches(t *testing.T) {
	origTokenURL := spotifyTokenURL
	origSearchURL := spotifySearchURL
	defer func() {
		spotifyTokenURL = origTokenURL
		spotifySearchURL = origSearchURL
	}()

	tokenCalls := 0
	searchCalls := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/token":
			tokenCalls++
			if got := r.Header.Get("Authorization"); got != "Basic "+base64.StdEncoding.EncodeToString([]byte("cid:secret")) {
				t.Fatalf("authorization header = %q", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "token-1",
				"expires_in":   3600,
			})
		case "/v1/search":
			searchCalls++
			if got := r.Header.Get("Authorization"); got != "Bearer token-1" {
				t.Fatalf("bearer token = %q", got)
			}
			if got := r.URL.Query().Get("q"); got != "taylor" {
				t.Fatalf("query = %q", got)
			}
			if got := r.URL.Query().Get("type"); got != "track" {
				t.Fatalf("type = %q", got)
			}
			if got := r.URL.Query().Get("limit"); got != "10" {
				t.Fatalf("limit = %q", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tracks": map[string]any{
					"items": []map[string]any{
						{
							"id":   "track-1",
							"name": "Cruel Summer",
							"artists": []map[string]string{
								{"name": "Taylor Swift"},
							},
							"album": map[string]any{
								"name": "Lover",
								"images": []map[string]string{
									{"url": "https://image.example/cover.jpg"},
								},
							},
							"external_urls": map[string]string{
								"spotify": "https://open.spotify.com/track/track-1",
							},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	spotifyTokenURL = srv.URL + "/api/token"
	spotifySearchURL = srv.URL + "/v1/search"

	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	searcher := NewSpotifyCatalogSearcher(SpotifyConfig{ClientID: "cid", ClientSecret: "secret"})
	searcher.client = srv.Client()
	searcher.now = func() time.Time { return now }

	items, err := searcher.SearchTracks(context.Background(), "taylor", 10)
	if err != nil {
		t.Fatalf("SearchTracks() error = %v", err)
	}
	if len(items) != 1 || items[0].SpotifyTrackID != "track-1" {
		t.Fatalf("unexpected items: %+v", items)
	}
	if tokenCalls != 1 || searchCalls != 1 {
		t.Fatalf("call counts token=%d search=%d", tokenCalls, searchCalls)
	}

	items, err = searcher.SearchTracks(context.Background(), "taylor", 10)
	if err != nil {
		t.Fatalf("second SearchTracks() error = %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("unexpected second result: %+v", items)
	}
	if tokenCalls != 1 || searchCalls != 2 {
		t.Fatalf("call counts after cache token=%d search=%d", tokenCalls, searchCalls)
	}
}

func TestSpotifyCatalogSearcherRefreshesTokenAfterUnauthorized(t *testing.T) {
	origTokenURL := spotifyTokenURL
	origSearchURL := spotifySearchURL
	defer func() {
		spotifyTokenURL = origTokenURL
		spotifySearchURL = origSearchURL
	}()

	tokenCalls := 0
	searchCalls := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/token":
			tokenCalls++
			token := "token-1"
			if tokenCalls > 1 {
				token = "token-2"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": token,
				"expires_in":   3600,
			})
		case "/v1/search":
			searchCalls++
			auth := r.Header.Get("Authorization")
			if searchCalls == 1 {
				if auth != "Bearer token-1" {
					t.Fatalf("first bearer token = %q", auth)
				}
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if auth != "Bearer token-2" {
				t.Fatalf("second bearer token = %q", auth)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tracks": map[string]any{"items": []any{}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	spotifyTokenURL = srv.URL + "/api/token"
	spotifySearchURL = srv.URL + "/v1/search"

	searcher := NewSpotifyCatalogSearcher(SpotifyConfig{ClientID: "cid", ClientSecret: "secret"})
	searcher.client = srv.Client()

	items, err := searcher.SearchTracks(context.Background(), "taylor", 10)
	if err != nil {
		t.Fatalf("SearchTracks() error = %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("unexpected items: %+v", items)
	}
	if tokenCalls != 2 || searchCalls != 2 {
		t.Fatalf("call counts token=%d search=%d", tokenCalls, searchCalls)
	}
}

func TestSpotifyCatalogSearcherReturnsUnconfiguredError(t *testing.T) {
	t.Parallel()

	searcher := NewSpotifyCatalogSearcher(SpotifyConfig{})
	_, err := searcher.SearchTracks(context.Background(), "taylor", 10)
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("unexpected error: %v", err)
	}
}
