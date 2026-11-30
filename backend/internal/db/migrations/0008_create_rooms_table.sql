-- +goose Up
-- Rooms (REQ-R001, REQ-R020 to REQ-R022, REQ-R024, REQ-R037, REQ-R038, REQ-R042, REQ-R068, REQ-R070, REQ-R075 in part).
-- A room is never hard-deleted (REQ-R051, REQ-R070): a room delete sets deleted_at and keeps the row.
-- The name is stored in NFC with single inner spaces, no leading or trailing space, and the apostrophe as U+0027 (REQ-R021, REQ-R075).
-- The database checks the length, the spacing, the apostrophe and the NFC form. The allowed letters and digits are checked by the application (REQ-R023; checkpoint 2 ACCEPT-B2).
-- Names are not unique (REQ-R024). They are compared with the default collation; the list order uses halufka_ci_ai in the query (REQ-R061).
-- Every stored time is set from the application clock, with no database default (checkpoint 2 ACCEPT-B10).
-- ON DELETE RESTRICT: users are soft-deleted, so no hard-delete path exists (REQ-R068).
CREATE TABLE rooms (
    id              bigint GENERATED ALWAYS AS IDENTITY,
    name            text NOT NULL,
    creator_user_id bigint NOT NULL,
    created_at      timestamptz NOT NULL,
    deleted_at      timestamptz,
    CONSTRAINT rooms_pkey PRIMARY KEY (id),
    CONSTRAINT rooms_name_check CHECK (char_length(name) BETWEEN 1 AND 50
        AND name = btrim(name, ' ')
        AND strpos(name, '  ') = 0
        AND strpos(name, chr(8217)) = 0
        AND name IS NFC NORMALIZED),
    CONSTRAINT rooms_creator_user_id_fkey FOREIGN KEY (creator_user_id) REFERENCES users (id) ON DELETE RESTRICT
);

-- Serves the foreign key rooms_creator_user_id_fkey (the RESTRICT check and the rooms of one creator).
CREATE INDEX rooms_creator_user_id_idx ON rooms (creator_user_id);
