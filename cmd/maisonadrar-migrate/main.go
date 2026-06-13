package main

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/config"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

// Very simple migration runner:
// - Looks for *.up.sql files in internal/data/migrations
// - Sorts them by filename
// - Skips files already recorded in schema_migrations
// - Executes the full SQL file via pgx
//
// Usage (from maison-adrar-server directory):
//   go run ./cmd/maisonadrar-migrate

func main() {
	ctx := context.Background()
	config.LoadDotenv()
	cfg := config.Load()

	database, err := db.NewDB(ctx, cfg.DBDSN)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer database.Close()

	if err := ensureMigrationsTable(ctx, database); err != nil {
		log.Fatalf("ensure schema_migrations: %v", err)
	}

	migrationsDir := filepath.Join("internal", "data", "migrations")
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		log.Fatalf("read migrations dir: %v", err)
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".up.sql") {
			files = append(files, name)
		}
	}
	sort.Strings(files)

	log.Printf("found %d migration files", len(files))

	for _, name := range files {
		version := strings.TrimSuffix(name, ".up.sql")
		applied, err := isMigrationApplied(ctx, database, version)
		if err != nil {
			log.Fatalf("check migration %s: %v", name, err)
		}
		if applied {
			log.Printf("skip %s (already applied)", name)
			continue
		}

		path := filepath.Join(migrationsDir, name)
		sqlBytes, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("read %s: %v", path, err)
		}
		sql := string(sqlBytes)

		log.Printf("applying %s ...", name)
		if _, err := database.Pool.Exec(ctx, sql); err != nil {
			log.Fatalf("apply %s: %v", name, err)
		}

		if err := recordMigration(ctx, database, version); err != nil {
			log.Fatalf("record %s: %v", name, err)
		}
		log.Printf("applied %s", name)
	}

	log.Println("migrations complete")
}

func ensureMigrationsTable(ctx context.Context, database *db.DB) error {
	const ddl = `
CREATE TABLE IF NOT EXISTS schema_migrations (
  version text PRIMARY KEY,
  applied_at timestamptz NOT NULL DEFAULT now()
);`
	_, err := database.Pool.Exec(ctx, ddl)
	return err
}

func isMigrationApplied(ctx context.Context, database *db.DB, version string) (bool, error) {
	const q = `SELECT 1 FROM schema_migrations WHERE version = $1`
	var one int
	err := database.Pool.QueryRow(ctx, q, version).Scan(&one)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func recordMigration(ctx context.Context, database *db.DB, version string) error {
	const q = `INSERT INTO schema_migrations (version, applied_at) VALUES ($1, $2)
ON CONFLICT (version) DO NOTHING`
	_, err := database.Pool.Exec(ctx, q, version, time.Now().UTC())
	return err
}

