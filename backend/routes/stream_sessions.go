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

type streamSessionAdminStore interface {
	GetActiveStreamSession(ctx context.Context) (sqlc.StreamSession, error)
	CreateStreamSession(ctx context.Context) (sqlc.StreamSession, error)
	EndActiveStreamSessionAndRecordWinners(ctx context.Context) (sqlc.StreamSession, int, error)
}

func AdminStartStreamSession(c *gin.Context, store streamSessionAdminStore) {
	ctx := c.Request.Context()

	if _, err := store.GetActiveStreamSession(ctx); err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "stream session already active"})
		return
	} else if !errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check active stream session"})
		return
	}

	if _, err := store.CreateStreamSession(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start stream session"})
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

func AdminEndStreamSession(c *gin.Context, store streamSessionAdminStore) {
	ctx := c.Request.Context()

	if _, _, err := store.EndActiveStreamSessionAndRecordWinners(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no active stream session"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to end stream session"})
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

type streamStandingsQuerier interface {
	GetActiveStreamSession(ctx context.Context) (sqlc.StreamSession, error)
	GetLatestEndedStreamSession(ctx context.Context) (sqlc.StreamSession, error)
	ListStreamSessionLeaders(ctx context.Context, arg sqlc.ListStreamSessionLeadersParams) ([]sqlc.ListStreamSessionLeadersRow, error)
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetUserStreamSessionRank(ctx context.Context, arg sqlc.GetUserStreamSessionRankParams) (int64, error)
	GetUserStreamSessionProfit(ctx context.Context, arg sqlc.GetUserStreamSessionProfitParams) (int64, error)
}

type streamStandingsLeader struct {
	Username string `json:"username"`
	Profit   int64  `json:"profit"`
}

func StreamStandings(c *gin.Context, q streamStandingsQuerier) {
	ctx := c.Request.Context()

	mode := "prior"
	title := "Previous Standings"
	subtitle := "From Previous Stream"

	streamSession, err := q.GetActiveStreamSession(ctx)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("route=stream_standings path=%s op=get_active_stream_session err=%v", c.Request.URL.Path, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch stream standings"})
			return
		}

		streamSession, err = q.GetLatestEndedStreamSession(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusOK, gin.H{
					"mode":     mode,
					"title":    title,
					"subtitle": subtitle,
					"leaders":  []streamStandingsLeader{},
				})
				return
			}
			log.Printf("route=stream_standings path=%s op=get_latest_ended_stream_session err=%v", c.Request.URL.Path, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch stream standings"})
			return
		}
	} else {
		mode = "current"
		title = "Current Standings"
		subtitle = "For Active Stream"
	}

	leaders, err := q.ListStreamSessionLeaders(ctx, sqlc.ListStreamSessionLeadersParams{
		ID:     streamSession.ID,
		Limit:  9,
		Offset: 0,
	})
	if err != nil {
		log.Printf("route=stream_standings path=%s op=list_stream_session_leaders err=%v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch stream standings"})
		return
	}

	out := make([]streamStandingsLeader, len(leaders))
	for i, l := range leaders {
		out[i] = streamStandingsLeader{Username: l.Username, Profit: l.Profit}
	}

	resp := gin.H{
		"mode":     mode,
		"title":    title,
		"subtitle": subtitle,
		"leaders":  out,
	}

	if token, err := c.Cookie("session_token"); err == nil {
		session, err := q.GetSession(ctx, auth.HashToken(token))
		if err != nil {
			log.Printf("route=stream_standings path=%s op=get_session_optional err=%v", c.Request.URL.Path, err)
		} else if rank, err := q.GetUserStreamSessionRank(ctx, sqlc.GetUserStreamSessionRankParams{ID: streamSession.ID, UserID: session.UserID}); err != nil {
			log.Printf("route=stream_standings path=%s op=get_user_stream_session_rank_optional err=%v", c.Request.URL.Path, err)
		} else if profit, err := q.GetUserStreamSessionProfit(ctx, sqlc.GetUserStreamSessionProfitParams{ID: streamSession.ID, UserID: session.UserID}); err != nil {
			log.Printf("route=stream_standings path=%s op=get_user_stream_session_profit_optional err=%v", c.Request.URL.Path, err)
		} else {
			resp["yourRank"] = rank
			resp["yourProfit"] = profit
		}
	}

	c.JSON(http.StatusOK, resp)
}
