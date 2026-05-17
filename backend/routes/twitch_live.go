package routes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	rewardLiveCacheTTL = 30 * time.Second
	tokenRefreshSkew   = 30 * time.Second
)

var twitchStreamsURL = "https://api.twitch.tv/helix/streams"

type rewardLiveChecker interface {
	LiveState(ctx context.Context) (RewardLiveState, error)
}

type RewardLiveState struct {
	IsLive          bool
	StreamStartedAt time.Time
}

type TwitchRewardLiveChecker struct {
	cfg    TwitchConfig
	client *http.Client
	now    func() time.Time

	mu             sync.Mutex
	appToken       string
	appTokenExpiry time.Time
	state          RewardLiveState
	liveExpiry     time.Time
}

func NewTwitchRewardLiveChecker(cfg TwitchConfig) *TwitchRewardLiveChecker {
	return &TwitchRewardLiveChecker{
		cfg:    cfg,
		client: &http.Client{Timeout: 10 * time.Second},
		now:    time.Now,
	}
}

func (c *TwitchRewardLiveChecker) LiveState(ctx context.Context) (RewardLiveState, error) {
	if c == nil {
		return RewardLiveState{}, nil
	}

	channel := strings.TrimSpace(c.cfg.RewardChannelLogin)
	if channel == "" {
		return RewardLiveState{}, nil
	}

	now := c.now()
	c.mu.Lock()
	if now.Before(c.liveExpiry) {
		state := c.state
		c.mu.Unlock()
		return state, nil
	}
	token := c.appToken
	tokenValid := token != "" && now.Before(c.appTokenExpiry)
	c.mu.Unlock()

	if !tokenValid {
		var err error
		token, err = c.fetchAppToken(ctx)
		if err != nil {
			return RewardLiveState{}, err
		}
	}

	state, err := c.fetchLiveStatus(ctx, token, channel)
	if err != nil {
		return RewardLiveState{}, err
	}

	c.mu.Lock()
	c.state = state
	c.liveExpiry = c.now().Add(rewardLiveCacheTTL)
	c.mu.Unlock()

	return state, nil
}

func (c *TwitchRewardLiveChecker) fetchAppToken(ctx context.Context) (string, error) {
	form := url.Values{}
	form.Set("client_id", c.cfg.ClientID)
	form.Set("client_secret", c.cfg.ClientSecret)
	form.Set("grant_type", "client_credentials")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, twitchTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return "", fmt.Errorf("twitch token request failed: %d", resp.StatusCode)
	}

	var parsed struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if strings.TrimSpace(parsed.AccessToken) == "" {
		return "", fmt.Errorf("twitch token response missing access token")
	}

	expiresAt := c.now().Add(time.Duration(parsed.ExpiresIn) * time.Second)
	if expiresAt.Sub(c.now()) > tokenRefreshSkew {
		expiresAt = expiresAt.Add(-tokenRefreshSkew)
	}

	c.mu.Lock()
	c.appToken = parsed.AccessToken
	c.appTokenExpiry = expiresAt
	c.mu.Unlock()

	return parsed.AccessToken, nil
}

func (c *TwitchRewardLiveChecker) fetchLiveStatus(ctx context.Context, token, channel string) (RewardLiveState, error) {
	reqURL, err := url.Parse(twitchStreamsURL)
	if err != nil {
		return RewardLiveState{}, err
	}
	query := reqURL.Query()
	query.Set("user_login", channel)
	reqURL.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return RewardLiveState{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Client-Id", c.cfg.ClientID)

	resp, err := c.client.Do(req)
	if err != nil {
		return RewardLiveState{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return RewardLiveState{}, fmt.Errorf("twitch streams request failed: %d", resp.StatusCode)
	}

	var parsed struct {
		Data []struct {
			ID        string `json:"id"`
			StartedAt string `json:"started_at"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return RewardLiveState{}, err
	}
	if len(parsed.Data) == 0 {
		return RewardLiveState{}, nil
	}

	startedAt, err := time.Parse(time.RFC3339, parsed.Data[0].StartedAt)
	if err != nil {
		return RewardLiveState{}, err
	}

	return RewardLiveState{
		IsLive:          true,
		StreamStartedAt: startedAt,
	}, nil
}
