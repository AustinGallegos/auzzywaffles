package routes

import (
	"context"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/auth"

	"github.com/gin-gonic/gin"
)

type logoutQuerier interface {
	DeleteSession(ctx context.Context, token string) error
}

func Logout(c *gin.Context, queries logoutQuerier, cookieCfg CookieConfig) {
	token, err := c.Cookie("session_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No session"})
		return
	}

	ctx := c.Request.Context()
	if err := queries.DeleteSession(ctx, auth.HashToken(token)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete session"})
		return
	}

	writeCookie(c, "session_token", "", -1, true, cookieCfg)
	writeCookie(c, "csrf_token", "", -1, false, cookieCfg)
	c.JSON(http.StatusOK, gin.H{"message": "Logged out"})
}
