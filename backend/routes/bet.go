package routes

import (
	"context"
	"database/sql"
	"errors"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type BetRequest struct {
	Side   string `json:"side" binding:"required"`
	Amount int64  `json:"amount"`
}

type betStore interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetEvent(ctx context.Context, id int32) (sqlc.Event, error)
	GetActiveEvent(ctx context.Context) (sqlc.Event, error)
	ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error)
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	DebitUserBalanceIfSufficientTx(ctx context.Context, tx *sql.Tx, arg sqlc.DebitUserBalanceIfSufficientParams) (sqlc.User, error)
	CreateBetTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateBetParams) (sqlc.Bet, error)
	AddActiveEventPoolTx(ctx context.Context, tx *sql.Tx, arg sqlc.AddActiveEventPoolParams) (sqlc.ActiveEventPool, error)
	CreateTransactionTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error)
}

func PlaceBet(c *gin.Context, store betStore) {
	var bet BetRequest
	if err := c.ShouldBindJSON(&bet); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid bet format"})
		return
	}

	if bet.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Amount must be positive"})
		return
	}

	token, err := c.Cookie("session_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	ctx := c.Request.Context()
	eventIDParam := c.Query("eventId")

	session, err := store.GetSession(ctx, auth.HashToken(token))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch session"})
		}
		return
	}

	var event sqlc.Event
	if eventIDParam != "" {
		eventID, parseErr := strconv.ParseInt(eventIDParam, 10, 32)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
			return
		}

		event, err = store.GetEvent(ctx, int32(eventID))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Event not found"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch event"})
			}
			return
		}

		now := time.Now()
		if event.StartTime.After(now) || !event.EndTime.After(now) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Event is no longer active"})
			return
		}
	} else {
		event, err = store.GetActiveEvent(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Can't place bet while there's no active event"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch active event"})
			}
			return
		}
	}

	tx, err := store.BeginTx(ctx, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start transaction"})
		return
	}
	if tx != nil {
		defer tx.Rollback()
	}

	if _, err = store.DebitUserBalanceIfSufficientTx(ctx, tx, sqlc.DebitUserBalanceIfSufficientParams{
		ID:      session.UserID,
		Balance: bet.Amount,
	}); err != nil {
		if errors.Is(err, dbpkg.ErrInsufficientFunds) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient balance"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update balance"})
		}
		return
	}

	betRow, err := store.CreateBetTx(ctx, tx, sqlc.CreateBetParams{
		UserID:  session.UserID,
		EventID: event.ID,
		Side:    bet.Side,
		Amount:  bet.Amount,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record bet"})
		return
	}

	if _, err = store.AddActiveEventPoolTx(ctx, tx, sqlc.AddActiveEventPoolParams{
		EventID: event.ID,
		Side:    bet.Side,
		Bucket:  int32(rand.Intn(100)),
		Amount:  bet.Amount,
	}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid side"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update totals"})
		}
		return
	}

	if _, err = store.CreateTransactionTx(ctx, tx, sqlc.CreateTransactionParams{
		UserID:  session.UserID,
		Amount:  -bet.Amount,
		Type:    TransactionTypeBet,
		EventID: sql.NullInt32{Int32: event.ID, Valid: true},
		BetID:   sql.NullInt32{Int32: betRow.ID, Valid: true},
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record transaction"})
		return
	}

	if tx != nil {
		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to finalize bet"})
			return
		}
	}

	var totalA any
	var totalB any
	totals, err := store.ListActiveEventPoolTotals(ctx, event.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch totals"})
		return
	}

	if len(totals) > 0 {
		totalA = totals[0].Amount
	}
	if len(totals) > 1 {
		totalB = totals[1].Amount
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Bet placed successfully",
		"side":    bet.Side,
		"amount":  bet.Amount,
		"totalA":  totalA,
		"totalB":  totalB,
	})
}
