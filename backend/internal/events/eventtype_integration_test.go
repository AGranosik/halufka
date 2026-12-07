//go:build integration

package events_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// matchStartsAt is the request time of the events that the integration tests create: one day
// after dbNow.
const matchStartsAt = "2026-12-04T10:00:00Z"

// createMatch creates a football match through svc and fails the test when it is refused.
func createMatch(t *testing.T, svc *events.Service, creator, roomID int64, maximum, teamSize int) events.Event {
	t.Helper()
	in := validMatch(maximum, teamSize)
	in.StartsAt = matchStartsAt
	ev, err := svc.Create(t.Context(), creator, roomID, in)
	if err != nil {
		t.Fatalf("Create of a football match: %v", err)
	}
	return ev
}

// storedKind returns the type and the team_size columns of eventID, as stored.
func storedKind(t *testing.T, pool *pgxpool.Pool, eventID int64) (*string, *int, int) {
	t.Helper()
	var eventType *string
	var teamSize *int
	var maximum int
	if err := pool.QueryRow(t.Context(), `SELECT type, team_size, maximum_users FROM events WHERE id = $1`, eventID).
		Scan(&eventType, &teamSize, &maximum); err != nil {
		t.Fatalf("reading event %d: %v", eventID, err)
	}
	return eventType, teamSize, maximum
}

// requireKind fails the test unless eventID stores the type, the team size and the maximum. An
// empty type and team size 0 stand for null.
func requireKind(t *testing.T, pool *pgxpool.Pool, eventID int64, wantType string, wantTeamSize, wantMaximum int) {
	t.Helper()
	eventType, teamSize, maximum := storedKind(t, pool, eventID)
	gotType, gotSize := "", 0
	if eventType != nil {
		gotType = *eventType
	}
	if teamSize != nil {
		gotSize = *teamSize
	}
	if (eventType == nil) != (wantType == "") || gotType != wantType || (teamSize == nil) != (wantTeamSize == 0) || gotSize != wantTeamSize || maximum != wantMaximum {
		t.Fatalf("event %d stores type %v, team size %v, maximum %d; want %q, %d, %d", eventID, eventType, teamSize, maximum, wantType, wantTeamSize, wantMaximum)
	}
}

