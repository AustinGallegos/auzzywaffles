package routes

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

const (
	rewardFirstAmount    int64 = 1000
	rewardFollowupAmount int64 = 250
	rewardCooldown             = 15 * time.Minute
	rewardOfflineError         = "Rewards are only available while stream is live"
	rewardCooldownError        = "Reward is on cooldown"
)

type rewardQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	LatestRewardTransactionTime(ctx context.Context, userID int32) (time.Time, error)
	AddUserBalance(ctx context.Context, arg sqlc.AddUserBalanceParams) (sqlc.User, error)
	CreateTransaction(ctx context.Context, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error)
}

type rewardStatusQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	LatestRewardTransactionTime(ctx context.Context, userID int32) (time.Time, error)
}

func Reward(c *gin.Context, queries rewardQuerier, liveChecker rewardLiveChecker) {
	token, err := c.Cookie("session_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	ctx := c.Request.Context()
	session, err := queries.GetSession(ctx, auth.HashToken(token))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	liveState := getRewardLiveState(ctx, liveChecker)
	if !liveState.IsLive {
		c.JSON(http.StatusForbidden, gin.H{"error": rewardOfflineError})
		return
	}

	latestRewardAt, hasReward, err := latestRewardTime(ctx, queries, session.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check rewards"})
		return
	}

	now := time.Now()
	if hasReward {
		next := latestRewardAt.Add(rewardCooldown)
		if next.After(now) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":      rewardCooldownError,
				"next":       next.Format(time.RFC3339),
				"isLive":     true,
				"canClaim":   false,
				"nextAmount": nextClaimAmount(latestRewardAt, liveState.StreamStartedAt),
			})
			return
		}
	}

	amount := nextClaimAmount(latestRewardAt, liveState.StreamStartedAt)
	user, err := queries.AddUserBalance(ctx, sqlc.AddUserBalanceParams{ID: session.UserID, Balance: amount})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update balance"})
		return
	}

	if _, err := queries.CreateTransaction(ctx, sqlc.CreateTransactionParams{UserID: session.UserID, Amount: amount, Type: TransactionTypeAdReward}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record transaction"})
		return
	}

	next := now.Add(rewardCooldown).Format(time.RFC3339)
	resp := gin.H{
		"balance":    user.Balance,
		"awarded":    amount,
		"next":       next,
		"nextAmount": rewardFollowupAmount,
		"isLive":     true,
		"canClaim":   false,
	}
	c.JSON(http.StatusOK, resp)
}

func RewardStatus(c *gin.Context, queries rewardStatusQuerier, liveChecker rewardLiveChecker) {
	token, err := c.Cookie("session_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	ctx := c.Request.Context()
	session, err := queries.GetSession(ctx, auth.HashToken(token))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	liveState := getRewardLiveState(ctx, liveChecker)
	latestRewardAt, hasReward, err := latestRewardTime(ctx, queries, session.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check rewards"})
		return
	}

	nextAmount := nextClaimAmount(latestRewardAt, liveState.StreamStartedAt)
	resp := gin.H{
		"isLive":     liveState.IsLive,
		"canClaim":   false,
		"nextAmount": nextAmount,
	}

	if !liveState.IsLive {
		c.JSON(http.StatusOK, resp)
		return
	}

	now := time.Now()
	if hasReward {
		next := latestRewardAt.Add(rewardCooldown)
		if next.After(now) {
			resp["next"] = next.Format(time.RFC3339)
			c.JSON(http.StatusOK, resp)
			return
		}
	}

	resp["canClaim"] = true
	c.JSON(http.StatusOK, resp)
}

func getRewardLiveState(ctx context.Context, liveChecker rewardLiveChecker) RewardLiveState {
	if liveChecker == nil {
		return RewardLiveState{}
	}
	liveState, err := liveChecker.LiveState(ctx)
	if err != nil {
		log.Printf("reward live check failed: %v", err)
		return RewardLiveState{}
	}
	return liveState
}

func latestRewardTime(ctx context.Context, queries interface {
	LatestRewardTransactionTime(ctx context.Context, userID int32) (time.Time, error)
}, userID int32) (time.Time, bool, error) {
	latestRewardAt, err := queries.LatestRewardTransactionTime(ctx, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return time.Time{}, false, nil
		}
		return time.Time{}, false, err
	}
	return latestRewardAt, true, nil
}

func nextClaimAmount(latestRewardAt, streamStartedAt time.Time) int64 {
	if streamStartedAt.IsZero() {
		return rewardFollowupAmount
	}
	if latestRewardAt.IsZero() || latestRewardAt.Before(streamStartedAt) {
		return rewardFirstAmount
	}
	return rewardFollowupAmount
}
