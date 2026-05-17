package routes

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	dbpkg "github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"

	"github.com/gin-gonic/gin"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

const initialPoolSeedAmount int64 = 1000
const minEventDurationMinutes = 1
const maxEventDurationMinutes = 240

type validationError struct {
	msg string
}

func (e *validationError) Error() string {
	return e.msg
}

func newValidationError(msg string) error {
	return &validationError{msg: msg}
}

func normalizeHexColor(value, fallback string) (string, bool) {
	if value == "" {
		return fallback, true
	}
	if !hexColorPattern.MatchString(value) {
		return "", false
	}
	return strings.ToLower(value), true
}

//go:embed admin_panel.html
var adminPanelHTML string

//go:embed admin_panel.js
var adminPanelJS string

func AdminPanel(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, adminPanelHTML)
}

func AdminPanelJS(c *gin.Context) {
	c.Header("Content-Type", "application/javascript; charset=utf-8")
	c.String(http.StatusOK, adminPanelJS)
}

type adminRandomSongRequestStore interface {
	GetRandomSongRequest(ctx context.Context) (sqlc.GetRandomSongRequestRow, error)
}

func AdminRandomSongRequest(c *gin.Context, store adminRandomSongRequestStore) {
	row, err := store.GetRandomSongRequest(c.Request.Context())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "No song requests available"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load random song request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"trackName":  row.TrackName,
		"artistName": row.ArtistNames,
		"albumName":  row.AlbumName,
		"userName":   row.Username,
	})
}

type adminCreateStore interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	GetActiveStreamSession(ctx context.Context) (sqlc.StreamSession, error)
	HasActiveEvent(ctx context.Context) (bool, error)
	ListFinishedEventsNoWinner(ctx context.Context) ([]sqlc.ListFinishedEventsNoWinnerRow, error)
	CreateEventTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateEventParams) (sqlc.Event, error)
	CreateActiveEventPoolTx(ctx context.Context, tx *sql.Tx, arg sqlc.CreateActiveEventPoolParams) (sqlc.ActiveEventPool, error)
}

