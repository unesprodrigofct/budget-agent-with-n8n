# 🗄️ Database Migrations

Professional database schema management for the Budget Agent with n8n platform.

## Overview

This directory contains versioned SQL migrations that define and evolve the database schema. Migrations are executed automatically when the API starts and tracked to prevent re-execution.

## Directory Structure

```
migrations/
├── 00_README.sql                        # Migration guidelines and conventions
├── 001_create_form_submissions.sql      # Form submission records
├── 002_create_chat_logs.sql             # Chat conversation history
├── 003_create_budget_estimations.sql    # Budget estimation audit trail
└── MIGRATIONS.md                        # This file
```

## Migration Files

### 001_create_form_submissions.sql
**Tables:** `form_submissions`
- Stores all form submissions from n8n workflows
- Tracks user responses and calculated budgets
- **Indexes:** form_id, created_at

**Columns:**
- `id` (TEXT PRIMARY KEY) - Unique submission identifier
- `form_id` (TEXT) - References the n8n form
- `answers` (TEXT) - JSON-encoded form responses
- `estimated_budget` (DECIMAL) - Calculated by the budget service
- `created_at` (TIMESTAMP) - Submission timestamp

### 002_create_chat_logs.sql
**Tables:** `chat_logs`
- Stores conversation history for context retention
- Enables analytics and conversation reconstruction
- **Indexes:** session_id, created_at

**Columns:**
- `id` (TEXT PRIMARY KEY) - Unique message identifier
- `session_id` (TEXT) - Groups messages into conversations
- `actor` (TEXT) - 'user' or 'assistant'
- `message` (TEXT) - Message content
- `created_at` (TIMESTAMP) - Message timestamp

### 003_create_budget_estimations.sql
**Tables:** `budget_estimations`
- Complete audit trail of all budget calculations
- Enables reporting and cost analysis
- **Indexes:** project_type, created_at

**Columns:**
- `id` (TEXT PRIMARY KEY) - Unique estimation identifier
- `project_type` (TEXT) - web_app, mobile_app, data_project, automation, ai_app
- `project_scope` (TEXT) - small, medium, large
- `team_size` (INTEGER) - Inferred from scope
- `urgency` (TEXT) - low, normal, high
- `has_integrations` (BOOLEAN) - Integration requirement flag
- `estimated_budget` (DECIMAL) - Calculated budget
- `created_at` (TIMESTAMP) - Estimation timestamp

## Execution Flow

### Automatic Execution (Default)

When the API starts:

```
1. InitializeDatabase() called
   ↓
2. Database connection established
   ↓
3. RunMigrations() discovers migrations/
   ↓
4. Creates migrations tracking table
   ↓
5. For each *.sql file (sorted alphabetically):
   - Checks if already executed
   - If not, executes SQL statements
   - Records execution timestamp
   ↓
6. API continues with initialized schema
```

### Manual Execution

Execute migrations from shell:

```bash
# SQLite (default)
cd apis
./run-migrations.sh sqlite:budget.db ./migrations

# MySQL
./run-migrations.sh "mysql://user:pass@localhost:3306/budget_db" ./migrations
```

## Usage Examples

### Check Executed Migrations

**SQLite:**
```bash
sqlite3 budget.db "SELECT name, executed_at FROM migrations ORDER BY executed_at;"
```

**MySQL:**
```bash
mysql -u user -p database_name -e "SELECT name, executed_at FROM migrations ORDER BY executed_at;"
```

### View Table Schema

**SQLite:**
```bash
sqlite3 budget.db ".schema form_submissions"
sqlite3 budget.db ".schema chat_logs"
sqlite3 budget.db ".schema budget_estimations"
```

**MySQL:**
```bash
mysql -u user -p database_name -e "DESCRIBE form_submissions;"
mysql -u user -p database_name -e "DESCRIBE chat_logs;"
mysql -u user -p database_name -e "DESCRIBE budget_estimations;"
```

## Best Practices

✅ **DO:**
- Create focused, single-purpose migrations
- Use descriptive comments and documentation
- Include both forward and rollback instructions
- Use `IF NOT EXISTS` for idempotence
- Name migrations with sequential numbers (001, 002, 003)
- Include index creation in the migration file
- Test migrations on both SQLite and MySQL

❌ **DON'T:**
- Modify existing migration files (create new ones instead)
- Delete executed migrations from the tracking table without reason
- Use database-specific SQL unless necessary
- Skip commenting or documentation
- Create migrations with complex application logic
- Use hardcoded data (use config files instead)

## Adding New Migrations

To add a new migration:

1. **Create file with next sequential number:**
   ```bash
   touch migrations/004_add_column_to_table.sql
   ```

2. **Write SQL with proper documentation:**
   ```sql
   -- ============================================================================
   -- Migration 004: Add column_name to table_name
   -- ============================================================================
   -- Purpose: Brief description of what this migration does
   --
   -- Changes: What tables/columns are affected
   --
   -- Rollback: How to undo this migration
   -- ============================================================================

   ALTER TABLE table_name ADD COLUMN column_name TYPE;
   ```

3. **Test locally:**
   ```bash
   ./run-migrations.sh sqlite:test.db ./migrations
   ```

4. **Commit to version control**

5. **Migration executes automatically on next API start**

## Troubleshooting

### Migration Fails to Execute

1. **Check syntax:**
   ```bash
   sqlite3 budget.db < migrations/001_create_form_submissions.sql
   ```

2. **Check migration status:**
   ```bash
   sqlite3 budget.db "SELECT * FROM migrations WHERE name LIKE '%001%';"
   ```

3. **View API logs for detailed errors**

### Re-run a Failed Migration

**Note:** Only do this if you understand the consequences.

```bash
# SQLite
sqlite3 budget.db "DELETE FROM migrations WHERE name = '001_create_form_submissions.sql';"

# Then restart the API or run:
./run-migrations.sh sqlite:budget.db ./migrations
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_URL` | Database connection string | `sqlite:budget.db` |
| `MIGRATIONS_DIR` | Path to migrations directory | `./migrations` |

## Performance Considerations

- Migrations run synchronously on application startup
- Large migrations may increase startup time
- Indexes are created during migration for query performance
- Consider migration timing in production deployments

## Compatibility

| Database | Support | Notes |
|----------|---------|-------|
| SQLite | ✅ Full | Recommended for development |
| MySQL | ✅ Full | Recommended for production |
| PostgreSQL | ⚠️ Partial | May require syntax adjustments |

## Related Files

- `apis/api/shared/migrations.go` - Migration executor (Go code)
- `apis/run-migrations.sh` - Shell script for manual execution
- `apis/config/` - Configuration files referenced in migrations
- `MIGRATIONS_IMPLEMENTATION.md` - Implementation details
