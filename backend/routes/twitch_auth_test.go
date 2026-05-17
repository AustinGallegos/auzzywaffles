package routes_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

func TestTwitchAuthStartRedirectsAndSetsStateCookie(t *testing.T) {
	t.Parallel()

	c, w := makeRequest(http.MethodGet, "/auth/twitch/start", "")

	cfg := routes.TwitchConfig{
		ClientID:    "client-id",
		RedirectURI: "http://localhost:8080/auth/twitch/callback",
	}
	cookieCfg := routes.CookieConfig{}

	routes.TwitchAuthStart(c, cfg, cookieCfg)

	if w.Code != http.StatusTemporaryRedirect {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusTemporaryRedirect)
	}

	loc := w.Header().Get("Location")
	if !strings.HasPrefix(loc, "https://id.twitch.tv/oauth2/authorize?") {
		t.Fatalf("unexpected redirect location: %s", loc)
	}
	u, err := url.Parse(loc)
	if err != nil {
		t.Fatalf("parse redirect URL: %v", err)
	}
	q := u.Query()
	if q.Get("client_id") != cfg.ClientID {
		t.Fatalf("client_id = %q, want %q", q.Get("client_id"), cfg.ClientID)
	}
	if q.Get("redirect_uri") != cfg.RedirectURI {
		t.Fatalf("redirect_uri = %q, want %q", q.Get("redirect_uri"), cfg.RedirectURI)
	}
	if q.Get("response_type") != "code" {
		t.Fatalf("response_type = %q, want code", q.Get("response_type"))
	}
	if q.Get("state") == "" {
		t.Fatalf("missing oauth state")
	}

	cookies := w.Result().Cookies()
	found := false
	for _, cookie := range cookies {
		if cookie.Name == "twitch_oauth_state" {
			found = true
			if cookie.Value == "" {
				t.Fatalf("twitch_oauth_state cookie is empty")
			}
			if !cookie.HttpOnly {
				t.Fatalf("expected state cookie to be HttpOnly")
			}
		}
	}
	if !found {
		t.Fatalf("expected twitch_oauth_state cookie")
	}
}

func TestTwitchAuthCallbackRejectsInvalidState(t *testing.T) {
	t.Parallel()

	c, w := makeRequest(http.MethodGet, "/auth/twitch/callback?state=state-from-query&code=abc123", "")
	c.Request.AddCookie(&http.Cookie{Name: "twitch_oauth_state", Value: "different-cookie-state"})

	cfg := routes.TwitchConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURI:  "http://localhost:8080/auth/twitch/callback",
		PostAuthURL:  "http://localhost:5173",
	}

	routes.TwitchAuthCallback(c, nil, cfg, routes.CookieConfig{})

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}

	var body map[string]string
	parseResponse(t, w, &body)
	if body["error"] != "Invalid OAuth state" {
		t.Fatalf("error = %q, want %q", body["error"], "Invalid OAuth state")
	}
}

func TestTwitchAuthCallbackRejectsMissingCodeOrState(t *testing.T) {
	t.Parallel()

	tests := []string{
		"/auth/twitch/callback?state=state-only",
		"/auth/twitch/callback?code=code-only",
	}

	for _, path := range tests {
		path := path
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			c, w := makeRequest(http.MethodGet, path, "")
			routes.TwitchAuthCallback(c, nil, routes.TwitchConfig{}, routes.CookieConfig{})
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestTwitchAuthCallbackHandlesExchangeFailure(t *testing.T) {
	t.Parallel()

	c, w := makeRequest(http.MethodGet, "/auth/twitch/callback?state=state-from-query&code=abc123", "")
	c.Request.AddCookie(&http.Cookie{Name: "twitch_oauth_state", Value: "state-from-query"})

	cfg := routes.TwitchConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURI:  "http://localhost:8080/auth/twitch/callback",
		PostAuthURL:  "http://localhost:5173",
	}

	routes.TwitchAuthCallback(c, nil, cfg, routes.CookieConfig{})

	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadGateway)
	}
}
