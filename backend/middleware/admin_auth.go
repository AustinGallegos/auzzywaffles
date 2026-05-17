package middleware

import (
	"context"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type adminAuthQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetUser(ctx context.Context, id int32) (sqlc.User, error)
}

func Admin(queries adminAuthQuerier) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("session_token")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid cookie"})
			return
		}

		ctx := c.Request.Context()
		session, err := queries.GetSession(ctx, auth.HashToken(token))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
			return
		}

		user, err := queries.GetUser(ctx, session.UserID)
		if err != nil || !user.IsAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}

		c.Next()
	}
}
