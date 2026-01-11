#!/bin/bash

# ============================================================================
# Budget Agent with n8n - Database Migration Runner
# ============================================================================
# Purpose: Execute database migrations for SQLite and MySQL
# Usage: ./run-migrations.sh [database_url] [migrations_dir]
#
# Arguments:
#   database_url    Database connection URL (default: sqlite:budget.db)
#   migrations_dir  Path to migrations directory (default: ./migrations)
#
# Examples:
#   ./run-migrations.sh
#   ./run-migrations.sh sqlite:budget.db ./migrations
#   ./run-migrations.sh "mysql://user:pass@localhost:3306/db" ./migrations
#
# ============================================================================

set -e

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
DATABASE_URL="${1:-sqlite:budget.db}"
MIGRATIONS_DIR="${2:-./migrations}"
TIMESTAMP=$(date '+%Y-%m-%d %H:%M:%S')

# ============================================================================
# Functions
# ============================================================================

# Print colored output
print_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

# Print section header
print_header() {
    echo ""
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo ""
}

# ============================================================================
# Validation
# ============================================================================

print_header "Database Migration Runner"

print_info "Starting migrations at $TIMESTAMP"
print_info "Database: $DATABASE_URL"
print_info "Migrations: $MIGRATIONS_DIR"
echo ""

if [ ! -d "$MIGRATIONS_DIR" ]; then
    print_error "Migrations directory not found: $MIGRATIONS_DIR"
    exit 1
fi

# Count SQL files
SQL_COUNT=$(ls -1 "$MIGRATIONS_DIR"/*.sql 2>/dev/null | wc -l)
if [ $SQL_COUNT -eq 0 ]; then
    print_warning "No migration files found in $MIGRATIONS_DIR"
    exit 1
fi

print_success "Found $SQL_COUNT migration files"
echo ""

# ============================================================================
# SQLite Migrations
# ============================================================================

if [[ $DATABASE_URL == sqlite:* ]]; then
    print_header "SQLite Database Migration"
    
    DB_FILE="${DATABASE_URL#sqlite:}"
    DB_DIR=$(dirname "$DB_FILE")
    
    print_info "Database file: $DB_FILE"
    print_info "Database directory: $DB_DIR"
    
    # Create directory if it doesn't exist
    if [ ! -d "$DB_DIR" ]; then
        print_info "Creating database directory: $DB_DIR"
        mkdir -p "$DB_DIR"
        print_success "Directory created"
    fi
    
    echo ""
    
    # Create migrations tracking table
    print_info "Initializing migrations tracking table..."
    sqlite3 "$DB_FILE" "CREATE TABLE IF NOT EXISTS migrations (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL UNIQUE,
        executed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
    );" 2>/dev/null || print_error "Failed to create migrations table"
    print_success "Migrations table ready"
    
    echo ""
    
    # Execute each migration file
    print_info "Executing migrations..."
    EXECUTED=0
    SKIPPED=0
    
    for file in $(ls -1 "$MIGRATIONS_DIR"/*.sql | sort); do
        filename=$(basename "$file")
        
        # Skip README files
        if [[ $filename == "00_"* ]]; then
            print_info "Skipping: $filename (documentation)"
            continue
        fi
        
        # Check if migration has already been executed
        existing=$(sqlite3 "$DB_FILE" "SELECT COUNT(*) FROM migrations WHERE name = '$filename';" 2>/dev/null)
        
        if [ "$existing" -gt 0 ]; then
            print_warning "Already executed: $filename"
            ((SKIPPED++))
        else
            print_info "Executing: $filename"
            
            # Execute migration file
            if sqlite3 "$DB_FILE" < "$file" 2>/dev/null; then
                # Record migration as executed
                sqlite3 "$DB_FILE" "INSERT INTO migrations (name) VALUES ('$filename');" 2>/dev/null
                print_success "Completed: $filename"
                ((EXECUTED++))
            else
                print_error "Failed to execute: $filename"
                exit 1
            fi
        fi
    done
    
    echo ""
    print_header "Migration Summary"
    print_success "Executed: $EXECUTED"
    print_warning "Skipped: $SKIPPED"
    echo ""
    
    print_info "Database schema:"
    echo ""
    sqlite3 "$DB_FILE" ".tables" | sed 's/^/  /'
    echo ""
    
    print_info "Migrations executed:"
    echo ""
    sqlite3 "$DB_FILE" "SELECT '  ' || name || ' (' || executed_at || ')' FROM migrations ORDER BY executed_at;" | while read line; do
        echo "$line"
    done
    echo ""
    
    print_success "All migrations completed successfully!"
    
# ============================================================================
# MySQL Migrations
# ============================================================================

elif [[ $DATABASE_URL == mysql://* ]]; then
    print_header "MySQL Database Migration"
    print_warning "MySQL migrations require mysql CLI tool"
    print_info "Note: Implement MySQL migration runner separately"
    print_error "MySQL support coming soon"
    exit 1
else
    print_error "Unsupported database URL format: $DATABASE_URL"
    exit 1
fi

print_header "✅ Migration Process Complete"
exit 0
