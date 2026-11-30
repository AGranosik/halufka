-- +goose Up
-- Room memberships (REQ-R004, REQ-R005, REQ-R031 in part, REQ-R068 to REQ-R070, REQ-R077).
-- One row per join. A rejoin adds a new row, and an earlier row is never reused (REQ-R077).
-- A row is kept when its membership ends: the end sets ended_at and end_reason (REQ-R069). No row is hard-deleted (REQ-R070).
-- end_reason is one of left, removed, room_deleted, and it is set exactly when ended_at is set.
-- role is creator or member (REQ-R005). Each room has exactly one creator row (REQ-R004; ACCEPT-B9; ANSWER-R76).
-- The database enforces at most one creator row per room, over all rows, ended or not (room_memberships_one_creator_key).
-- The creator row must match rooms.creator_user_id; that check is made in the same transaction as the room create, not here.
-- At most one active row per user and room (REQ-R077; room_memberships_one_active_key).
-- There is no seat lock: the member cap (REQ-R025) and the room cap (REQ-R026) are checked by the application, without a lock (REQ-R057).
-- A concurrent overshoot of a cap is accepted for v1, so no database rule counts members.
-- Every stored time is set from the application clock, with no database default (ACCEPT-B10).
-- ON DELETE RESTRICT: users are soft-deleted, so no hard-delete path exists (REQ-R068).
CREATE TABLE room_memberships (
    id         bigint GENERATED ALWAYS AS IDENTITY,
    room_id    bigint NOT NULL,
    user_id    bigint NOT NULL,
    role       text NOT NULL,
    joined_at  timestamptz NOT NULL,
    ended_at   timestamptz,
    end_reason text,
    CONSTRAINT room_memberships_pkey PRIMARY KEY (id),
    CONSTRAINT room_memberships_room_id_fkey FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE RESTRICT,
    CONSTRAINT room_memberships_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT room_memberships_role_check CHECK (role IN ('creator', 'member')),
    CONSTRAINT room_memberships_end_reason_check CHECK (end_reason IN ('left', 'removed', 'room_deleted')),
    CONSTRAINT room_memberships_ended_check CHECK ((ended_at IS NULL) = (end_reason IS NULL))
);

-- Serves the foreign key room_memberships_room_id_fkey (the RESTRICT check, and the history of a room).
CREATE INDEX room_memberships_room_id_idx ON room_memberships (room_id);

-- Serves the foreign key room_memberships_user_id_fkey, and the rooms list and the room count of one user.
CREATE INDEX room_memberships_user_id_idx ON room_memberships (user_id);

-- At most one active row per user and room (REQ-R077). Also serves the member list of a room (active rows only) and the join check.
CREATE UNIQUE INDEX room_memberships_one_active_key ON room_memberships (room_id, user_id) WHERE ended_at IS NULL;

-- At most one creator row per room, over all rows (ACCEPT-B9). Also serves the creator lookup of a room.
CREATE UNIQUE INDEX room_memberships_one_creator_key ON room_memberships (room_id) WHERE role = 'creator';
