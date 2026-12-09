//go:build integration

package events_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// storedResult is a row of event_match_results as the tests read it back. team is nil for a clear.
type storedResult struct {
	id         int64
	drawID     int64
	team       *string
	declaredBy int64
	declaredAt time.Time
}

// resultsOn returns the stored result rows of eventID, in ID order.
func resultsOn(t *testing.T, pool *pgxpool.Pool, eventID int64) []storedResult {
	t.Helper()
	rows, err := pool.Query(t.Context(),
		`SELECT id, draw_id, winning_team, declared_by_user_id, declared_at FROM event_match_results WHERE event_id = $1 ORDER BY id`, eventID)
	if err != nil {
		t.Fatalf("reading results: %v", err)
	}
	defer rows.Close()
	var out []storedResult
	for rows.Next() {
		var r storedResult
		if err := rows.Scan(&r.id, &r.drawID, &r.team, &r.declaredBy, &r.declaredAt); err != nil {
			t.Fatalf("scanning result: %v", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("reading results: %v", err)
	}
	return out
}

// pointsMap returns the points of each listed user.
func pointsMap(list []events.MemberPoints) map[int64]int {
	out := map[int64]int{}
	for _, p := range list {
		out[p.UserID] = p.Points
	}
	return out
}

// readPoints returns the points list of roomID from the store.
func readPoints(t *testing.T, s *events.PostgresStore, roomID int64) []events.MemberPoints {
	t.Helper()
	var out []events.MemberPoints
	inTx(t, s, func(tx events.Tx) error {
		var err error
		out, err = tx.Points(t.Context(), roomID)
		return err
	})
	return out
}

// requirePoints fails the test unless the points list of roomID is exactly want, in order: each
// entry a user ID and its points.
func requirePoints(t *testing.T, s *events.PostgresStore, roomID int64, want ...[2]int64) {
	t.Helper()
	got := readPoints(t, s, roomID)
	var pairs [][2]int64
	for _, p := range got {
		pairs = append(pairs, [2]int64{p.UserID, int64(p.Points)})
	}
	if !slices.Equal(pairs, want) {
		t.Fatalf("points of room %d = %v, want %v ([user ID, points])", roomID, pairs, want)
	}
}

// storeDraw stores a draw of eventID by drawnBy with the two teams through the store, and returns
// its ID.
func storeDraw(t *testing.T, s *events.PostgresStore, eventID, drawnBy int64, teamA, teamB []int64) int64 {
	t.Helper()
	var id int64
	inTx(t, s, func(tx events.Tx) error {
		var err error
		id, err = tx.InsertDraw(t.Context(), events.NewDraw{EventID: eventID, DrawnBy: drawnBy, DrawnAt: dbNow, TeamA: teamA, TeamB: teamB})
		return err
	})
	return id
}

// storeResult stores a result row of eventID for drawID through the store, and returns its ID. An
// empty team is a clear.
func storeResult(t *testing.T, s *events.PostgresStore, eventID, drawID, by int64, team events.Team) int64 {
	t.Helper()
	var id int64
	inTx(t, s, func(tx events.Tx) error {
		var err error
		id, err = tx.InsertResult(t.Context(), events.NewResult{EventID: eventID, DrawID: drawID, WinningTeam: team, DeclaredBy: by, DeclaredAt: dbNow})
		return err
	})
	return id
}

// TestResultRowsOnPostgres covers LatestResult and InsertResult on the table of migration 0017
// (REQ-M030): rising IDs, the row with the highest ID is the latest, a clear has no team, and the
// time is kept as given, in UTC.
func TestResultRowsOnPostgres(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 4)
	s := events.NewPostgresStore(pool)
	creator := insertUser(t, pool, 2000)
	anna := insertUser(t, pool, 2001)
	room := seedRoom(t, pool, "Results", creator, anna)
	svc := events.NewService(s, func() time.Time { return dbNow }, nil)
	match := createMatch(t, svc, creator, room, 4, 2)
	draw := storeDraw(t, s, match.ID, creator, []int64{creator}, []int64{anna})

	inTx(t, s, func(tx events.Tx) error {
		if _, err := tx.LatestResult(t.Context(), match.ID); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("LatestResult with no row error = %v, want ErrNotFound", err)
		}
		return nil
	})

	declaredAt := dbNow.Add(90*time.Minute + 1500*time.Millisecond)
	var first, clear int64
	inTx(t, s, func(tx events.Tx) error {
		var err error
		if first, err = tx.InsertResult(t.Context(), events.NewResult{EventID: match.ID, DrawID: draw, WinningTeam: events.TeamB, DeclaredBy: creator, DeclaredAt: declaredAt}); err != nil {
			return err
		}
		got, err := tx.LatestResult(t.Context(), match.ID)
		if err != nil || got.ID != first || got.DrawID != draw || got.WinningTeam != events.TeamB || !got.DeclaredAt.Equal(declaredAt) || got.DeclaredAt.Location() != time.UTC {
			t.Fatalf("LatestResult = %+v, %v; want row %d of team B at %v in UTC", got, err, first, declaredAt)
		}
		clear, err = tx.InsertResult(t.Context(), events.NewResult{EventID: match.ID, DrawID: draw, DeclaredBy: creator, DeclaredAt: declaredAt})
		return err
	})
	if clear <= first {
		t.Fatalf("clear ID %d, want above %d", clear, first)
	}
	inTx(t, s, func(tx events.Tx) error {
		got, err := tx.LatestResult(t.Context(), match.ID)
		if err != nil || got.ID != clear || got.WinningTeam != "" {
			t.Fatalf("LatestResult after the clear = %+v, %v; want row %d with no team", got, err, clear)
		}
		return nil
	})
	rows := resultsOn(t, pool, match.ID)
	if len(rows) != 2 || rows[0].team == nil || *rows[0].team != "B" || rows[1].team != nil || rows[1].declaredBy != creator {
		t.Fatalf("stored rows = %+v, want team B, then a clear with a null team, both by the creator", rows)
	}

	t.Run("the database refuses a result of a missing draw", func(t *testing.T) {
		err := s.InTx(t.Context(), func(tx events.Tx) error {
			_, err := tx.InsertResult(t.Context(), events.NewResult{EventID: match.ID, DrawID: draw + 1000, WinningTeam: events.TeamA, DeclaredBy: creator, DeclaredAt: dbNow})
			return err
		})
		if err == nil {
			t.Fatal("a result of a missing draw was stored")
		}
	})
}

