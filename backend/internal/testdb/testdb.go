package testdb

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/config"

	_ "github.com/lib/pq"
)

func SetupTestDB(t *testing.T) (*sql.DB, func()) {
	t.Helper()

	if strings.TrimSpace(os.Getenv("TWITCH_REWARD_CHANNEL_LOGIN")) == "" {
		_ = os.Setenv("TWITCH_REWARD_CHANNEL_LOGIN", "test-channel")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	user := cfg.DBUser
	password := cfg.DBPassword
	host := cfg.DBHost
	port := cfg.DBPort
	dbname := "postgres"

	baseDSN := fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		user, password, host, port, dbname,
	)
	adminDB, err := sql.Open("postgres", baseDSN)
	if err != nil {
		t.Fatalf("open admin db: %v", err)
	}
	t.Cleanup(func() { _ = adminDB.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := adminDB.PingContext(ctx); err != nil {
		t.Skipf("skipping DB tests (cannot reach Postgres): %v", err)
	}

	// Create a random temp database name
	tmpDBName := fmt.Sprintf("test_%d_%x", time.Now().Unix(), rand.Uint32())

	if _, err := adminDB.ExecContext(ctx, `CREATE DATABASE "`+tmpDBName+`"`); err != nil {
		t.Fatalf("create temp database %q: %v", tmpDBName, err)
	}

	// Build DSN for the temp DB
	tmpDSN, err := withDatabase(baseDSN, tmpDBName)
	if err != nil {
		t.Fatalf("compose temp DSN: %v", err)
	}

	db, err := sql.Open("postgres", tmpDSN)
	if err != nil {
		_ = dropDatabaseForce(adminDB, tmpDBName)
		t.Fatalf("open temp db: %v", err)
	}

	// If anything fails past this point, make sure we close+drop the temp DB.
	cleanup := func() {
		_ = db.Close()
		_ = dropDatabaseForce(adminDB, tmpDBName)
	}

	// Apply migrations atomically
	if err := applyMigrationsAtomic(t, db); err != nil {
		cleanup()
		t.Fatalf("apply migrations: %v", err)
	}

	return db, cleanup
}

func applyMigrationsAtomic(t *testing.T, db *sql.DB) error {
	t.Helper()

	dir, err := migrationsDir()
	if err != nil {
		return err
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return fmt.Errorf("glob migrations: %w", err)
	}
	if len(files) == 0 {
		return fmt.Errorf("no migration files found in %s", dir)
	}

	sort.Strings(files)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	for _, f := range files {
		b, readErr := os.ReadFile(f)
		if readErr != nil {
			return fmt.Errorf("read %s: %w", f, readErr)
		}
		if _, execErr := tx.ExecContext(ctx, string(b)); execErr != nil {
			return fmt.Errorf("exec %s: %w", f, execErr)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func migrationsDir() (string, error) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("resolve testdb helper path: runtime caller unavailable")
	}

	return filepath.Join(filepath.Dir(filename), "..", "..", "db", "migrations"), nil
}

func withDatabase(baseDSN, dbName string) (string, error) {
	u, err := url.Parse(baseDSN)
	if err != nil {
		return "", err
	}

	u.Path = "/" + dbName
	return u.String(), nil
}

func dropDatabaseForce(adminDB *sql.DB, dbName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := adminDB.ExecContext(ctx, `DROP DATABASE "`+dbName+`" WITH (FORCE)`); err == nil {
		return nil
	}

	_, _ = adminDB.ExecContext(ctx, `
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity
WHERE datname = $1
  AND pid <> pg_backend_pid()
`, dbName)

	_, err := adminDB.ExecContext(ctx, `DROP DATABASE "`+dbName+`"`)
	return err
}
