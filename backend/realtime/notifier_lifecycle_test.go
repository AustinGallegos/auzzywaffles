package realtime_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/config"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"

	_ "github.com/lib/pq"
)

func TestNewNotifierAndClose(t *testing.T) {
	t.Parallel()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	connStr := fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/postgres?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Skipf("skipping notifier lifecycle test (cannot reach Postgres): %v", err)
	}

	n, err := realtime.NewNotifier(connStr)
	if err != nil {
		t.Fatalf("NewNotifier: %v", err)
	}

	subCtx, subCancel := context.WithCancel(context.Background())
	ch := n.Subscribe(subCtx, realtime.FeaturedEventsKey())
	if ch == nil {
		t.Fatalf("expected non-nil subscription channel")
	}

	subCancel()
	select {
	case _, ok := <-ch:
		if ok {
			t.Fatalf("expected closed channel after cancel")
		}
	case <-time.After(time.Second):
		t.Fatalf("timeout waiting for subscription cleanup")
	}

	if err := n.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := n.Close(); err != nil {
		t.Fatalf("Close second call: %v", err)
	}
}
