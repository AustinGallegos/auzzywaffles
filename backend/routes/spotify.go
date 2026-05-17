package routes

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	spotifyTokenRefreshSkew = 30 * time.Second
	spotifyRequestTimeout   = 5 * time.Second
	spotifyDefaultLimit     = 10
	spotifyMaxLimit         = 25
	spotifyMinQueryLength   = 2
)

var (
	spotifyTokenURL  = "https://accounts.spotify.com/api/token"
	spotifySearchURL = "https://api.spotify.com/v1/search"

	errSpotifyNotConfigured = errors.New("spotify search is not configured")
	errSpotifyUpstream      = errors.New("spotify upstream request failed")
)

type SpotifyConfig struct {
	ClientID     string
	ClientSecret string
}

type SpotifyTrackResult struct {
	SpotifyTrackID string   `json:"spotifyTrackId"`
	Name           string   `json:"name"`
	Artists        []string `json:"artists"`
	AlbumName      string   `json:"albumName"`
	ImageURL       *string  `json:"imageUrl"`
	ExternalURL    string   `json:"externalUrl"`
}

type spotifyTrackSearcher interface {
	SearchTracks(ctx context.Context, query string, limit int) ([]SpotifyTrackResult, error)
}

type SpotifyCatalogSearcher struct {
	cfg    SpotifyConfig
	client *http.Client
	now    func() time.Time

	mu          sync.Mutex
	accessToken string
	tokenExpiry time.Time
}

func NewSpotifyCatalogSearcher(cfg SpotifyConfig) *SpotifyCatalogSearcher {
	return &SpotifyCatalogSearcher{
		cfg:    cfg,
		client: &http.Client{Timeout: spotifyRequestTimeout},
		now:    time.Now,
	}
}

func SpotifySearch(c *gin.Context, searcher spotifyTrackSearcher) {
	if searcher == nil {
		respondError(c, http.StatusServiceUnavailable, "Spotify search is unavailable")
		return
	}

	query := strings.TrimSpace(c.Query("q"))
	if len(query) < spotifyMinQueryLength {
		respondError(c, http.StatusBadRequest, "Query must be at least 2 characters")
		return
	}

	limit := spotifyDefaultLimit
	if rawLimit := strings.TrimSpace(c.Query("limit")); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed <= 0 {
			respondError(c, http.StatusBadRequest, "Limit must be a positive integer")
			return
		}
		if parsed < limit {
			limit = parsed
		} else {
			limit = parsed
		}
	}
	if limit > spotifyMaxLimit {
		limit = spotifyMaxLimit
	}

	items, err := searcher.SearchTracks(c.Request.Context(), query, limit)
	if err != nil {
		switch {
		case errors.Is(err, errSpotifyNotConfigured):
			respondError(c, http.StatusServiceUnavailable, "Spotify search is unavailable")
		case errors.Is(err, errSpotifyUpstream):
			respondError(c, http.StatusBadGateway, "Failed to search Spotify")
		default:
			respondError(c, http.StatusBadGateway, "Failed to search Spotify")
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *SpotifyCatalogSearcher) SearchTracks(ctx context.Context, query string, limit int) ([]SpotifyTrackResult, error) {
	if s == nil {
		return nil, errSpotifyNotConfigured
	}
	if strings.TrimSpace(s.cfg.ClientID) == "" || strings.TrimSpace(s.cfg.ClientSecret) == "" {
		return nil, errSpotifyNotConfigured
	}

	token, err := s.appToken(ctx, false)
	if err != nil {
		return nil, err
	}

	items, unauthorized, err := s.searchTracksOnce(ctx, token, query, limit)
	if unauthorized {
		token, err = s.appToken(ctx, true)
		if err != nil {
			return nil, err
		}
		items, unauthorized, err = s.searchTracksOnce(ctx, token, query, limit)
		if unauthorized {
			return nil, errSpotifyUpstream
		}
	}
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (s *SpotifyCatalogSearcher) appToken(ctx context.Context, forceRefresh bool) (string, error) {
	now := s.now()
	s.mu.Lock()
	if !forceRefresh && s.accessToken != "" && now.Before(s.tokenExpiry) {
		token := s.accessToken
		s.mu.Unlock()
		return token, nil
	}
	s.mu.Unlock()

	form := url.Values{}
	form.Set("grant_type", "client_credentials")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, spotifyTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("%w: %v", errSpotifyUpstream, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(s.cfg.ClientID+":"+s.cfg.ClientSecret)))

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", errSpotifyUpstream, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return "", fmt.Errorf("%w: token status %d", errSpotifyUpstream, resp.StatusCode)
	}

	var parsed struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", fmt.Errorf("%w: %v", errSpotifyUpstream, err)
	}
	if strings.TrimSpace(parsed.AccessToken) == "" {
		return "", fmt.Errorf("%w: missing access token", errSpotifyUpstream)
	}

	expiresAt := s.now().Add(time.Duration(parsed.ExpiresIn) * time.Second)
	if expiresAt.Sub(s.now()) > spotifyTokenRefreshSkew {
		expiresAt = expiresAt.Add(-spotifyTokenRefreshSkew)
	}

	s.mu.Lock()
	s.accessToken = parsed.AccessToken
	s.tokenExpiry = expiresAt
	s.mu.Unlock()

	return parsed.AccessToken, nil
}

func (s *SpotifyCatalogSearcher) searchTracksOnce(ctx context.Context, token, query string, limit int) ([]SpotifyTrackResult, bool, error) {
	reqURL, err := url.Parse(spotifySearchURL)
	if err != nil {
		return nil, false, fmt.Errorf("%w: %v", errSpotifyUpstream, err)
	}

	params := reqURL.Query()
	params.Set("q", query)
	params.Set("type", "track")
	params.Set("limit", strconv.Itoa(limit))
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return nil, false, fmt.Errorf("%w: %v", errSpotifyUpstream, err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("%w: %v", errSpotifyUpstream, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, true, nil
	}
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, false, fmt.Errorf("%w: search status %d", errSpotifyUpstream, resp.StatusCode)
	}

	var parsed struct {
		Tracks struct {
			Items []struct {
				ID      string `json:"id"`
				Name    string `json:"name"`
				Artists []struct {
					Name string `json:"name"`
				} `json:"artists"`
				Album struct {
					Name   string `json:"name"`
					Images []struct {
						URL string `json:"url"`
					} `json:"images"`
				} `json:"album"`
				ExternalURLs struct {
					Spotify string `json:"spotify"`
				} `json:"external_urls"`
			} `json:"items"`
		} `json:"tracks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, false, fmt.Errorf("%w: %v", errSpotifyUpstream, err)
	}

	items := make([]SpotifyTrackResult, 0, len(parsed.Tracks.Items))
	for _, item := range parsed.Tracks.Items {
		artists := make([]string, 0, len(item.Artists))
		for _, artist := range item.Artists {
			if name := strings.TrimSpace(artist.Name); name != "" {
				artists = append(artists, name)
			}
		}

		var imageURL *string
		if len(item.Album.Images) > 0 {
			if url := strings.TrimSpace(item.Album.Images[0].URL); url != "" {
				imageURL = &url
			}
		}

		items = append(items, SpotifyTrackResult{
			SpotifyTrackID: strings.TrimSpace(item.ID),
			Name:           strings.TrimSpace(item.Name),
			Artists:        artists,
			AlbumName:      strings.TrimSpace(item.Album.Name),
			ImageURL:       imageURL,
			ExternalURL:    strings.TrimSpace(item.ExternalURLs.Spotify),
		})
	}

	return items, false, nil
}
