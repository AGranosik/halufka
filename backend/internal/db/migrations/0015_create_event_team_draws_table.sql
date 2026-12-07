-- +goose Up
-- Team draws of a football match (event types spec REQ-T020 to REQ-T031, REQ-T056; section 6).
-- One row per draw. Every draw is kept; no row is changed or hard-deleted (REQ-T029, REQ-T031).
-- The latest draw of an event is its row with the highest id (REQ-T029). The id is GENERATED ALWAYS AS IDENTITY with no
-- CACHE option, as in 0011 and 0012, so ids are handed out in insert order. A draw inserts while it holds the event row lock (REQ-T056).
-- drawn_by_user_id is the user who ran the draw: stored, not shown (REQ-T032).
-- drawn_at is set from the application clock after the event row lock is taken, with no database default.
-- It is for display only (REQ-T029; rooms ACCEPT-B10).
-- A draw stores no team size: its size is the number of its member rows (0016).
-- The application checks that the event is a football match, that the caller is its creator, and that the two teams have the
-- same number of members, each half the team size (REQ-T020, REQ-T022, REQ-T024, REQ-T054). No database rule counts rows.
-- ON DELETE RESTRICT: events and users are soft-deleted (events REQ-E038, REQ-E057).
CREATE TABLE event_team_draws (
    id               bigint GENERATED ALWAYS AS IDENTITY,
    event_id         bigint NOT NULL,
    drawn_by_user_id bigint NOT NULL,
    drawn_at         timestamptz NOT NULL,
    CONSTRAINT event_team_draws_pkey PRIMARY KEY (id),
    CONSTRAINT event_team_draws_event_id_fkey FOREIGN KEY (event_id) REFERENCES events (id) ON DELETE RESTRICT,
    CONSTRAINT event_team_draws_drawn_by_user_id_fkey FOREIGN KEY (drawn_by_user_id) REFERENCES users (id) ON DELETE RESTRICT
);

-- Serves the foreign key event_team_draws_event_id_fkey (the RESTRICT check) and the latest draw of an event:
-- WHERE event_id = $1 ORDER BY id DESC LIMIT 1 reads one index entry (REQ-T029, REQ-T052).
CREATE INDEX event_team_draws_event_id_id_idx ON event_team_draws (event_id, id);

-- Serves the foreign key event_team_draws_drawn_by_user_id_fkey (the RESTRICT check on users).
CREATE INDEX event_team_draws_drawn_by_user_id_idx ON event_team_draws (drawn_by_user_id);
