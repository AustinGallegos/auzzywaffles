package middleware_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/middleware"

	"github.com/gin-gonic/gin"
)

type csrfFakeQueries struct {
	session sqlc.Session
	err     error
}

func (f *csrfFakeQueries) GetSession(ctx context.Context, token string) (sqlc.Session, error) {
	return f.session, f.err
}

func TestCSRFSucceed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	q := &csrfFakeQueries{session: sqlc.Session{CsrfToken: auth.HashToken("token")}}
	r := gin.New()
	r.Use(middleware.CSRF(q))
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "sess"})
	req.Header.Set("X-CSRF-Token", "token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestCSRFNoSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	q := &csrfFakeQueries{}
	r := gin.New()
	r.Use(middleware.CSRF(q))
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-CSRF-Token", "token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
}

func TestCSRFMissingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	q := &csrfFakeQueries{session: sqlc.Session{CsrfToken: auth.HashToken("token")}}
	r := gin.New()
	r.Use(middleware.CSRF(q))
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "sess"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", w.Code)
	}
}

func TestCSRFMismatch(t *testing.T) {
	gin.SetMode(gin.TestMode)
	q := &csrfFakeQueries{session: sqlc.Session{CsrfToken: auth.HashToken("token")}}
	r := gin.New()
	r.Use(middleware.CSRF(q))
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "sess"})
	req.Header.Set("X-CSRF-Token", "wrong")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", w.Code)
	}
}

func TestCSRFQueryError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	q := &csrfFakeQueries{err: fmt.Errorf("db error")}
	r := gin.New()
	r.Use(middleware.CSRF(q))
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: "sess"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", w.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp["error"] != "Invalid session" {
		t.Fatalf("expected 'Invalid session', got %q", resp["error"])
	}
}
