package routes

import (
	"context"
	"log"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type topBalancesQuerier interface {
	ListTopBalances(ctx context.Context, arg sqlc.ListTopBalancesParams) ([]sqlc.ListTopBalancesRow, error)
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetUserRank(ctx context.Context, id int32) (int64, error)
	GetUser(ctx context.Context, id int32) (sqlc.User, error)
}

type topBalance struct {
	Username string `json:"username"`
	Balance  int64  `json:"balance"`
}

func TopBalances(c *gin.Context, queries topBalancesQuerier) {
	ctx := c.Request.Context()
	pagination, ok := parsePagination(c)
	if !ok {
		return
	}

	limit := pagination.limit
	leaders, err := queries.ListTopBalances(ctx, sqlc.ListTopBalancesParams{
		Limit:  limit + 1,
		Offset: pagination.offset,
	})
	if err != nil {
		log.Printf("route=top_balances path=%s op=list_top_balances err=%v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch leaderboard"})
		return
	}

	hasMore := false
	if len(leaders) > int(limit) {
		hasMore = true
		leaders = leaders[:limit]
	}

	out := make([]topBalance, len(leaders))
	for i, l := range leaders {
		out[i] = topBalance{Username: l.Username, Balance: l.Balance}
	}

	resp := gin.H{"leaders": out, "hasMore": hasMore}

	if token, err := c.Cookie("session_token"); err == nil {
		session, err := queries.GetSession(ctx, auth.HashToken(token))
		if err != nil {
			log.Printf("route=top_balances path=%s op=get_session_optional err=%v", c.Request.URL.Path, err)
		} else if rank, err := queries.GetUserRank(ctx, session.UserID); err != nil {
			log.Printf("route=top_balances path=%s op=get_user_rank_optional err=%v", c.Request.URL.Path, err)
		} else if user, err := queries.GetUser(ctx, session.UserID); err != nil {
			log.Printf("route=top_balances path=%s op=get_user_optional err=%v", c.Request.URL.Path, err)
		} else {
			resp["yourRank"] = rank
			resp["yourBalance"] = user.Balance
		}
	}

	c.JSON(http.StatusOK, resp)
}
