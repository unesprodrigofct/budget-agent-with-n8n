-- ============================================================================
-- Migration 001: Create form_submissions Table
-- ============================================================================
-- Purpose:
--   Stores all form submissions from n8n workflows including the user's
--   form responses and the estimated budget calculated by the API.
--
-- Tables Created:
--   - form_submissions (Form submission records)
--
-- Indexes Created:
--   - idx_form_submissions_form_id (Quick lookup by form)
--   - idx_form_submissions_created_at (Time-based queries)
--
-- Dependencies: None (Initial migration)
-- Rollback: DROP TABLE IF EXISTS form_submissions;
-- ============================================================================

CREATE TABLE IF NOT EXISTS form_submissions (
    -- Primary Identifiers
    id TEXT PRIMARY KEY,
    form_id TEXT NOT NULL,
    
    -- Form Data
    answers TEXT NOT NULL,
    
    -- Budget Information
    estimated_budget DECIMAL(10, 2),
    
    -- Audit Trail
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- ============================================================================
-- Indexes
-- ============================================================================
-- Optimize queries for:
-- 1. Finding all submissions for a specific form
-- 2. Queries filtered by creation date (recent submissions, date ranges)

CREATE INDEX IF NOT EXISTS idx_form_submissions_form_id 
    ON form_submissions(form_id);

CREATE INDEX IF NOT EXISTS idx_form_submissions_created_at 
    ON form_submissions(created_at);

-- ============================================================================
-- Constraints & Validation
-- ============================================================================
-- Note: SQLite has limited constraint support. Additional validation
-- is performed in the application layer via Go validators.

-- ============================================================================
