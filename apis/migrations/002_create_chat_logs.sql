-- ============================================================================
-- Migration 002: Create chat_logs Table
-- ============================================================================
-- Purpose:
--   Stores conversation history between users and the chat agent.
--   This enables conversation context retention and analytics.
--
-- Tables Created:
--   - chat_logs (Chat message records)
--
-- Indexes Created:
--   - idx_chat_logs_session_id (Quick lookup by conversation)
--   - idx_chat_logs_created_at (Time-based queries)
--
-- Dependencies: None (Independent table)
-- Rollback: DROP TABLE IF EXISTS chat_logs;
-- ============================================================================

CREATE TABLE IF NOT EXISTS chat_logs (
    -- Primary Identifiers
    id TEXT PRIMARY KEY,
    session_id TEXT NOT NULL,
    
    -- Message Content
    actor TEXT NOT NULL,              -- 'user' or 'assistant'
    message TEXT NOT NULL,
    
    -- Audit Trail
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- ============================================================================
-- Indexes
-- ============================================================================
-- Optimize queries for:
-- 1. Finding all messages in a conversation (session_id lookup)
-- 2. Queries filtered by creation date (recent conversations, date ranges)

CREATE INDEX IF NOT EXISTS idx_chat_logs_session_id 
    ON chat_logs(session_id);

CREATE INDEX IF NOT EXISTS idx_chat_logs_created_at 
    ON chat_logs(created_at);

-- ============================================================================
-- Constraints & Validation
-- ============================================================================
-- Actor Validation:
--   actor should be one of: 'user', 'assistant'
--   Additional validation performed in the application layer.

-- ============================================================================
