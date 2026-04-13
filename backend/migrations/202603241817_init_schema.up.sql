-- ============================================================
-- Migration
-- ============================================================

-- ── Table principale ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS users (
    user_id        VARCHAR       NOT NULL,
    last_seen      TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_user_id ON users (user_id);