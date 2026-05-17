package routes

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type CookieConfig struct {
	Secure bool
	Domain string
}

func writeCookie(c *gin.Context, name, value string, maxAge int, httpOnly bool, cfg CookieConfig) {
	cookie := &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		Domain:   cfg.Domain,
		MaxAge:   maxAge,
		HttpOnly: httpOnly,
		Secure:   cfg.Secure,
		SameSite: http.SameSiteDefaultMode,
	}
	if cfg.Secure {
		cookie.SameSite = http.SameSiteNoneMode
	}
	if maxAge < 0 {
		cookie.Expires = time.Unix(0, 0)
	}
	http.SetCookie(c.Writer, cookie)
}

type sessionCreator interface {
	CreateSession(ctx context.Context, arg sqlc.CreateSessionParams) (sqlc.Session, error)
}

func CreateSessionAndCookies(ctx context.Context, c *gin.Context, userID int32, queries sessionCreator, cookieCfg CookieConfig) error {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return err
	}
	token := hex.EncodeToString(tokenBytes)

	csrfBytes := make([]byte, 32)
	if _, err := rand.Read(csrfBytes); err != nil {
		return err
	}
	csrfToken := hex.EncodeToString(csrfBytes)

	hashed := auth.HashToken(token)
	csrfHashed := auth.HashToken(csrfToken)

	if _, err := queries.CreateSession(ctx, sqlc.CreateSessionParams{
		UserID:    userID,
		Token:     hashed,
		CsrfToken: csrfHashed,
	}); err != nil {
		return err
	}

	const sevenDays = 7 * 24 * 60 * 60 // 604800 seconds
	writeCookie(c, "session_token", token, sevenDays, true, cookieCfg)
	writeCookie(c, "csrf_token", csrfToken, sevenDays, false, cookieCfg)

	return nil
}
