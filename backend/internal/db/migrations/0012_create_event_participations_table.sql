-- +goose Up
-- Event participations (REQ-E005, REQ-E021 to REQ-E027, REQ-E031, REQ-E032, REQ-E038, REQ-E057, REQ-E077, REQ-E079; section 6).
-- One row per join. A rejoin adds a new row, and an earlier row is never reused (REQ-E022).
-- A row is kept when its participation ends: the end sets ended_at and end_reason. No row is hard-deleted (REQ-E038).
-- role is creator or participant (section 6). The creator row is written in the same transaction as the event (REQ-E005).
-- end_reason is one of left, removed, room_left, room_removed, room_deleted, event_deleted, room_membership_ended (REQ-E077; room_membership_ended is the approved value of 2026-12-03). It is set exactly when ended_at is set.
-- ended_at is not before joined_at.
-- At most one active row per user and event (REQ-E023; event_participations_one_active_key).
-- At most one active creator row per event (REQ-E031, REQ-E079; event_participations_one_active_creator_key).
-- The seat maximum (REQ-E018, REQ-E019) is not a constraint here. It is kept by the transaction and the event lock of REQ-E080.
-- A soft-deleted account keeps its active row (REQ-E032); the application does not count it.
-- Every stored time is set from the application clock, with no database default (rooms ACCEPT-B10; section 6).
-- ON DELETE RESTRICT (REQ-E057).
CREATE TABLE event_participations (
    id         bigint GENERATED ALWAYS AS IDENTITY,
    event_id   bigint NOT NULL,
    user_id    bigint NOT NULL,
    role       text NOT NULL,
    joined_at  timestamptz NOT NULL,
    ended_at   timestamptz,
    end_reason text,
    CONSTRAINT event_participations_pkey PRIMARY KEY (id),
    CONSTRAINT event_participations_event_id_fkey FOREIGN KEY (event_id) REFERENCES events (id) ON DELETE RESTRICT,
    CONSTRAINT event_participations_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT event_participations_role_check CHECK (role IN ('creator', 'participant')),
    CONSTRAINT event_participations_end_reason_check CHECK (end_reason IN ('left', 'removed', 'room_left', 'room_removed', 'room_deleted', 'event_deleted', 'room_membership_ended')),
    CONSTRAINT event_participations_ended_check CHECK ((ended_at IS NULL) = (end_reason IS NULL)),
    CONSTRAINT event_participations_ended_at_check CHECK (ended_at IS NULL OR ended_at >= joined_at)
);

-- Serves the foreign key event_participations_event_id_fkey (the RESTRICT check, and the history of an event).
-- The partial indexes below cannot serve it, because the RESTRICT check reads every row of the event.
CREATE INDEX event_participations_event_id_idx ON event_participations (event_id);

-- Serves the foreign key event_participations_user_id_fkey (the RESTRICT check, and the events of one user).
CREATE INDEX event_participations_user_id_idx ON event_participations (user_id);

-- At most one active row per user and event (REQ-E023). Also serves the join and leave checks, which read the active row of one user.
CREATE UNIQUE INDEX event_participations_one_active_key ON event_participations (event_id, user_id) WHERE ended_at IS NULL;

-- At most one active creator row per event (REQ-E031, REQ-E079). Also serves the creator check of the change, delete and remove routes.
CREATE UNIQUE INDEX event_participations_one_active_creator_key ON event_participations (event_id) WHERE role = 'creator' AND ended_at IS NULL;
