package routes_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

type logoutFakeQueries struct {
	token     string
	deleteErr error
}

func (f *logoutFakeQueries) DeleteSession(ctx context.Context, token string) error {
	f.token = token
	return f.deleteErr
}

func TestLogoutNoSession(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &logoutFakeQueries{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/logout", nil)

	routes.Logout(c, queries, routes.CookieConfig{})

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "No session" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
}

func TestLogoutDeleteSessionError(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &logoutFakeQueries{deleteErr: errors.New("db error")}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/logout", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	routes.Logout(c, queries, routes.CookieConfig{})

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	if queries.token != auth.HashToken("token") {
		t.Fatalf("expected hashed token passed to DeleteSession")
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["error"] != "Failed to delete session" {
		t.Fatalf("unexpected error message: %v", resp["error"])
	}
}

func TestLogoutSuccess(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	queries := &logoutFakeQueries{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/logout", nil)
	c.Request.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})

	routes.Logout(c, queries, routes.CookieConfig{})

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if queries.token != auth.HashToken("token") {
		t.Fatalf("expected hashed token passed to DeleteSession")
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["message"] != "Logged out" {
		t.Fatalf("unexpected message: %v", resp["message"])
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
	if sessionCookie == nil || sessionCookie.Value != "" || sessionCookie.MaxAge >= 0 {
		t.Fatalf("expected expired session_token cookie")
	}
	if csrfCookie == nil || csrfCookie.Value != "" || csrfCookie.MaxAge >= 0 {
		t.Fatalf("expected expired csrf_token cookie")
	}
}
