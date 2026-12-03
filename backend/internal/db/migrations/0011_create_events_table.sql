-- +goose Up
-- Events in rooms (REQ-E001, REQ-E003, REQ-E007 to REQ-E014, REQ-E030, REQ-E038, REQ-E053 to REQ-E057; section 6).
-- An event is never hard-deleted (REQ-E038): an event delete sets deleted_at, and a room delete sets it on each of the room's events (REQ-E030).
-- There is no creator column. The creator is the user of the active participation row with role creator (section 6; OQ-E75 (ii)).
-- The name follows rooms_name_check (REQ-E008): the database checks the length, the spacing, the apostrophe and the NFC form;
-- the letter and digit classes are checked by the application. Names are not unique (REQ-E009).
-- starts_at is a timestamptz at minute precision (REQ-E010, REQ-E011). The minute rule is checked here as well as by the application.
-- maximum_users is a whole number from 2 to 50 (REQ-E013). It counts the creator's seat (REQ-E006).
-- Every stored time is set from the application clock, with no database default (rooms ACCEPT-B10; section 6).
-- ON DELETE RESTRICT (REQ-E057).
CREATE TABLE events (
    id            bigint GENERATED ALWAYS AS IDENTITY,
    room_id       bigint NOT NULL,
    name          text NOT NULL,
    starts_at     timestamptz NOT NULL,
    maximum_users integer NOT NULL,
    created_at    timestamptz NOT NULL,
    deleted_at    timestamptz,
    CONSTRAINT events_pkey PRIMARY KEY (id),
    CONSTRAINT events_room_id_fkey FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE RESTRICT,
    CONSTRAINT events_name_check CHECK (char_length(name) BETWEEN 1 AND 50
        AND name = btrim(name, ' ')
        AND strpos(name, '  ') = 0
        AND strpos(name, chr(8217)) = 0
        AND name IS NFC NORMALIZED),
    CONSTRAINT events_starts_at_check CHECK (date_trunc('minute', starts_at) = starts_at),
    CONSTRAINT events_maximum_users_check CHECK (maximum_users BETWEEN 2 AND 50)
);

-- Serves the foreign key events_room_id_fkey (the RESTRICT check) and the event list of a room in time order, then by ID (REQ-E040).
-- The list hides deleted events with a filter on deleted_at; the index is not partial, so the RESTRICT check can use it.
CREATE INDEX events_room_id_starts_at_id_idx ON events (room_id, starts_at, id);
