package routes_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

func isDefaultSameSite(mode http.SameSite) bool {
	if mode == http.SameSiteDefaultMode {
		return true
	}
	return mode == 0
}

type fakeSessionQueries struct {
	lastParams sqlc.CreateSessionParams
	called     bool
	err        error
}

func (f *fakeSessionQueries) CreateSession(ctx context.Context, arg sqlc.CreateSessionParams) (sqlc.Session, error) {
	f.called = true
	f.lastParams = arg
	return sqlc.Session{UserID: arg.UserID, Token: arg.Token, CsrfToken: arg.CsrfToken}, f.err
}

func TestCreateSessionAndCookies(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name    string
		queries *fakeSessionQueries
		wantErr bool
		cfg     routes.CookieConfig
	}{
		{name: "success insecure", queries: &fakeSessionQueries{}, cfg: routes.CookieConfig{}},
		{name: "success secure", queries: &fakeSessionQueries{}, cfg: routes.CookieConfig{Secure: true}},
		{name: "db error", queries: &fakeSessionQueries{err: fmt.Errorf("db error")}, wantErr: true, cfg: routes.CookieConfig{Secure: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			err := routes.CreateSessionAndCookies(context.Background(), c, 42, tt.queries, tt.cfg)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if len(w.Result().Cookies()) != 0 {
					t.Fatalf("expected no cookies on error")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !tt.queries.called {
				t.Fatalf("CreateSession not called")
			}
			if tt.queries.lastParams.UserID != 42 {
				t.Fatalf("unexpected user id: %d", tt.queries.lastParams.UserID)
			}

			cookies := w.Result().Cookies()
			var sessionCookie, csrfCookie *http.Cookie
			for _, cookie := range cookies {
				if cookie.Name == "session_token" {
					sessionCookie = cookie
				}
				if cookie.Name == "csrf_token" {
					csrfCookie = cookie
				}
			}

			if sessionCookie == nil || sessionCookie.Value == "" {
				t.Fatalf("session cookie not set")
			}
			if csrfCookie == nil || csrfCookie.Value == "" {
				t.Fatalf("csrf cookie not set")
			}

			if len(sessionCookie.Value) != 64 || len(csrfCookie.Value) != 64 {
				t.Fatalf("unexpected token length")
			}

			if !sessionCookie.HttpOnly {
				t.Fatalf("session cookie should be HttpOnly")
			}
			if csrfCookie.HttpOnly {
				t.Fatalf("csrf cookie should not be HttpOnly")
			}

			if sessionCookie.Secure != tt.cfg.Secure {
				t.Fatalf("unexpected session cookie secure flag: got %v want %v", sessionCookie.Secure, tt.cfg.Secure)
			}
			if csrfCookie.Secure != tt.cfg.Secure {
				t.Fatalf("unexpected csrf cookie secure flag: got %v want %v", csrfCookie.Secure, tt.cfg.Secure)
			}
			if tt.cfg.Secure {
				if sessionCookie.SameSite != http.SameSiteNoneMode {
					t.Fatalf("expected secure session cookie to be SameSite=None, got %v", sessionCookie.SameSite)
				}
				if csrfCookie.SameSite != http.SameSiteNoneMode {
					t.Fatalf("expected secure csrf cookie to be SameSite=None, got %v", csrfCookie.SameSite)
				}
			} else {
				if !isDefaultSameSite(sessionCookie.SameSite) {
					t.Fatalf("expected insecure session cookie to use default SameSite, got %v", sessionCookie.SameSite)
				}
				if !isDefaultSameSite(csrfCookie.SameSite) {
					t.Fatalf("expected insecure csrf cookie to use default SameSite, got %v", csrfCookie.SameSite)
				}
			}

			if auth.HashToken(sessionCookie.Value) != tt.queries.lastParams.Token {
				t.Fatalf("session token not hashed correctly")
			}
			if auth.HashToken(csrfCookie.Value) != tt.queries.lastParams.CsrfToken {
				t.Fatalf("csrf token not hashed correctly")
			}
		})
	}
}
