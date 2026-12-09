-- +goose Up
-- Match results of a football match (match results spec REQ-M020, REQ-M021, REQ-M030, REQ-M043, REQ-M044, REQ-M074; section 6).
-- One row per declaration, change or clear. Every row is kept; no row is changed or hard-deleted (REQ-M030, REQ-M043).
-- The current result of an event is its row with the highest id, if that row's winning_team is not null (REQ-M030).
-- The id is GENERATED ALWAYS AS IDENTITY with no CACHE option, as in 0011, 0012, 0015 and 0016, so ids are handed out in
-- insert order. A result inserts while it holds the event row lock (REQ-M074).
-- winning_team is 'A' or 'B'. Null means the result was cleared (REQ-M020, REQ-M030).
-- draw_id is the draw whose teams the result names. The application checks, in the transaction that holds the event row lock,
-- that the draw belongs to the event and is its latest draw (REQ-M021). No database rule checks that (section 6; plan decision C1 (a)).
-- declared_by_user_id is the user who declared, changed or cleared the result: stored, not shown (REQ-M050).
-- declared_at is set from the application clock after the event row lock is taken, with no database default.
-- It is not used to pick the current result (REQ-M074; rooms ACCEPT-B10).
-- Points are not stored: they are computed when read from the current results and the draw members (REQ-M044, AC-M013).
-- ON DELETE RESTRICT: events and users are soft-deleted, and draws are never hard-deleted (events REQ-E038, REQ-E057).
CREATE TABLE event_match_results (
    id                  bigint GENERATED ALWAYS AS IDENTITY,
    event_id            bigint NOT NULL,
    draw_id             bigint NOT NULL,
    winning_team        text,
    declared_by_user_id bigint NOT NULL,
    declared_at         timestamptz NOT NULL,
    CONSTRAINT event_match_results_pkey PRIMARY KEY (id),
    CONSTRAINT event_match_results_event_id_fkey FOREIGN KEY (event_id) REFERENCES events (id) ON DELETE RESTRICT,
    CONSTRAINT event_match_results_draw_id_fkey FOREIGN KEY (draw_id) REFERENCES event_team_draws (id) ON DELETE RESTRICT,
    CONSTRAINT event_match_results_declared_by_user_id_fkey FOREIGN KEY (declared_by_user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT event_match_results_winning_team_check CHECK (winning_team IN ('A', 'B'))
);

-- Serves the foreign key event_match_results_event_id_fkey (the RESTRICT check) and the current result of an event:
-- WHERE event_id = $1 ORDER BY id DESC LIMIT 1 reads one index entry (REQ-M030). The points of a room read it once per event (REQ-M042).
CREATE INDEX event_match_results_event_id_id_idx ON event_match_results (event_id, id);

-- Serves the foreign key event_match_results_draw_id_fkey (the RESTRICT check on draws).
CREATE INDEX event_match_results_draw_id_idx ON event_match_results (draw_id);

-- Serves the foreign key event_match_results_declared_by_user_id_fkey (the RESTRICT check on users).
CREATE INDEX event_match_results_declared_by_user_id_idx ON event_match_results (declared_by_user_id);
