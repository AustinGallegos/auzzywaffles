package routes

import (
	"context"
	"net/http"

	"github.com/AustinGallegos/Parimutuel/backend/realtime"

	"github.com/gin-gonic/gin"
)

type adminSongSearchStore interface {
	SongSearchEnabled(ctx context.Context) (bool, error)
	SetSongSearchEnabled(ctx context.Context, enabled bool) error
	ClearSongRequests(ctx context.Context) error
	ClearPlayedSongRequests(ctx context.Context) error
}

type featuredEventsNotifier interface {
	Notify(key string)
}

func AdminSongSearchStatus(c *gin.Context, store adminSongSearchStore) {
	enabled, err := store.SongSearchEnabled(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to load song search status")
		return
	}

	c.JSON(http.StatusOK, gin.H{"enabled": enabled})
}

func AdminEnableSongSearch(c *gin.Context, store adminSongSearchStore, notifier featuredEventsNotifier) {
	adminSetSongSearchEnabled(c, store, notifier, true)
}

func AdminDisableSongSearch(c *gin.Context, store adminSongSearchStore, notifier featuredEventsNotifier) {
	if err := store.SetSongSearchEnabled(c.Request.Context(), false); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update song search status")
		return
	}
	if err := store.ClearSongRequests(c.Request.Context()); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update song search status")
		return
	}
	if err := store.ClearPlayedSongRequests(c.Request.Context()); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update song search status")
		return
	}

	if notifier != nil {
		notifier.Notify(realtime.FeaturedEventsKey())
	}

	c.Header("Location", "/admin")
	c.Status(http.StatusSeeOther)
	c.Writer.WriteHeaderNow()
}

func adminSetSongSearchEnabled(c *gin.Context, store adminSongSearchStore, notifier featuredEventsNotifier, enabled bool) {
	if err := store.SetSongSearchEnabled(c.Request.Context(), enabled); err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update song search status")
		return
	}

	if notifier != nil {
		notifier.Notify(realtime.FeaturedEventsKey())
	}

	c.Header("Location", "/admin")
	c.Status(http.StatusSeeOther)
	c.Writer.WriteHeaderNow()
}
