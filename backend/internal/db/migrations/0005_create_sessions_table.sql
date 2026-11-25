-- +goose Up
-- Login sessions (REQ-032, REQ-033, REQ-057). The browser holds the random token; the table holds only its SHA-256 digest (32 bytes).
-- Lifetime rules are applied by the queries, not stored: 30 days from created_at (absolute),
-- 7 days from last_seen_at (idle). A session row is deleted when it ends.
-- ON DELETE RESTRICT: users are soft-deleted, so no hard-delete path exists (plan C3).
CREATE TABLE sessions (
    token_hash   bytea NOT NULL,
    user_id      bigint NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT sessions_pkey PRIMARY KEY (token_hash),
    CONSTRAINT sessions_token_hash_check CHECK (octet_length(token_hash) = 32),
    CONSTRAINT sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT sessions_last_seen_check CHECK (last_seen_at >= created_at)
);

-- Serves the foreign key: ending all sessions of a user (reset start or completion, deletion).
CREATE INDEX sessions_user_id_idx ON sessions (user_id);