// TestPointsOnPostgres covers the points SQL (REQ-M040 to REQ-M045, REQ-M051, REQ-M052) on the real
// tables. Each case has its own room and accounts.
func TestPointsOnPostgres(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 10)
	s := events.NewPostgresStore(pool)
	svc := events.NewService(s, func() time.Time { return dbNow }, nil)

	// room returns a room with a creator and n members, and a football match of the creator with
	// maximum 6 and team size 4 that every member joined.
	room := func(t *testing.T, base, n int) (roomID, matchID int64, users []int64) {
		t.Helper()
		creator := insertUser(t, pool, base)
		for i := 1; i <= n; i++ {
			users = append(users, insertUser(t, pool, base+i))
		}
		roomID = seedRoom(t, pool, "Points", creator, users...)
		match := createMatch(t, svc, creator, roomID, 6, 4)
		joinAll(t, svc, roomID, match.ID, users...)
		return roomID, match.ID, append([]int64{creator}, users...)
	}

	t.Run("a room with no result lists every active member with 0, by name and surname in the collation, then user ID (AC-M014, REQ-M052)", func(t *testing.T) {
		t.Parallel()
		zoe := insertNamedUser(t, pool, 100, "Zoe", "Creator")
		adam := insertNamedUser(t, pool, 101, "adam", "Young")
		emile := insertNamedUser(t, pool, 102, "Émile", "Zed")
		eveAdams := insertNamedUser(t, pool, 103, "Eve", "Adams")
		eveBrown := insertNamedUser(t, pool, 104, "eve", "Brown")
		roomID := seedRoom(t, pool, "Names", zoe, eveBrown, emile, adam, eveAdams)

		requirePoints(t, s, roomID, [2]int64{adam, 0}, [2]int64{emile, 0}, [2]int64{eveAdams, 0}, [2]int64{eveBrown, 0}, [2]int64{zoe, 0})
		got := readPoints(t, s, roomID)
		if row := got[1]; row.Login != "named"+letters(102) || row.Name != "Émile" || row.Surname != "Zed" {
			t.Fatalf("row = %+v, want the stored login, name and surname", row)
		}
	})

	t.Run("the players of the winning team of the result's draw get 1; the losing team and a participant in no team get 0 (AC-M010, REQ-M040, REQ-M041)", func(t *testing.T) {
		t.Parallel()
		roomID, match, u := room(t, 3000, 4)
		draw := storeDraw(t, s, match, u[0], []int64{u[0], u[1]}, []int64{u[2], u[3]})
		storeResult(t, s, match, draw, u[0], events.TeamA)

		got := pointsMap(readPoints(t, s, roomID))
		want := map[int64]int{u[0]: 1, u[1]: 1, u[2]: 0, u[3]: 0, u[4]: 0}
		if len(got) != len(want) {
			t.Fatalf("points = %v, want %v", got, want)
		}
		for id, p := range want {
			if got[id] != p {
				t.Fatalf("points = %v, want %v", got, want)
			}
		}
	})

	t.Run("only the latest row counts: a change moves the point, and a clear removes it (AC-M009, REQ-M030, REQ-M044)", func(t *testing.T) {
		t.Parallel()
		roomID, match, u := room(t, 3100, 1)
		draw := storeDraw(t, s, match, u[0], []int64{u[0]}, []int64{u[1]})
		storeResult(t, s, match, draw, u[0], events.TeamA)
		if got := pointsMap(readPoints(t, s, roomID)); got[u[0]] != 1 || got[u[1]] != 0 {
			t.Fatalf("points after A = %v, want the creator with 1", got)
		}
		storeResult(t, s, match, draw, u[0], events.TeamB)
		if got := pointsMap(readPoints(t, s, roomID)); got[u[0]] != 0 || got[u[1]] != 1 {
			t.Fatalf("points after B = %v, want the member with 1", got)
		}
		storeResult(t, s, match, draw, u[0], "")
		if got := pointsMap(readPoints(t, s, roomID)); got[u[0]] != 0 || got[u[1]] != 0 {
			t.Fatalf("points after the clear = %v, want 0 for both", got)
		}
	})

	t.Run("the teams of an earlier draw get nothing; the result's draw counts", func(t *testing.T) {
		t.Parallel()
		roomID, match, u := room(t, 3200, 1)
		storeDraw(t, s, match, u[0], []int64{u[0]}, []int64{u[1]})
		latest := storeDraw(t, s, match, u[0], []int64{u[1]}, []int64{u[0]})
		storeResult(t, s, match, latest, u[0], events.TeamA)

		requirePoints(t, s, roomID, [2]int64{u[1], 1}, [2]int64{u[0], 0})
	})

	t.Run("a deleted match does not count, and its rows are kept (AC-M012, REQ-M043)", func(t *testing.T) {
		t.Parallel()
		roomID, match, u := room(t, 3300, 1)
		draw := storeDraw(t, s, match, u[0], []int64{u[0]}, []int64{u[1]})
		storeResult(t, s, match, draw, u[0], events.TeamA)
		if err := svc.Delete(t.Context(), u[0], roomID, match); err != nil {
			t.Fatalf("Delete: %v", err)
		}

		if got := pointsMap(readPoints(t, s, roomID)); got[u[0]] != 0 || len(got) != 2 {
			t.Fatalf("points after the delete = %v, want both members with 0", got)
		}
		if rows := resultsOn(t, pool, match); len(rows) != 1 {
			t.Fatalf("result rows after the delete = %d, want the row kept", len(rows))
		}
	})

	t.Run("points add up per room: a win in another room does not count here (AC-M011, REQ-M042)", func(t *testing.T) {
		t.Parallel()
		roomR, matchR, u := room(t, 3400, 1)
		roomS := seedRoom(t, pool, "Other", u[0], u[1])
		matchS := createMatch(t, svc, u[0], roomS, 4, 2)
		joinAll(t, svc, roomS, matchS.ID, u[1])
		storeResult(t, s, matchR, storeDraw(t, s, matchR, u[0], []int64{u[1]}, []int64{u[0]}), u[0], events.TeamA)
		second := createMatch(t, svc, u[0], roomR, 4, 2)
		joinAll(t, svc, roomR, second.ID, u[1])
		storeResult(t, s, second.ID, storeDraw(t, s, second.ID, u[0], []int64{u[0]}, []int64{u[1]}), u[0], events.TeamB)
		storeResult(t, s, matchS.ID, storeDraw(t, s, matchS.ID, u[0], []int64{u[1]}, []int64{u[0]}), u[0], events.TeamA)

		if got := pointsMap(readPoints(t, s, roomR)); got[u[1]] != 2 || got[u[0]] != 0 {
			t.Fatalf("points of room R = %v, want the member with 2", got)
		}
		if got := pointsMap(readPoints(t, s, roomS)); got[u[1]] != 1 || got[u[0]] != 0 {
			t.Fatalf("points of room S = %v, want the member with 1", got)
		}
	})

	t.Run("a player who left the event keeps the point (REQ-M040)", func(t *testing.T) {
		t.Parallel()
		roomID, match, u := room(t, 3500, 1)
		draw := storeDraw(t, s, match, u[0], []int64{u[1]}, []int64{u[0]})
		storeResult(t, s, match, draw, u[0], events.TeamA)
		if err := svc.Leave(t.Context(), u[1], roomID, match); err != nil {
			t.Fatalf("Leave: %v", err)
		}

		requirePoints(t, s, roomID, [2]int64{u[1], 1}, [2]int64{u[0], 0})
	})

	t.Run("a soft-deleted account is not listed, and the others keep their points (AC-M014, REQ-M051)", func(t *testing.T) {
		t.Parallel()
		roomID, match, u := room(t, 3600, 2)
		draw := storeDraw(t, s, match, u[0], []int64{u[1], u[2]}, []int64{u[0]})
		storeResult(t, s, match, draw, u[0], events.TeamA)
		softDeleteUser(t, pool, u[1])

		requirePoints(t, s, roomID, [2]int64{u[2], 1}, [2]int64{u[0], 0})
	})

	t.Run("a former member is not listed; after a rejoin the member is listed with the points (AC-M010, REQ-M051)", func(t *testing.T) {
		t.Parallel()
		roomID, match, u := room(t, 3700, 2)
		draw := storeDraw(t, s, match, u[0], []int64{u[1]}, []int64{u[2]})
		storeResult(t, s, match, draw, u[0], events.TeamA)
		endMembership(t, pool, roomID, u[1], dbNow)

		requirePoints(t, s, roomID, [2]int64{u[0], 0}, [2]int64{u[2], 0})
		insertMembership(t, pool, roomID, u[1], dbNow.Add(time.Minute), nil)
		requirePoints(t, s, roomID, [2]int64{u[1], 1}, [2]int64{u[0], 0}, [2]int64{u[2], 0})
	})

	t.Run("a result row on an event with no type does not count", func(t *testing.T) {
		t.Parallel()
		creator := insertUser(t, pool, 3800)
		anna := insertUser(t, pool, 3801)
		roomID := seedRoom(t, pool, "Plain", creator, anna)
		plain := insertEventRow(t, pool, roomID, "Plain")
		draw := storeDraw(t, s, plain, creator, []int64{anna}, []int64{creator})
		storeResult(t, s, plain, draw, creator, events.TeamA)

		requirePoints(t, s, roomID, [2]int64{creator, 0}, [2]int64{anna, 0})
	})

	t.Run("a deleted room lists nobody", func(t *testing.T) {
		t.Parallel()
		roomID, _, _ := room(t, 3900, 1)
		if _, err := pool.Exec(t.Context(), `UPDATE rooms SET deleted_at = now() WHERE id = $1`, roomID); err != nil {
			t.Fatalf("delete room: %v", err)
		}
		if got := readPoints(t, s, roomID); len(got) != 0 {
			t.Fatalf("points of a deleted room = %+v, want none", got)
		}
	})
}
