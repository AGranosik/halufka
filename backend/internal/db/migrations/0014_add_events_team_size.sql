-- +goose Up
-- Team size of a football match (event types spec REQ-T015 to REQ-T019; section 6).
-- team_size is the number of players of both teams together. It is null for an event with no type. For a football match it is
-- not null, an even whole number from 2 to 50, and not above maximum_users (REQ-T016 to REQ-T018).
-- events_type_check (0013) allows only 'football_match' or null, so a type that is not null is a football match.
-- (type IS NULL) = (team_size IS NULL) is never null, so a row with no type and a team size is refused (REQ-T017).
-- The maximum_users part also refuses a change that lowers maximum_users below team_size (REQ-T018).
-- The application checks every one of these rules first and answers 400 validation_failed (REQ-T058); this check is the last guard.
-- Expand step only (REQ-058): nullable, no default. Existing events have type null and get team_size null, so the check holds (AC-T005).
-- This file needs 0013. A row with a type and no team_size would fail this check; no such row can exist,
-- because 0013 and 0014 run in the same migrate run, before the API starts.
ALTER TABLE events
    ADD COLUMN team_size integer,
    ADD CONSTRAINT events_team_size_check CHECK ((type IS NULL) = (team_size IS NULL)
        AND (team_size IS NULL OR (team_size BETWEEN 2 AND 50 AND team_size % 2 = 0 AND team_size <= maximum_users)));
