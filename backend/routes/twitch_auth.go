package routes

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

const signupBonusAmount int64 = 1000

const twitchStateCookie = "twitch_oauth_state"

var (
	twitchAuthorizeURL = "https://id.twitch.tv/oauth2/authorize"
	twitchTokenURL     = "https://id.twitch.tv/oauth2/token"
	twitchUsersURL     = "https://api.twitch.tv/helix/users"
	twitchCodeExchange = exchangeTwitchCode
	twitchUserLookup   = fetchTwitchUser
)

type TwitchConfig struct {
	ClientID           string
	ClientSecret       string
	RedirectURI        string
	RewardChannelLogin string
	PostAuthURL        string
}

type twitchAuthQuerier interface {
	GetUserByTwitchID(ctx context.Context, twitchID string) (sqlc.User, error)
	CreateUser(ctx context.Context, arg sqlc.CreateUserParams) (sqlc.User, error)
	UpdateUserFromTwitch(ctx context.Context, arg sqlc.UpdateUserFromTwitchParams) error
	AddUserBalance(ctx context.Context, arg sqlc.AddUserBalanceParams) (sqlc.User, error)
	CreateTransaction(ctx context.Context, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error)
	sessionCreator
}

func randomHex(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func TwitchAuthStart(c *gin.Context, cfg TwitchConfig, cookieCfg CookieConfig) {
	state, err := randomHex(32)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to initialize auth")
		return
	}

	const tenMinutes = 10 * 60
	writeCookie(c, twitchStateCookie, state, tenMinutes, true, cookieCfg)

	params := url.Values{}
	params.Set("client_id", cfg.ClientID)
	params.Set("redirect_uri", cfg.RedirectURI)
	params.Set("response_type", "code")
	params.Set("state", state)
	params.Set("scope", "")

	c.Redirect(http.StatusTemporaryRedirect, twitchAuthorizeURL+"?"+params.Encode())
}

func TwitchAuthCallback(c *gin.Context, queries twitchAuthQuerier, cfg TwitchConfig, cookieCfg CookieConfig) {
	ctx := c.Request.Context()
	state := strings.TrimSpace(c.Query("state"))
	code := strings.TrimSpace(c.Query("code"))
	if state == "" || code == "" {
		respondError(c, http.StatusBadRequest, "Invalid OAuth callback")
		return
	}

	stateCookie, err := c.Cookie(twitchStateCookie)
	if err != nil || stateCookie == "" || stateCookie != state {
		respondError(c, http.StatusUnauthorized, "Invalid OAuth state")
		return
	}
	writeCookie(c, twitchStateCookie, "", -1, true, cookieCfg)

	accessToken, err := twitchCodeExchange(ctx, cfg, code)
	if err != nil {
		respondError(c, http.StatusBadGateway, "Failed to authenticate with Twitch")
		return
	}

	tUser, err := twitchUserLookup(ctx, cfg.ClientID, accessToken)
	if err != nil {
		respondError(c, http.StatusBadGateway, "Failed to fetch Twitch profile")
		return
	}

	if !validateUsername(c, tUser.DisplayName) {
		return
	}
	if strings.TrimSpace(tUser.ID) == "" || strings.TrimSpace(tUser.Login) == "" {
		respondError(c, http.StatusBadGateway, "Invalid Twitch profile")
		return
	}

	user, err := queries.GetUserByTwitchID(ctx, tUser.ID)
	if err != nil {
		if err != sql.ErrNoRows {
			respondError(c, http.StatusInternalServerError, "Failed to load account")
			return
		}

		user, err = queries.CreateUser(ctx, sqlc.CreateUserParams{
			Username:    tUser.DisplayName,
			IsAdmin:     false,
			TwitchID:    tUser.ID,
			TwitchLogin: tUser.Login,
		})
		if err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to create account")
			return
		}

		if _, err := queries.AddUserBalance(ctx, sqlc.AddUserBalanceParams{ID: user.ID, Balance: signupBonusAmount}); err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to add signup bonus")
			return
		}

		if _, err := queries.CreateTransaction(ctx, sqlc.CreateTransactionParams{
			UserID: user.ID,
			Amount: signupBonusAmount,
			Type:   TransactionTypeSignupBonus,
		}); err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to record signup bonus")
			return
		}
	} else {
		if err := queries.UpdateUserFromTwitch(ctx, sqlc.UpdateUserFromTwitchParams{
			ID:          user.ID,
			Username:    tUser.DisplayName,
			TwitchLogin: tUser.Login,
		}); err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to refresh profile")
			return
		}
	}

	if err := CreateSessionAndCookies(ctx, c, user.ID, queries, cookieCfg); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to create session")
		return
	}

	redirectURL := strings.TrimSpace(cfg.PostAuthURL)
	if redirectURL == "" {
		redirectURL = "/"
	}
	c.Redirect(http.StatusSeeOther, redirectURL)
}

func exchangeTwitchCode(ctx context.Context, cfg TwitchConfig, code string) (string, error) {
	form := url.Values{}
	form.Set("client_id", cfg.ClientID)
	form.Set("client_secret", cfg.ClientSecret)
	form.Set("code", code)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", cfg.RedirectURI)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, twitchTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", errors.New("twitch token exchange failed")
	}

	var parsed struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if parsed.AccessToken == "" {
		return "", errors.New("missing twitch access token")
	}
	return parsed.AccessToken, nil
}

type twitchUser struct {
	ID          string `json:"id"`
	Login       string `json:"login"`
	DisplayName string `json:"display_name"`
}

func fetchTwitchUser(ctx context.Context, clientID, accessToken string) (twitchUser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, twitchUsersURL, nil)
	if err != nil {
		return twitchUser{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Client-Id", clientID)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return twitchUser{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return twitchUser{}, errors.New("twitch user lookup failed")
	}

	var parsed struct {
		Data []twitchUser `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return twitchUser{}, err
	}
	if len(parsed.Data) == 0 {
		return twitchUser{}, sql.ErrNoRows
	}
	return parsed.Data[0], nil
}
