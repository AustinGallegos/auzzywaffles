package routes_test

import (
	"net/http"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/routes"
)

func TestHealth(t *testing.T) {
	t.Parallel()

	c, w := makeRequest(http.MethodGet, "/health", "")
	routes.Health(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestReady(t *testing.T) {
	t.Parallel()

	drain := routes.NewDrainController()
	c, w := makeRequest(http.MethodGet, "/ready", "")
	routes.Ready(c, drain)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}

	drain.Start()
	c, w = makeRequest(http.MethodGet, "/ready", "")
	routes.Ready(c, drain)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusServiceUnavailable)
	}
}
