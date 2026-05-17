package routes

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"

	"github.com/gin-gonic/gin"
)

var (
	errFetchBets   = errors.New("failed to fetch bets")
	errFetchTotals = errors.New("failed to fetch totals")
)

type myBetsQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	GetActiveEvent(ctx context.Context) (sqlc.Event, error)
	GetEvent(ctx context.Context, id int32) (sqlc.Event, error)
	GetBetsByUserEvent(ctx context.Context, arg sqlc.GetBetsByUserEventParams) ([]sqlc.Bet, error)
	ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error)
	ListEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListEventPoolTotalsRow, error)
}

func MyBets(c *gin.Context, queries myBetsQuerier, notifier realtime.Subscriber, drain *DrainController) {
	token, err := c.Cookie("session_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}
	ctx := c.Request.Context()

	session, err := queries.GetSession(ctx, auth.HashToken(token))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
			return
		}
		log.Printf("route=my_bets path=%s op=get_session err=%v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch session"})
		return
	}

	var event sqlc.Event
	if idStr := c.Query("eventID"); idStr != "" {
		id, err := strconv.ParseInt(idStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
			return
		}
		event, err = queries.GetEvent(ctx, int32(id))
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				log.Printf("route=my_bets path=%s op=get_event err=%v", c.Request.URL.Path, err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch event"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": "Event not found"})
			return
		}
	} else {
		event, err = queries.GetActiveEvent(ctx)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				log.Printf("route=my_bets path=%s op=get_active_event err=%v", c.Request.URL.Path, err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch event"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": "No active event"})
			return
		}
	}

	type BetWithPayout struct {
		ID     int32  `json:"id"`
		Side   string `json:"side"`
		Amount int64  `json:"amount"`
		Payout int64  `json:"payout"`
	}

	type myBetsResponse struct {
		Bets []BetWithPayout `json:"bets"`
	}

	buildResponse := func(ev sqlc.Event) (myBetsResponse, error) {
		bets, err := queries.GetBetsByUserEvent(ctx, sqlc.GetBetsByUserEventParams{
			UserID:  session.UserID,
			EventID: ev.ID,
		})
		if err != nil {
			log.Printf("route=my_bets path=%s op=get_bets_by_user_event err=%v", c.Request.URL.Path, err)
			return myBetsResponse{}, errFetchBets
		}

		var totals []sqlc.ListEventPoolTotalsRow
		if ev.EndTime.After(time.Now()) {
			atotals, err := queries.ListActiveEventPoolTotals(ctx, ev.ID)
			if err != nil {
				log.Printf("route=my_bets path=%s op=list_active_event_pool_totals err=%v", c.Request.URL.Path, err)
				return myBetsResponse{}, errFetchTotals
			}
			totals = make([]sqlc.ListEventPoolTotalsRow, 0, len(atotals))
			for _, t := range atotals {
				totals = append(totals, sqlc.ListEventPoolTotalsRow(t))
			}
		} else {
			var err error
			totals, err = queries.ListEventPoolTotals(ctx, ev.ID)
			if err != nil {
				log.Printf("route=my_bets path=%s op=list_event_pool_totals err=%v", c.Request.URL.Path, err)
				return myBetsResponse{}, errFetchTotals
			}
			if len(totals) == 0 {
				atotals, err := queries.ListActiveEventPoolTotals(ctx, ev.ID)
				if err != nil {
					log.Printf("route=my_bets path=%s op=list_active_event_pool_totals_fallback err=%v", c.Request.URL.Path, err)
					return myBetsResponse{}, errFetchTotals
				}
				totals = make([]sqlc.ListEventPoolTotalsRow, 0, len(atotals))
				for _, t := range atotals {
					totals = append(totals, sqlc.ListEventPoolTotalsRow(t))
				}
			}
		}

		sideTotals := make(map[string]int64, len(totals))
		var totalPool int64
		for _, t := range totals {
			sideTotals[t.Side] = t.Amount
			totalPool += t.Amount
		}

		resp := make([]BetWithPayout, 0, len(bets))
		for _, b := range bets {
			payout := int64(0)
			if sideTotal, ok := sideTotals[b.Side]; ok && sideTotal > 0 {
				payout = (totalPool*b.Amount + sideTotal - 1) / sideTotal
			}
			resp = append(resp, BetWithPayout{
				ID:     b.ID,
				Side:   b.Side,
				Amount: b.Amount,
				Payout: payout,
			})
		}

		return myBetsResponse{Bets: resp}, nil
	}

	resp, err := buildResponse(event)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errFetchTotals) {
			c.JSON(status, gin.H{"error": errFetchTotals.Error()})
		} else {
			c.JSON(status, gin.H{"error": errFetchBets.Error()})
		}
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.Status(http.StatusInternalServerError)
		return
	}

	send := func(data myBetsResponse) bool {
		if ok := sendSSEEvent(c, flusher, "", data); !ok {
			log.Printf("failed to write my bets response")
			c.Status(http.StatusInternalServerError)
			return false
		}
		return true
	}

	sendShutdown := func() {
		_ = sendSSEEvent(c, flusher, "server_shutdown", gin.H{"reason": "draining"})
	}

	if drain != nil && drain.IsDraining() {
		sendShutdown()
		return
	}
	var drainDone <-chan struct{}
	if drain != nil {
		drainDone = drain.Done()
	}

	if !send(resp) {
		return
	}

	eventEnded := func(ev sqlc.Event) bool {
		return time.Now().After(ev.EndTime) || ev.Winner.Valid
	}

	if eventEnded(event) {
		return
	}

	if notifier == nil {
		<-ctx.Done()
		return
	}

	eventUpdates := notifier.Subscribe(ctx, realtime.EventKey(event.ID))
	userEventUpdates := notifier.Subscribe(ctx, realtime.UserEventKey(session.UserID, event.ID))

	stopTimer := func(t *time.Timer) {
		if t == nil {
			return
		}
		if !t.Stop() {
			select {
			case <-t.C:
			default:
			}
		}
	}

	var (
		timer    *time.Timer
		deadline <-chan time.Time
	)

	updateTimer := func(ev sqlc.Event) {
		if ev.Winner.Valid {
			stopTimer(timer)
			timer = nil
			deadline = nil
			return
		}
		remain := time.Until(ev.EndTime)
		if remain <= 0 {
			stopTimer(timer)
			timer = nil
			deadline = nil
			return
		}
		if timer == nil {
			timer = time.NewTimer(remain)
		} else {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(remain)
		}
		deadline = timer.C
	}

	updateTimer(event)
	defer stopTimer(timer)

	lastSent := resp
	for {
		select {
		case <-ctx.Done():
			return
		case <-drainDone:
			sendShutdown()
			return
		case <-deadline:
			return
		case _, ok := <-eventUpdates:
			if !ok {
				return
			}
		case _, ok := <-userEventUpdates:
			if !ok {
				return
			}
		}

		if updated, err := queries.GetEvent(ctx, event.ID); err == nil {
			event = updated
			updateTimer(event)
		}

		next, err := buildResponse(event)
		if err != nil {
			log.Printf("failed to build my bets response: %v", err)
			c.Status(http.StatusInternalServerError)
			return
		}

		if !reflect.DeepEqual(next, lastSent) {
			if !send(next) {
				return
			}
			lastSent = next
		}

		if eventEnded(event) {
			return
		}
	}
}
