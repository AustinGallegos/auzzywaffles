package routes

import (
	"context"
	"log"
	"net/http"
	"reflect"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"

	"github.com/gin-gonic/gin"
)

type featuredEventQuerier interface {
	ListActiveEvents(ctx context.Context, arg sqlc.ListActiveEventsParams) ([]sqlc.Event, error)
	ListPreviousEvents(ctx context.Context, arg sqlc.ListPreviousEventsParams) ([]sqlc.Event, error)
	ListActiveEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListActiveEventPoolTotalsRow, error)
	ListEventPoolTotals(ctx context.Context, eventID int32) ([]sqlc.ListEventPoolTotalsRow, error)
	SongSearchEnabled(ctx context.Context) (bool, error)
}

type featuredEventData struct {
	ID          int32   `json:"id"`
	Event       string  `json:"event"`
	Description string  `json:"description,omitempty"`
	Winner      string  `json:"winner,omitempty"`
	EndTime     int64   `json:"endTime"`
	SideA       string  `json:"sideA,omitempty"`
	SideB       string  `json:"sideB,omitempty"`
	SideAColor  string  `json:"sideAColor"`
	SideBColor  string  `json:"sideBColor"`
	Pools       []gin.H `json:"pools"`
}

type featuredEventResponse struct {
	Event             *featuredEventData `json:"event"`
	EventType         string             `json:"eventType"`
	IsLive            bool               `json:"isLive"`
	SongSearchEnabled bool               `json:"songSearchEnabled"`
}

func buildFeaturedEventData(ctx context.Context, queries featuredEventQuerier, ev sqlc.Event, active bool) (featuredEventData, error) {
	type total struct {
		Side   string
		Amount int64
	}

	totals := []total{}
	if active {
		activeTotals, err := queries.ListActiveEventPoolTotals(ctx, ev.ID)
		if err != nil {
			return featuredEventData{}, err
		}
		totals = make([]total, 0, len(activeTotals))
		for _, t := range activeTotals {
			totals = append(totals, total{Side: t.Side, Amount: t.Amount})
		}
	} else {
		settledTotals, err := queries.ListEventPoolTotals(ctx, ev.ID)
		if err != nil {
			return featuredEventData{}, err
		}
		totals = make([]total, 0, len(settledTotals))
		for _, t := range settledTotals {
			totals = append(totals, total{Side: t.Side, Amount: t.Amount})
		}
		if len(totals) == 0 {
			activeTotals, err := queries.ListActiveEventPoolTotals(ctx, ev.ID)
			if err != nil {
				return featuredEventData{}, err
			}
			for _, t := range activeTotals {
				totals = append(totals, total{Side: t.Side, Amount: t.Amount})
			}
		}
	}

	amounts := make(map[string]int64, len(totals))
	for _, t := range totals {
		amounts[t.Side] = t.Amount
	}

	sideA := ev.SideA
	sideB := ev.SideB
	if sideA == "" && len(totals) > 0 {
		sideA = totals[0].Side
	}
	if sideB == "" && len(totals) > 1 {
		sideB = totals[1].Side
	}

	pools := make([]gin.H, 0, 2)
	if sideA != "" {
		pools = append(pools, gin.H{"side": sideA, "amount": amounts[sideA]})
	}
	if sideB != "" {
		pools = append(pools, gin.H{"side": sideB, "amount": amounts[sideB]})
	}

	desc := ""
	if ev.Description.Valid {
		desc = ev.Description.String
	}

	winner := ""
	if ev.Winner.Valid {
		winner = ev.Winner.String
	}

	return featuredEventData{
		ID:          ev.ID,
		Event:       ev.Name,
		Description: desc,
		Winner:      winner,
		EndTime:     ev.EndTime.UnixMilli(),
		SideA:       sideA,
		SideB:       sideB,
		SideAColor:  fallbackColor(ev.SideAColor, defaultSideAColor),
		SideBColor:  fallbackColor(ev.SideBColor, defaultSideBColor),
		Pools:       pools,
	}, nil
}

func computeFeaturedEvent(ctx context.Context, queries featuredEventQuerier, liveChecker rewardLiveChecker) (featuredEventResponse, error) {
	isLive := getRewardLiveState(ctx, liveChecker).IsLive
	songSearchEnabled, err := queries.SongSearchEnabled(ctx)
	if err != nil {
		return featuredEventResponse{}, err
	}

	active, err := queries.ListActiveEvents(ctx, sqlc.ListActiveEventsParams{
		PageLimit:  1,
		PageOffset: 0,
	})
	if err != nil {
		return featuredEventResponse{}, err
	}
	if len(active) > 0 {
		ev, err := buildFeaturedEventData(ctx, queries, active[0], true)
		if err != nil {
			return featuredEventResponse{}, err
		}
		return featuredEventResponse{
			Event:             &ev,
			EventType:         "active",
			IsLive:            isLive,
			SongSearchEnabled: songSearchEnabled,
		}, nil
	}

	previous, err := queries.ListPreviousEvents(ctx, sqlc.ListPreviousEventsParams{
		PageLimit:  1,
		PageOffset: 0,
	})
	if err != nil {
		return featuredEventResponse{}, err
	}
	if len(previous) > 0 {
		ev, err := buildFeaturedEventData(ctx, queries, previous[0], false)
		if err != nil {
			return featuredEventResponse{}, err
		}
		return featuredEventResponse{
			Event:             &ev,
			EventType:         "previous",
			IsLive:            isLive,
			SongSearchEnabled: songSearchEnabled,
		}, nil
	}

	return featuredEventResponse{IsLive: isLive, SongSearchEnabled: songSearchEnabled}, nil
}

func FeaturedEvent(c *gin.Context, queries featuredEventQuerier, liveChecker rewardLiveChecker, notifier realtime.Subscriber, drain *DrainController) {
	ctx := c.Request.Context()

	initial, err := computeFeaturedEvent(ctx, queries, liveChecker)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch featured event"})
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

	send := func(data featuredEventResponse) bool {
		if ok := sendSSEEvent(c, flusher, "", data); !ok {
			log.Printf("failed to write featured event response")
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

	if !send(initial) {
		return
	}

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

	updateTimer := func(resp featuredEventResponse) {
		if resp.Event == nil || resp.EventType != "active" {
			stopTimer(timer)
			timer = nil
			deadline = nil
			return
		}

		remain := time.Until(time.UnixMilli(resp.Event.EndTime))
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

	updateTimer(initial)
	defer stopTimer(timer)

	mergedUpdates := make(chan struct{}, 1)
	notifyMerged := func() {
		select {
		case mergedUpdates <- struct{}{}:
		default:
		}
	}

	if notifier != nil {
		updates := notifier.Subscribe(ctx, realtime.FeaturedEventsKey())
		go func(ch <-chan struct{}) {
			for {
				select {
				case <-ctx.Done():
					return
				case _, ok := <-ch:
					if !ok {
						return
					}
					notifyMerged()
				}
			}
		}(updates)
	}

	lastSent := initial
	for {
		select {
		case <-ctx.Done():
			return
		case <-drainDone:
			sendShutdown()
			return
		case <-deadline:
		case <-mergedUpdates:
		}

		next, err := computeFeaturedEvent(ctx, queries, liveChecker)
		if err != nil {
			log.Printf("failed to compute featured event response: %v", err)
			c.Status(http.StatusInternalServerError)
			return
		}

		updateTimer(next)
		if reflect.DeepEqual(next, lastSent) {
			continue
		}

		if !send(next) {
			return
		}
		lastSent = next
	}
}
