package shared

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// RunMigrations executes all migration files in the migrations directory.
//
// This function handles the complete migration lifecycle:
// 1. Discovers all SQL files in the migrations directory
// 2. Creates a migrations tracking table for idempotence
// 3. Executes each migration file in sorted order
// 4. Records successful executions to prevent re-running
//
// Migrations are safe to run multiple times and will skip already-executed files.
//
// Parameters:
//   - db: Active database connection
//   - migrationsDir: Path to directory containing *.sql migration files
//
// Returns:
//   - error: If migration discovery, execution, or tracking fails
func RunMigrations(db *sql.DB, migrationsDir string) error {
	// Get all SQL files from migrations directory
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	if len(files) == 0 {
		return fmt.Errorf("no migration files found in %s", migrationsDir)
	}

	// Sort files by name to ensure execution order (001, 002, 003, ...)
	sort.Strings(files)

	// Create migrations tracking table if it doesn't exist
	if err := createMigrationsTable(db); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Execute each migration file in order
	for _, file := range files {
		if err := executeMigration(db, file); err != nil {
			return err
		}
	}

	return nil
}

// createMigrationsTable creates the migrations tracking table.
//
// This table records the execution history of all migrations, enabling
// idempotent execution and preventing duplicate schema changes.
//
// Table structure:
//   - id: Auto-incrementing primary key
//   - name: Migration filename (unique constraint)
//   - executed_at: Timestamp of execution
//
// Parameters:
//   - db: Active database connection
//
// Returns:
//   - error: If table creation fails
func createMigrationsTable(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS migrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		executed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`

	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	return nil
}

// executeMigration executes a single migration file.
//
// This function:
// 1. Checks if the migration has already been executed
// 2. Reads the SQL file from disk
// 3. Executes all SQL statements in the file
// 4. Records the execution for future idempotence
//
// Migration files should be idempotent (safe to run multiple times).
// Use "IF NOT EXISTS" and "IF EXISTS" clauses in your SQL.
//
// Parameters:
//   - db: Active database connection
//   - filePath: Full path to the migration SQL file
//
// Returns:
//   - error: If the migration fails to execute or record
func executeMigration(db *sql.DB, filePath string) error {
	// Get migration name from file
	fileName := filepath.Base(filePath)

	// Skip documentation files (00_*.sql)
	if strings.HasPrefix(fileName, "00_") {
		fmt.Fprintf(os.Stderr, "DEBUG: Skipping documentation file: %s\n", fileName)
		return nil
	}

	// Check if migration has already been executed
	var migrationCount int
	err := db.QueryRow("SELECT COUNT(*) FROM migrations WHERE name = ?", fileName).Scan(&migrationCount)
	if err != nil {
		return fmt.Errorf("failed to check migration status: %w", err)
	}

	if migrationCount > 0 {
		fmt.Fprintf(os.Stderr, "DEBUG: Migration already executed: %s\n", fileName)
		return nil
	}

	// Read migration file from disk
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read migration file %s: %w", filePath, err)
	}

	sqlContent := string(content)
	fmt.Fprintf(os.Stderr, "DEBUG: Processing migration file %s, size=%d bytes\n", fileName, len(sqlContent))

	// Remove comments and split statements by semicolon
	sql := removeComments(sqlContent)
	fmt.Fprintf(os.Stderr, "DEBUG: After comment removal, size=%d bytes\n", len(sql))
	
	statements := strings.Split(sql, ";")
	fmt.Fprintf(os.Stderr, "DEBUG: Parsed %d SQL statements\n", len(statements))
	
	for i, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}

		stmtPreview := stmt
		if len(stmtPreview) > 80 {
			stmtPreview = stmtPreview[:80]
		}
		fmt.Fprintf(os.Stderr, "DEBUG: Statement %d: %s\n", i, stmtPreview)

		// Execute the statement
		result, err := db.Exec(stmt)
		if err != nil {
			fmt.Fprintf(os.Stderr, "DEBUG: ERROR at statement %d: %v\n", i, err)
			return fmt.Errorf("failed to execute migration %s at statement %d: %w", fileName, i, err)
		}
		rowsAffected, _ := result.RowsAffected()
		fmt.Fprintf(os.Stderr, "DEBUG: Statement %d executed (rows affected: %d)\n", i, rowsAffected)
	}

	// Record migration as executed in the tracking table
	// This prevents duplicate execution on subsequent API starts
	_, err = db.Exec("INSERT INTO migrations (name) VALUES (?)", fileName)
	if err != nil {
		return fmt.Errorf("failed to record migration %s: %w", fileName, err)
	}

	fmt.Printf("✓ Migration executed: %s\n", fileName)
	return nil
}

// removeComments removes SQL comments from the input string.
// Handles both line comments (--) and block comments (/* */).
func removeComments(sql string) string {
	var result strings.Builder
	lines := strings.Split(sql, "\n")
	inBlockComment := false

	for _, line := range lines {
		processedLine := ""
		
		for i := 0; i < len(line); i++ {
			// Check for block comment start
			if !inBlockComment && i < len(line)-1 && line[i:i+2] == "/*" {
				inBlockComment = true
				i++ // Skip next character
				continue
			}
			
			// Check for block comment end
			if inBlockComment && i < len(line)-1 && line[i:i+2] == "*/" {
				inBlockComment = false
				i++ // Skip next character
				continue
			}
			
			// Check for line comment (only if at start of line after trimming whitespace)
			if !inBlockComment && i < len(line)-1 && line[i:i+2] == "--" {
				// This is a full-line comment, skip the entire line
				trimmedLine := strings.TrimSpace(line[:i])
				if trimmedLine == "" {
					// Line comment at the beginning, skip entire line
					processedLine = ""
					break
				}
				// Otherwise keep what we have so far
				break
			}
			
			// Add character if not in block comment
			if !inBlockComment {
				processedLine += string(line[i])
			}
		}
		
		if strings.TrimSpace(processedLine) != "" {
			result.WriteString(processedLine)
			result.WriteString("\n")
		}
	}
	
	return result.String()
}

// minInt returns the minimum of two integers
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
