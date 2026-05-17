package routes

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"net/http"
	"strings"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

type songRequestPayload struct {
	SpotifyTrackID string   `json:"spotifyTrackId"`
	Name           string   `json:"name"`
	Artists        []string `json:"artists"`
	AlbumName      string   `json:"albumName"`
	ImageURL       *string  `json:"imageUrl"`
	ExternalURL    string   `json:"externalUrl"`
	Quantity       int64    `json:"quantity"`
}

const songRequestCost int64 = 50

type songRequestStore interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	SongAlreadyPlayed(ctx context.Context, spotifyTrackID string) (bool, error)
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	DebitUserBalanceIfSufficientTx(ctx context.Context, tx *sql.Tx, arg sqlc.DebitUserBalanceIfSufficientParams) (sqlc.User, error)
	CreateTransactionTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateTransactionParams) (sqlc.Transaction, error)
	CreateSongRequestTx(ctx context.Context, tx *sql.Tx, arg dbpkg.SongRequestParams) error
}

func SubmitSongRequest(c *gin.Context, store songRequestStore) {
	var payload songRequestPayload
	if !bindJSON(c, &payload) {
		return
	}

	payload.SpotifyTrackID = strings.TrimSpace(payload.SpotifyTrackID)
	payload.Name = strings.TrimSpace(payload.Name)
	payload.AlbumName = strings.TrimSpace(payload.AlbumName)
	payload.ExternalURL = strings.TrimSpace(payload.ExternalURL)

	artists := make([]string, 0, len(payload.Artists))
	for _, artist := range payload.Artists {
		name := strings.TrimSpace(artist)
		if name != "" {
			artists = append(artists, name)
		}
	}

	if payload.SpotifyTrackID == "" || payload.Name == "" || len(artists) == 0 || payload.ExternalURL == "" {
		respondError(c, http.StatusBadRequest, "Missing required song request fields")
		return
	}
	if payload.Quantity <= 0 {
		respondError(c, http.StatusBadRequest, "Quantity must be a positive whole number")
		return
	}
	if payload.Quantity > math.MaxInt64/songRequestCost {
		respondError(c, http.StatusBadRequest, "Quantity is too large")
		return
	}

	totalCost := payload.Quantity * songRequestCost

	token, err := c.Cookie("session_token")
	if err != nil {
		respondError(c, http.StatusUnauthorized, "Invalid session")
		return
	}

	session, err := store.GetSession(c.Request.Context(), auth.HashToken(token))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondError(c, http.StatusUnauthorized, "Invalid session")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to fetch session")
		return
	}

	alreadyPlayed, err := store.SongAlreadyPlayed(c.Request.Context(), payload.SpotifyTrackID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to validate song request")
		return
	}
	if alreadyPlayed {
		respondError(c, http.StatusBadRequest, "Track has already been played")
		return
	}

	imageURL := ""
	if payload.ImageURL != nil {
		imageURL = strings.TrimSpace(*payload.ImageURL)
	}

	tx, err := store.BeginTx(c.Request.Context(), nil)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to start transaction")
		return
	}
	if tx != nil {
		defer tx.Rollback()
	}

	updatedUser, err := store.DebitUserBalanceIfSufficientTx(c.Request.Context(), tx, sqlc.DebitUserBalanceIfSufficientParams{
		ID:      session.UserID,
		Balance: totalCost,
	})
	if err != nil {
		if errors.Is(err, dbpkg.ErrInsufficientFunds) {
			respondError(c, http.StatusBadRequest, "Insufficient balance")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to update balance")
		}
		return
	}

	if _, err := store.CreateTransactionTx(c.Request.Context(), tx, sqlc.CreateTransactionParams{
		UserID: session.UserID,
		Amount: -totalCost,
		Type:   TransactionTypeSongRequest,
	}); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to record transaction")
		return
	}

	for i := int64(0); i < payload.Quantity; i += 1 {
		if err := store.CreateSongRequestTx(c.Request.Context(), tx, dbpkg.SongRequestParams{
			UserID:         session.UserID,
			SpotifyTrackID: payload.SpotifyTrackID,
			TrackName:      payload.Name,
			ArtistNames:    strings.Join(artists, ", "),
			AlbumName:      payload.AlbumName,
			ImageURL:       imageURL,
			ExternalURL:    payload.ExternalURL,
		}); err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to submit song request")
			return
		}
	}

	if tx != nil {
		if err := tx.Commit(); err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to finalize song request")
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Song request submitted",
		"balance": updatedUser.Balance,
	})
}
