-- +goose Up
-- Room invitation links (REQ-R011, REQ-R013 to REQ-R015, REQ-R049, REQ-R050 in part, REQ-R068, REQ-R070).
-- The table holds only the SHA-256 digest of the 32-byte token, never the token (REQ-R049). The digest is unique.
-- expires_at is created_at plus 7 days (REQ-R011). The interval is written as 168 hours, which is the same exact length in UTC.
-- revoked_at is set by a revoke (REQ-R013), by a new link that replaces this one (REQ-R015), and by a room delete (REQ-R051).
-- A link is active when revoked_at is null, expires_at is later than now, and the room is not deleted (section 6). The queries check the expiry and the room.
-- At most one unrevoked link per room (REQ-R015; room_invitations_one_unrevoked_key). The index cannot test now(),
-- so it also covers an expired link that has no revoked_at. The application must set revoked_at on the room's earlier
-- unrevoked links in the same transaction, before it inserts the new link; otherwise the insert is refused.
-- Rows are never hard-deleted (REQ-R070). Every stored time is set from the application clock, with no database default (ACCEPT-B10).
-- ON DELETE RESTRICT (REQ-R068).
CREATE TABLE room_invitations (
    id         bigint GENERATED ALWAYS AS IDENTITY,
    room_id    bigint NOT NULL,
    token_hash bytea NOT NULL,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    CONSTRAINT room_invitations_pkey PRIMARY KEY (id),
    CONSTRAINT room_invitations_room_id_fkey FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE RESTRICT,
    CONSTRAINT room_invitations_token_hash_key UNIQUE (token_hash),
    CONSTRAINT room_invitations_token_hash_check CHECK (octet_length(token_hash) = 32),
    CONSTRAINT room_invitations_expires_at_check CHECK (expires_at = created_at + interval '168 hours')
);

-- Serves the foreign key room_invitations_room_id_fkey (the RESTRICT check, and the links of a room).
CREATE INDEX room_invitations_room_id_idx ON room_invitations (room_id);

-- At most one unrevoked link per room (REQ-R013, REQ-R015). Also serves the lookup of the active link of a room.
CREATE UNIQUE INDEX room_invitations_one_unrevoked_key ON room_invitations (room_id) WHERE revoked_at IS NULL;
