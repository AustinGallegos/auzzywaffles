package routes_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

type fakeSpotifySearcher struct {
	items []routes.SpotifyTrackResult
	err   error
	query string
	limit int
}

func (f *fakeSpotifySearcher) SearchTracks(_ context.Context, query string, limit int) ([]routes.SpotifyTrackResult, error) {
	f.query = query
	f.limit = limit
	return f.items, f.err
}

func TestSpotifySearchSuccess(t *testing.T) {
	t.Parallel()

	imageURL := "https://image.example/cover.jpg"
	searcher := &fakeSpotifySearcher{
		items: []routes.SpotifyTrackResult{
			{
				SpotifyTrackID: "track-1",
				Name:           "Cruel Summer",
				Artists:        []string{"Taylor Swift"},
				AlbumName:      "Lover",
				ImageURL:       &imageURL,
				ExternalURL:    "https://open.spotify.com/track/track-1",
			},
		},
	}

	c, w := makeRequest(http.MethodGet, "/spotify/search?q=taylor&limit=99", "")
	routes.SpotifySearch(c, searcher)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if searcher.query != "taylor" {
		t.Fatalf("query = %q, want %q", searcher.query, "taylor")
	}
	if searcher.limit != 25 {
		t.Fatalf("limit = %d, want %d", searcher.limit, 25)
	}

	var body struct {
		Items []routes.SpotifyTrackResult `json:"items"`
	}
	parseResponse(t, w, &body)
	if len(body.Items) != 1 || body.Items[0].SpotifyTrackID != "track-1" {
		t.Fatalf("unexpected items: %+v", body.Items)
	}
}

func TestSpotifySearchRejectsInvalidQuery(t *testing.T) {
	t.Parallel()

	c, w := makeRequest(http.MethodGet, "/spotify/search?q=a", "")
	routes.SpotifySearch(c, &fakeSpotifySearcher{})

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestSpotifySearchRejectsInvalidLimit(t *testing.T) {
	t.Parallel()

	c, w := makeRequest(http.MethodGet, "/spotify/search?q=taylor&limit=abc", "")
	routes.SpotifySearch(c, &fakeSpotifySearcher{})

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestSpotifySearchMapsSearcherErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "unconfigured", err: errors.New("spotify search is not configured"), want: http.StatusBadGateway},
		{name: "upstream", err: errors.New("spotify upstream request failed"), want: http.StatusBadGateway},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, w := makeRequest(http.MethodGet, "/spotify/search?q=taylor", "")
			routes.SpotifySearch(c, &fakeSpotifySearcher{err: tt.err})

			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}

func TestSpotifySearchUnavailableWithoutSearcher(t *testing.T) {
	t.Parallel()

	c, w := makeRequest(http.MethodGet, "/spotify/search?q=taylor", "")
	routes.SpotifySearch(c, nil)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusServiceUnavailable)
	}
}
