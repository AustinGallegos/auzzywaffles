package routes

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type sessionStatusQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetUser(ctx context.Context, id int32) (sqlc.User, error)
}

func SessionStatus(c *gin.Context, queries sessionStatusQuerier) {
	token, err := c.Cookie("session_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No session"})
		return
	}

	ctx := c.Request.Context()
	session, err := queries.GetSession(ctx, auth.HashToken(token))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
			return
		}
		log.Printf("route=session_status path=%s op=get_session err=%v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch session"})
		return
	}

	user, err := queries.GetUser(ctx, session.UserID)
	if err != nil {
		log.Printf("route=session_status path=%s op=get_user err=%v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"username": user.Username,
		"balance":  user.Balance,
		"isAdmin":  user.IsAdmin,
	})
}
