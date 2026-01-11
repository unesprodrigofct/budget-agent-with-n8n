-- ============================================================================
-- Migration 003: Create budget_estimations Table
-- ============================================================================
-- Purpose:
--   Stores all budget estimation requests and their calculated results.
--   This provides a complete audit trail of all estimations made by the system.
--
-- Tables Created:
--   - budget_estimations (Budget estimation records)
--
-- Indexes Created:
--   - idx_budget_estimations_project_type (Filter by project type)
--   - idx_budget_estimations_created_at (Time-based queries)
--
-- Dependencies: None (Independent table)
-- Rollback: DROP TABLE IF EXISTS budget_estimations;
-- ============================================================================

CREATE TABLE IF NOT EXISTS budget_estimations (
    -- Primary Identifiers
    id TEXT PRIMARY KEY,
    
    -- Input Parameters
    project_type TEXT NOT NULL,           -- web_app, mobile_app, data_project, automation, ai_app
    project_scope TEXT NOT NULL,          -- small, medium, large
    team_size INTEGER NOT NULL,           -- Inferred from scope or provided
    urgency TEXT NOT NULL,                -- low, normal, high
    has_integrations BOOLEAN NOT NULL,    -- 0 (false) or 1 (true) in SQLite
    
    -- Result
    estimated_budget DECIMAL(10, 2) NOT NULL,
    
    -- Audit Trail
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- ============================================================================
-- Indexes
-- ============================================================================
-- Optimize queries for:
-- 1. Finding estimations for specific project types (reporting, analytics)
-- 2. Queries filtered by creation date (recent estimates, date ranges)
-- 3. Cost analysis by project type

CREATE INDEX IF NOT EXISTS idx_budget_estimations_project_type 
    ON budget_estimations(project_type);

CREATE INDEX IF NOT EXISTS idx_budget_estimations_created_at 
    ON budget_estimations(created_at);

-- ============================================================================
-- Constraints & Validation
-- ============================================================================
-- Valid Values:
--   project_type: web_app, mobile_app, data_project, automation, ai_app
--   project_scope: small, medium, large
--   urgency: low, normal, high
--   has_integrations: 0 (false) or 1 (true)
--
-- All values are validated in the application layer via config-driven validators.
-- See: apis/config/pricing.yaml

-- ============================================================================
