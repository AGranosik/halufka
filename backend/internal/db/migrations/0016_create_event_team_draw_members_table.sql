-- +goose Up
-- Members of a team draw (event types spec REQ-T021, REQ-T024, REQ-T027, REQ-T028, REQ-T030; section 6).
-- One row per selected person, with the team: 'A' or 'B' (REQ-T027). Unselected participants are not stored (section 6).
-- A person is in at most one team of a draw (REQ-T024; event_team_draw_members_draw_id_user_id_key).
-- The application checks, in the transaction of the draw, that every member is a current participant at the time of the draw,
-- and that the two teams have the same number of members, each half the team size (REQ-T021, REQ-T022, REQ-T024, REQ-T056).
-- A draw is a record of its moment: no row is changed or hard-deleted (REQ-T028, REQ-T030).
-- ON DELETE RESTRICT: users are soft-deleted, and draws are never hard-deleted (events REQ-E057).
CREATE TABLE event_team_draw_members (
    id      bigint GENERATED ALWAYS AS IDENTITY,
    draw_id bigint NOT NULL,
    user_id bigint NOT NULL,
    team    text NOT NULL,
    CONSTRAINT event_team_draw_members_pkey PRIMARY KEY (id),
    CONSTRAINT event_team_draw_members_draw_id_fkey FOREIGN KEY (draw_id) REFERENCES event_team_draws (id) ON DELETE RESTRICT,
    CONSTRAINT event_team_draw_members_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT event_team_draw_members_team_check CHECK (team IN ('A', 'B')),
    CONSTRAINT event_team_draw_members_draw_id_user_id_key UNIQUE (draw_id, user_id)
);

-- The unique index event_team_draw_members_draw_id_user_id_key leads with draw_id, so it serves the foreign key
-- event_team_draw_members_draw_id_fkey (the RESTRICT check) and the members of a draw. No separate draw_id index (plan decision C4).

-- Serves the foreign key event_team_draw_members_user_id_fkey (the RESTRICT check on users).
CREATE INDEX event_team_draw_members_user_id_idx ON event_team_draw_members (user_id);
