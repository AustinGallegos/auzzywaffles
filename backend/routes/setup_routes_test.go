package routes_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-gonic/gin"
)

func TestSetupRoutesRegistersCriticalEndpoints(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	routes.SetupRoutes(r, (*db.Store)(nil), "http://localhost:5173", nil, routes.CookieConfig{}, routes.TwitchConfig{}, nil, routes.NewDrainController())

	registered := make(map[string]struct{})
	for _, route := range r.Routes() {
		registered[route.Method+" "+route.Path] = struct{}{}
	}

	required := []string{
		http.MethodGet + " /health",
		http.MethodGet + " /ready",
		http.MethodGet + " /spotify/search",
		http.MethodGet + " /admin/song-search/status",
		http.MethodPost + " /song-requests",
		http.MethodPost + " /bet",
		http.MethodGet + " /mybets",
		http.MethodGet + " /featured-event",
		http.MethodGet + " /stream-standings",
		http.MethodGet + " /admin/assets/admin_panel.js",
		http.MethodPost + " /admin/event",
		http.MethodPost + " /admin/event/end-now",
		http.MethodPost + " /admin/stream-session/start",
		http.MethodPost + " /admin/stream-session/end",
		http.MethodPost + " /admin/payout",
		http.MethodPost + " /admin/song-search/enable",
		http.MethodPost + " /admin/song-search/disable",
	}

	for _, key := range required {
		if _, ok := registered[key]; !ok {
			t.Fatalf("missing route %s", key)
		}
	}
}

func TestSetupRoutesProtectedEndpointsEnforceMiddleware(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	routes.SetupRoutes(r, (*db.Store)(nil), "http://localhost:5173", nil, routes.CookieConfig{}, routes.TwitchConfig{}, nil, routes.NewDrainController())

	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{
			name:   "admin endpoint requires auth",
			method: http.MethodPost,
			path:   "/admin/event",
			want:   http.StatusUnauthorized,
		},
		{
			name:   "admin asset endpoint requires auth",
			method: http.MethodGet,
			path:   "/admin/assets/admin_panel.js",
			want:   http.StatusUnauthorized,
		},
		{
			name:   "csrf-protected endpoint requires session",
			method: http.MethodPost,
			path:   "/create-checkout-session",
			want:   http.StatusUnauthorized,
		},
		{
			name:   "song request endpoint requires session",
			method: http.MethodPost,
			path:   "/song-requests",
			want:   http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}
