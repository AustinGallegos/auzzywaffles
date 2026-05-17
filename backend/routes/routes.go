package routes

import (
	"github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/middleware"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, store *db.Store, frontendURL string, notifier realtime.Subscriber, cookieCfg CookieConfig, twitchCfg TwitchConfig, spotifySearcher spotifyTrackSearcher, drain *DrainController) {
	queries := store
	csrf := middleware.CSRF(queries)
	admin := middleware.Admin(queries)
	liveChecker := NewTwitchRewardLiveChecker(twitchCfg)
	var featuredNotifier featuredEventsNotifier
	if candidate, ok := notifier.(featuredEventsNotifier); ok {
		featuredNotifier = candidate
	}

	r.GET("/health", func(c *gin.Context) { Health(c) })
	r.GET("/ready", func(c *gin.Context) { Ready(c, drain) })
	r.GET("/spotify/search", func(c *gin.Context) { SpotifySearch(c, spotifySearcher) })
	r.POST("/song-requests", csrf, func(c *gin.Context) { SubmitSongRequest(c, store) })
	r.GET("/auth/twitch/start", func(c *gin.Context) { TwitchAuthStart(c, twitchCfg, cookieCfg) })
	r.GET("/auth/twitch/callback", func(c *gin.Context) { TwitchAuthCallback(c, queries, twitchCfg, cookieCfg) })
	r.POST("/logout", func(c *gin.Context) { Logout(c, queries, cookieCfg) })
	r.POST("/bet", csrf, func(c *gin.Context) { PlaceBet(c, store) })
	r.GET("/reward", func(c *gin.Context) { RewardStatus(c, queries, liveChecker) })
	r.POST("/reward", csrf, func(c *gin.Context) { Reward(c, queries, liveChecker) })
	r.POST("/create-checkout-session", csrf, func(c *gin.Context) { CreateCheckoutSession(c, queries, frontendURL) })
	r.POST("/webhook", func(c *gin.Context) { StripeWebhook(c, store) })
	r.GET("/session", func(c *gin.Context) { SessionStatus(c, queries) })
	r.GET("/top-balances", func(c *gin.Context) { TopBalances(c, queries) })
	r.GET("/top-wins", func(c *gin.Context) { TopWins(c, queries) })
	r.GET("/stream-standings", func(c *gin.Context) { StreamStandings(c, queries) })
	r.GET("/mybets", func(c *gin.Context) { MyBets(c, queries, notifier, drain) })
	r.GET("/notifications", func(c *gin.Context) { Notifications(c, queries, notifier, drain) })
	r.GET("/featured-event", func(c *gin.Context) { FeaturedEvent(c, queries, liveChecker, notifier, drain) })
	r.GET("/admin", admin, AdminPanel)
	r.GET("/admin/assets/admin_panel.js", admin, AdminPanelJS)
	r.GET("/admin/song-search/status", admin, func(c *gin.Context) { AdminSongSearchStatus(c, store) })
	r.GET("/admin/song-requests/random", admin, func(c *gin.Context) { AdminRandomSongRequest(c, store) })
	r.POST("/notifications/:id/dismiss", csrf, func(c *gin.Context) { MarkNotificationSeen(c, queries) })
	r.POST("/admin/event", admin, csrf, func(c *gin.Context) { AdminCreateEvent(c, store) })
	r.POST("/admin/event/end-soon", admin, csrf, func(c *gin.Context) { AdminEndActiveEventSoon(c, store) })
	r.POST("/admin/event/end-now", admin, csrf, func(c *gin.Context) { AdminEndActiveEventNow(c, store) })
	r.POST("/admin/event/add-time", admin, csrf, func(c *gin.Context) { AdminAddTimeToActiveEvent(c, store) })
	r.POST("/admin/stream-session/start", admin, csrf, func(c *gin.Context) { AdminStartStreamSession(c, store) })
	r.POST("/admin/stream-session/end", admin, csrf, func(c *gin.Context) { AdminEndStreamSession(c, store) })
	r.POST("/admin/payout", admin, csrf, func(c *gin.Context) { AdminPayoutEvent(c, store) })
	r.POST("/admin/song-search/enable", admin, csrf, func(c *gin.Context) { AdminEnableSongSearch(c, store, featuredNotifier) })
	r.POST("/admin/song-search/disable", admin, csrf, func(c *gin.Context) { AdminDisableSongSearch(c, store, featuredNotifier) })
}