// TestEventTypeOnPostgres covers REQ-T014 to REQ-T019 on the real tables: the type and the team
// size are stored and read back, an event with no type stores null for both, and every refusal
// of the team size comes from the service as validation_failed before the database check
// events_team_size_check can refuse the write.
func TestEventTypeOnPostgres(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 10)
	creator := insertUser(t, pool, 700)
	anna := insertUser(t, pool, 701)
	room := seedRoom(t, pool, "Types", creator, anna)
	svc := events.NewService(events.NewPostgresStore(pool), func() time.Time { return dbNow }, nil)

	t.Run("a football match and an event with no type are stored and read back with their kind (AC-T001, AC-T002)", func(t *testing.T) {
		t.Parallel()
		roomID := seedRoom(t, pool, "Kinds", creator, anna)
		match := createMatch(t, svc, creator, roomID, 4, 4)
		plainIn := validCreate()
		plainIn.StartsAt = "2026-12-04T11:00:00Z"
		plain, err := svc.Create(t.Context(), creator, roomID, plainIn)
		if err != nil {
			t.Fatalf("Create of an event with no type: %v", err)
		}
		requireKind(t, pool, match.ID, "football_match", 4, 4)
		requireKind(t, pool, plain.ID, "", 0, 5)

		list, err := svc.List(t.Context(), anna, roomID)
		if err != nil || len(list) != 2 {
			t.Fatalf("List = %+v, %v; want two events", list, err)
		}
		if list[0].Type != events.TypeFootballMatch || list[0].TeamSize != 4 || list[1].Type != events.TypeNone || list[1].TeamSize != 0 {
			t.Fatalf("List = %+v, want the football match with 4, then the event with no type", list)
		}
		page, err := svc.Page(t.Context(), anna, roomID, match.ID)
		if err != nil || page.Event.Type != events.TypeFootballMatch || page.Event.TeamSize != 4 || page.LatestDraw != nil {
			t.Fatalf("Page = %+v, %v; want the football match with 4 and no draw", page, err)
		}
		plainPage, err := svc.Page(t.Context(), anna, roomID, plain.ID)
		if err != nil || plainPage.Event.Type != events.TypeNone || plainPage.LatestDraw != nil {
			t.Fatalf("Page of the event with no type = %+v, %v; want no type and no draw", plainPage, err)
		}
	})

	t.Run("a create refused for its team size stores no event (AC-T028, AC-T029, AC-T031, AC-T032)", func(t *testing.T) {
		t.Parallel()
		roomID := seedRoom(t, pool, "Refused", creator)
		bad := []events.CreateInput{validMatch(4, 6), validMatch(50, 3), validMatch(50, 52)}
		noSize := validMatch(4, 4)
		noSize.TeamSize = nil
		plainWithSize := validCreate()
		plainWithSize.TeamSize = intPtr(4)
		for _, in := range append(bad, noSize, plainWithSize) {
			in.StartsAt = matchStartsAt
			if _, err := svc.Create(t.Context(), creator, roomID, in); !errors.Is(err, events.ErrValidation) {
				t.Fatalf("Create %+v error = %v, want ErrValidation", in, err)
			}
		}
		if n := countWhere(t, pool, `SELECT count(*) FROM events WHERE room_id = $1`, roomID); n != 0 {
			t.Fatalf("events after the refused creates = %d, want none", n)
		}
	})

	t.Run("the edit rules of the team size are checked before the write (AC-T032, AC-T033)", func(t *testing.T) {
		t.Parallel()
		match := createMatch(t, svc, creator, room, 6, 4)
		for _, in := range []events.EditInput{
			{MaximumUsers: intPtr(3)},
			{TeamSize: sentTeamSize(8)},
			{TeamSize: sentNull},
			{TeamSize: sentTeamSize(5)},
		} {
			if _, err := svc.Edit(t.Context(), creator, room, match.ID, in); !errors.Is(err, events.ErrValidation) {
				t.Fatalf("Edit %+v error = %v, want ErrValidation", in, err)
			}
			requireKind(t, pool, match.ID, "football_match", 4, 6)
		}
		got, err := svc.Edit(t.Context(), creator, room, match.ID, events.EditInput{MaximumUsers: intPtr(3), TeamSize: sentTeamSize(2)})
		if err != nil || got.MaximumUsers != 3 || got.TeamSize != 2 {
			t.Fatalf("Edit of the maximum to 3 and the team size to 2 = %+v, %v; want both saved", got, err)
		}
		requireKind(t, pool, match.ID, "football_match", 2, 3)
		if _, err := svc.Edit(t.Context(), creator, room, match.ID, events.EditInput{Name: strPtr("Renamed")}); err != nil {
			t.Fatalf("Edit of the name: %v", err)
		}
		requireKind(t, pool, match.ID, "football_match", 2, 3)
	})

	t.Run("an event with no type refuses a team size and keeps null (AC-T031)", func(t *testing.T) {
		t.Parallel()
		in := validCreate()
		in.StartsAt = matchStartsAt
		plain, err := svc.Create(t.Context(), creator, room, in)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if _, err := svc.Edit(t.Context(), creator, room, plain.ID, events.EditInput{TeamSize: sentTeamSize(4)}); !errors.Is(err, events.ErrValidation) {
			t.Fatalf("Edit with team size 4 error = %v, want ErrValidation", err)
		}
		if _, err := svc.Edit(t.Context(), creator, room, plain.ID, events.EditInput{TeamSize: sentNull, MaximumUsers: intPtr(7)}); err != nil {
			t.Fatalf("Edit with team size null: %v", err)
		}
		requireKind(t, pool, plain.ID, "", 0, 7)
	})
}
