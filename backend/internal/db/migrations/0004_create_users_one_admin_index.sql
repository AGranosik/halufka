-- +goose Up
-- One admin account (REQ-015). A partial unique index over the admin rows only:
-- a second row with is_admin = true violates users_one_admin_key.
-- Plain CREATE: users was created in 0003 and is empty, so CONCURRENTLY would add nothing.
CREATE UNIQUE INDEX users_one_admin_key ON users (is_admin) WHERE is_admin;
