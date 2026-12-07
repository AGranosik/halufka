-- +goose Up
-- Event type (event types spec REQ-T001, REQ-T002, REQ-T010 to REQ-T014; section 6).
-- type is 'football_match' or null. Null means an event with no type, which follows docs/spec/events.md unchanged (REQ-T010).
-- events_type_check allows only the one type of this version (REQ-T002). A null type passes the check.
-- Expand step only (REQ-058): the column is nullable with no default, so every existing event gets null and keeps
-- every other field (REQ-T012; AC-T005). A nullable column with no default changes only the catalog; the table is not rewritten.
-- The ALTER holds an ACCESS EXCLUSIVE lock on events while the CHECK reads the rows; the migrate service runs before the API starts.
-- The type cannot be changed after the create (REQ-T011). The application checks that rule; there is no trigger (plan decision C4).
ALTER TABLE events
    ADD COLUMN type text,
    ADD CONSTRAINT events_type_check CHECK (type IN ('football_match'));