func AdminCreateEvent(c *gin.Context, store adminCreateStore) {
	event := Event{
		Name:            c.PostForm("name"),
		Description:     c.PostForm("description"),
		DurationMinutes: c.PostForm("duration_minutes"),
		SideA:           c.PostForm("sideA"),
		SideB:           c.PostForm("sideB"),
		SideAColor:      c.PostForm("sideAColor"),
		SideBColor:      c.PostForm("sideBColor"),
	}

	if event.Name == "" ||
		event.DurationMinutes == "" ||
		event.SideA == "" || event.SideB == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		return
	}

	if err := createEventInternal(c.Request.Context(), store, event); err != nil {
		var vErr *validationError
		if errors.As(err, &vErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": vErr.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

func createEventInternal(
	ctx context.Context,
	store adminCreateStore,
	event Event,
) error {
	durationMinutes, err := strconv.Atoi(event.DurationMinutes)
	if err != nil {
		return newValidationError("invalid duration minutes")
	}
	if durationMinutes < minEventDurationMinutes || durationMinutes > maxEventDurationMinutes {
		return newValidationError("duration minutes must be between 1 and 240")
	}
	if _, err := store.GetActiveStreamSession(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return newValidationError("cannot create event without an active stream session")
		}
		return err
	}
	hasActiveEvent, err := store.HasActiveEvent(ctx)
	if err != nil {
		return err
	}
	if hasActiveEvent {
		return newValidationError("cannot create event while another active event exists")
	}
	finishedUnpaidEvents, err := store.ListFinishedEventsNoWinner(ctx)
	if err != nil {
		return err
	}
	if len(finishedUnpaidEvents) > 0 {
		return newValidationError("cannot create event until previous event is paid out")
	}

	sideAColor, ok := normalizeHexColor(event.SideAColor, defaultSideAColor)
	if !ok {
		return newValidationError("invalid sideA color")
	}

	sideBColor, ok := normalizeHexColor(event.SideBColor, defaultSideBColor)
	if !ok {
		return newValidationError("invalid sideB color")
	}

	tx, err := store.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	startTime := time.Now().UTC()
	endTime := startTime.Add(time.Duration(durationMinutes) * time.Minute)

	dbEvent, err := store.CreateEventTx(ctx, tx, sqlc.CreateEventParams{
		Name:        event.Name,
		Description: sql.NullString{String: event.Description, Valid: event.Description != ""},
		StartTime:   startTime,
		EndTime:     endTime,
		Winner:      sql.NullString{},
		SideA:       event.SideA,
		SideB:       event.SideB,
		SideAColor:  sideAColor,
		SideBColor:  sideBColor,
	})
	if err != nil {
		return err
	}

	for i := 0; i < 100; i++ {
		amount := int64(0)
		if i == 0 {
			amount = initialPoolSeedAmount
		}
		if _, err := store.CreateActiveEventPoolTx(ctx, tx, sqlc.CreateActiveEventPoolParams{
			EventID: dbEvent.ID,
			Side:    event.SideA,
			Bucket:  int32(i),
			Amount:  amount,
		}); err != nil {
			return err
		}
	}

	for i := 0; i < 100; i++ {
		amount := int64(0)
		if i == 0 {
			amount = initialPoolSeedAmount
		}
		if _, err := store.CreateActiveEventPoolTx(ctx, tx, sqlc.CreateActiveEventPoolParams{
			EventID: dbEvent.ID,
			Side:    event.SideB,
			Bucket:  int32(i),
			Amount:  amount,
		}); err != nil {
			return err
		}
	}

	return tx.Commit()
}

type adminPayoutStore interface {
	ListFinishedEventsNoWinner(ctx context.Context) ([]sqlc.ListFinishedEventsNoWinnerRow, error)
	PayoutEvent(ctx context.Context, eventID int32, winner string) error
}

type adminEndSoonStore interface {
	SetActiveEventEndTimeSoon(ctx context.Context) (int32, error)
}

type adminEndNowStore interface {
	EndActiveEventNow(ctx context.Context) (int32, error)
}

type adminAddTimeStore interface {
	AddThirtySecondsToActiveEventEndTime(ctx context.Context) (int32, error)
}

func AdminPayoutEvent(c *gin.Context, store adminPayoutStore) {
	winner := c.PostForm("winner")

	if winner == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		return
	}

	finishedEvents, err := store.ListFinishedEventsNoWinner(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch pending payout event"})
		return
	}
	if len(finishedEvents) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no event pending payout"})
		return
	}

	err = payoutEventInternal(
		c.Request.Context(),
		store,
		finishedEvents[0].ID,
		winner,
	)

	if err != nil {
		if errors.Is(err, dbpkg.ErrInvalidWinnerSide) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid winner side"})
		} else if errors.Is(err, dbpkg.ErrEventAlreadyPaidOut) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "event already paid out"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to payout event"})
		}
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

func AdminEndActiveEventSoon(c *gin.Context, store adminEndSoonStore) {
	if _, err := store.SetActiveEventEndTimeSoon(c.Request.Context()); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no active event"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update active event end time"})
		}
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

func AdminEndActiveEventNow(c *gin.Context, store adminEndNowStore) {
	if _, err := store.EndActiveEventNow(c.Request.Context()); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no active event"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to end active event"})
		}
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

func AdminAddTimeToActiveEvent(c *gin.Context, store adminAddTimeStore) {
	if _, err := store.AddThirtySecondsToActiveEventEndTime(c.Request.Context()); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no active event"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to extend active event end time"})
		}
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

type Event struct {
	Name            string `json:"name"`
	DurationMinutes string `json:"duration_minutes"`
	SideA           string `json:"sideA"`
	SideB           string `json:"sideB"`
	Description     string `json:"description"`
	SideAColor      string `json:"sideAColor"`
	SideBColor      string `json:"sideBColor"`
}

func payoutEventInternal(
	ctx context.Context,
	store adminPayoutStore,
	eventID int32,
	winner string,
) error {

	if winner == "" {
		return errors.New("missing winner")
	}

	if err := store.PayoutEvent(ctx, eventID, winner); err != nil {
		return err
	}

	return nil
}
