package routes

import (
	"context"
	"log"
	"net/http"
	"reflect"
	"sort"
	"strconv"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/auth"
	"github.com/AustinGallegos/Parimutuel/backend/db/sqlc"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"

	"github.com/gin-gonic/gin"
)

type notificationsQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	ListUnreadNotificationsByUser(ctx context.Context, userID int32) ([]sqlc.ListUnreadNotificationsByUserRow, error)
}

type markNotificationSeenQuerier interface {
	GetSession(ctx context.Context, token string) (sqlc.Session, error)
	MarkNotificationsSeen(ctx context.Context, arg sqlc.MarkNotificationsSeenParams) error
}

type notificationEventMetadata struct {
	Name      string    `json:"name"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	SideA     string    `json:"side_a"`
	SideB     string    `json:"side_b"`
}

type notificationPayload struct {
	EventID   int32                     `json:"event_id"`
	BetIDs    []int32                   `json:"bet_ids"`
	Result    string                    `json:"result"`
	Side      string                    `json:"side"`
	NetAmount int64                     `json:"net_amount"`
	Seen      bool                      `json:"seen"`
	CreatedAt time.Time                 `json:"created_at"`
	UpdatedAt time.Time                 `json:"updated_at"`
	Event     notificationEventMetadata `json:"event"`
}

type notificationsResponse struct {
	Notifications []notificationPayload `json:"notifications"`
}

type aggregatedNotificationKey struct {
	EventID int32
	Side    string
	Result  string
}

func Notifications(c *gin.Context, queries notificationsQuerier, notifier realtime.Subscriber, drain *DrainController) {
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

	buildResponse := func() (notificationsResponse, error) {
		rows, err := queries.ListUnreadNotificationsByUser(ctx, session.UserID)
		if err != nil {
			return notificationsResponse{}, err
		}

		groups := make(map[aggregatedNotificationKey]*notificationPayload, len(rows))
		order := make([]aggregatedNotificationKey, 0, len(rows))

		for _, row := range rows {
			key := aggregatedNotificationKey{EventID: row.EventID, Side: row.Side, Result: row.Result}
			if group, ok := groups[key]; ok {
				group.BetIDs = append(group.BetIDs, row.BetID)
				group.NetAmount += row.NetAmount
				group.Seen = group.Seen && row.Seen
				if row.CreatedAt.Before(group.CreatedAt) {
					group.CreatedAt = row.CreatedAt
				}
				if row.UpdatedAt.After(group.UpdatedAt) {
					group.UpdatedAt = row.UpdatedAt
				}
				continue
			}

			payload := &notificationPayload{
				EventID:   row.EventID,
				BetIDs:    []int32{row.BetID},
				Result:    row.Result,
				Side:      row.Side,
				NetAmount: row.NetAmount,
				Seen:      row.Seen,
				CreatedAt: row.CreatedAt,
				UpdatedAt: row.UpdatedAt,
				Event: notificationEventMetadata{
					Name:      row.EventName,
					StartTime: row.StartTime,
					EndTime:   row.EndTime,
					SideA:     row.SideA,
					SideB:     row.SideB,
				},
			}
			groups[key] = payload
			order = append(order, key)
		}

		resp := notificationsResponse{
			Notifications: make([]notificationPayload, 0, len(groups)),
		}

		for _, key := range order {
			payload := groups[key]
			sort.Slice(payload.BetIDs, func(i, j int) bool { return payload.BetIDs[i] < payload.BetIDs[j] })
			resp.Notifications = append(resp.Notifications, *payload)
		}

		return resp, nil
	}

	resp, err := buildResponse()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notifications"})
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

	send := func(data notificationsResponse) bool {
		if ok := sendSSEEvent(c, flusher, "", data); !ok {
			log.Printf("failed to write notifications response")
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

	if notifier == nil {
		<-ctx.Done()
		return
	}

	updates := notifier.Subscribe(ctx, realtime.UserKey(session.UserID))
	lastSent := resp

	for {
		select {
		case <-ctx.Done():
			return
		case <-drainDone:
			sendShutdown()
			return
		case _, ok := <-updates:
			if !ok {
				return
			}
		}

		next, err := buildResponse()
		if err != nil {
			log.Printf("failed to fetch notifications: %v", err)
			c.Status(http.StatusInternalServerError)
			return
		}

		if reflect.DeepEqual(next, lastSent) {
			continue
		}

		if !send(next) {
			return
		}
		lastSent = next
	}
}

func MarkNotificationSeen(c *gin.Context, queries markNotificationSeenQuerier) {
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

	eventID, err := strconv.ParseInt(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	var req struct {
		BetIDs []int32 `json:"bet_ids" binding:"required"`
	}
	if !bindJSON(c, &req) {
		return
	}

	if len(req.BetIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "At least one bet ID is required"})
		return
	}

	if err := queries.MarkNotificationsSeen(ctx, sqlc.MarkNotificationsSeenParams{
		UserID:  session.UserID,
		EventID: int32(eventID),
		BetIds:  req.BetIDs,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to dismiss notification"})
		return
	}

	c.Status(http.StatusNoContent)
}
