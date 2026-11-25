-- +goose Up
-- Open admin-started password reset, one per user (REQ-021, REQ-025, REQ-047, REQ-048).
-- user_id is the primary key: starting a second reset replaces the row (INSERT ... ON CONFLICT (user_id)).
-- The link carries a random token; only its SHA-256 digest (32 bytes) is stored.
-- A completed or cancelled reset deletes its row. The row's primary key index also serves the foreign key.
-- ON DELETE RESTRICT (plan C3).
CREATE TABLE password_resets (
    user_id    bigint NOT NULL,
    token_hash bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT password_resets_pkey PRIMARY KEY (user_id),
    CONSTRAINT password_resets_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT password_resets_token_hash_key UNIQUE (token_hash),
    CONSTRAINT password_resets_token_hash_check CHECK (octet_length(token_hash) = 32)
);
