package middleware_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/middleware"

	"github.com/gin-gonic/gin"
)

type adminAuthFakeQueries struct {
	session      sqlc.Session
	sessionErr   error
	sessionToken string

	user    sqlc.User
	userErr error
}

func (f *adminAuthFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	f.sessionToken = token
	return f.session, f.sessionErr
}

func (f *adminAuthFakeQueries) GetUser(ctx context.Context, id int32) (sqlc.User, error) {
	return f.user, f.userErr
}

func TestAdminAuthMissingCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.Admin(nil))
	r.GET("/protected", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestAdminAuthInvalidSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	queries := &adminAuthFakeQueries{sessionErr: errors.New("db error")}

	r := gin.New()
	r.Use(middleware.Admin(queries))
	r.GET("/protected", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
	if queries.sessionToken != auth.HashToken("token") {
		t.Fatalf("expected hashed token passed to GetSession")
	}
}

func TestAdminAuthUserError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	queries := &adminAuthFakeQueries{
		session: sqlc.Session{UserID: 1},
		userErr: errors.New("db error"),
	}

	r := gin.New()
	r.Use(middleware.Admin(queries))
	r.GET("/protected", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp["error"] != "Admin access required" {
		t.Fatalf("expected error message 'Admin access required', got %q", resp["error"])
	}

	if queries.sessionToken != auth.HashToken("token") {
		t.Fatalf("expected hashed token passed to GetSession")
	}
}

func TestAdminAuthNonAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	queries := &adminAuthFakeQueries{
		session: sqlc.Session{UserID: 1},
		user:    sqlc.User{ID: 1},
	}

	r := gin.New()
	r.Use(middleware.Admin(queries))
	r.GET("/protected", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", w.Code)
	}
	if queries.sessionToken != auth.HashToken("token") {
		t.Fatalf("expected hashed token passed to GetSession")
	}
}

func TestAdminAuthSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	queries := &adminAuthFakeQueries{
		session: sqlc.Session{UserID: 1},
		user:    sqlc.User{ID: 1, IsAdmin: true},
	}

	r := gin.New()
	r.Use(middleware.Admin(queries))
	var executed bool
	r.GET("/protected", func(c *gin.Context) {
		executed = true
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "token"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if !executed {
		t.Fatalf("expected handler to execute")
	}
	if queries.sessionToken != auth.HashToken("token") {
		t.Fatalf("expected hashed token passed to GetSession")
	}
}
