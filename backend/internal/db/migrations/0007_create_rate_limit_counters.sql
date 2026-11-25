-- +goose Up
-- Fixed-window failure counters for rate limiting (REQ-027): one row per endpoint and client IP.
-- window_start is the first failed attempt of the current 15-minute window; failures counts within it.
-- Counters are kept in PostgreSQL so every API replica shares them.
-- A row whose window has ended counts as zero: the next failure starts a new window.
-- Stale rows can be deleted at any time without changing any decision.
CREATE TABLE rate_limit_counters (
    endpoint     text NOT NULL,
    client_ip    inet NOT NULL,
    window_start timestamptz NOT NULL,
    failures     integer NOT NULL DEFAULT 0,
    CONSTRAINT rate_limit_counters_pkey PRIMARY KEY (endpoint, client_ip),
    CONSTRAINT rate_limit_counters_endpoint_check CHECK (endpoint IN ('login', 'register', 'reset_check', 'reset_complete')),
    CONSTRAINT rate_limit_counters_failures_check CHECK (failures >= 0)
);
