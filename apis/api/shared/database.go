package shared

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

func InitializeDatabase(databaseURL string) (*sql.DB, error) {
	// Parse database URL
	var driver string
	var dsn string

	if strings.HasPrefix(databaseURL, "sqlite:") {
		driver = "sqlite3"
		dsn = strings.TrimPrefix(databaseURL, "sqlite:")
	} else if strings.HasPrefix(databaseURL, "mysql://") {
		driver = "mysql"
		// MySQL DSN conversion
		dsn = strings.TrimPrefix(databaseURL, "mysql://")
		// Ensure it's in the right format for go-sql-driver/mysql
		dsn = strings.ReplaceAll(dsn, ":/", "/")
	} else {
		return nil, fmt.Errorf("unsupported database URL format: %s", databaseURL)
	}

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Run migrations from migrations directory
	migrationsDir := getOrCreateMigrationsDir()
	if err := RunMigrations(db, migrationsDir); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return db, nil
}

// getOrCreateMigrationsDir finds or creates the migrations directory
func getOrCreateMigrationsDir() string {
	// Try to find migrations dir relative to current working directory
	possiblePaths := []string{
		"./migrations",
		"../migrations",
		"../../migrations",
		"/app/migrations",
		"/app/apis/migrations",
	}

	for _, path := range possiblePaths {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return path
		}
	}

	// If not found, try to use environment variable
	if migrationsDir := os.Getenv("MIGRATIONS_DIR"); migrationsDir != "" {
		if info, err := os.Stat(migrationsDir); err == nil && info.IsDir() {
			return migrationsDir
		}
	}

	// Default fallback
	return "./migrations"
}

