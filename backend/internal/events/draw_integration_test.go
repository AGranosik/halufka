//go:build integration

package events_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// storedDraw is a row of event_team_draws as the tests read it back.
type storedDraw struct {
	id      int64
	drawnBy int64
	drawnAt time.Time
}

// drawsOn returns the stored draws of eventID, in ID order.
func drawsOn(t *testing.T, pool *pgxpool.Pool, eventID int64) []storedDraw {
	t.Helper()
	rows, err := pool.Query(t.Context(),
		`SELECT id, drawn_by_user_id, drawn_at FROM event_team_draws WHERE event_id = $1 ORDER BY id`, eventID)
	if err != nil {
		t.Fatalf("reading draws: %v", err)
	}
	defer rows.Close()
	var out []storedDraw
	for rows.Next() {
		var d storedDraw
		if err := rows.Scan(&d.id, &d.drawnBy, &d.drawnAt); err != nil {
			t.Fatalf("scanning draw: %v", err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("reading draws: %v", err)
	}
	return out
}

// storedTeams returns the user IDs of each team of drawID as stored, every member row counted,
// soft-deleted accounts included, each team sorted by user ID.
func storedTeams(t *testing.T, pool *pgxpool.Pool, drawID int64) (a, b []int64) {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT team, user_id FROM event_team_draw_members WHERE draw_id = $1 ORDER BY user_id`, drawID)
	if err != nil {
		t.Fatalf("reading draw members: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var team string
		var u int64
		if err := rows.Scan(&team, &u); err != nil {
			t.Fatalf("scanning draw member: %v", err)
		}
		if team == "A" {
			a = append(a, u)
		} else {
			b = append(b, u)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("reading draw members: %v", err)
	}
	return a, b
}

// sortedIDs returns the user IDs of a drawn team, sorted.
func sortedIDs(team []events.DrawMember) []int64 {
	ids := memberIDs(team)
	slices.Sort(ids)
	return ids
}

// joinAll makes each user join eventID through svc, and fails the test on a refusal.
func joinAll(t *testing.T, svc *events.Service, roomID, eventID int64, users ...int64) {
	t.Helper()
	for _, u := range users {
		if res, err := svc.Join(t.Context(), u, roomID, eventID); err != nil || !res.Joined {
			t.Fatalf("Join of %d = %+v, %v; want joined", u, res, err)
		}
	}
}

// insertNamedUser adds an active account with the name and surname, and returns its ID.
func insertNamedUser(t *testing.T, pool *pgxpool.Pool, n int, name, surname string) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(t.Context(),
		`INSERT INTO users (login, name, surname, password_hash) VALUES ($1, $2, $3, $4) RETURNING id`,
		"named"+letters(n), name, surname,
		"$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNoaGFzaA",
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert user %s %s: %v", name, surname, err)
	}
	return id
}

// TestDrawOnPostgres covers EV9 and latestDraw of EV3 on the real tables (REQ-T020 to REQ-T031).
func TestDrawOnPostgres(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 10)
	creator := insertUser(t, pool, 800)
	anna := insertUser(t, pool, 801)
	ben := insertUser(t, pool, 802)
	cara := insertUser(t, pool, 803)
	dan := insertUser(t, pool, 804)
	outsider := insertUser(t, pool, 805)
	room := seedRoom(t, pool, "Draws", creator, anna, ben, cara, dan, outsider)
	drawnAt := dbNow.Add(90*time.Minute + 1500*time.Millisecond)
	svc := events.NewService(events.NewPostgresStore(pool), func() time.Time { return drawnAt }, nil)

	t.Run("a draw of 4 of 5 participants is stored with two teams of 2, read back as the page shows it, and a second draw becomes the latest (AC-T006, AC-T012, AC-T030)", func(t *testing.T) {
		t.Parallel()
		match := createMatch(t, svc, creator, room, 6, 4)
		joinAll(t, svc, room, match.ID, anna, ben, cara, dan)
		selected := []int64{creator, anna, ben, cara}

		got, err := svc.Draw(t.Context(), creator, room, match.ID, drawOf(selected...))
		if err != nil {
			t.Fatalf("Draw: %v", err)
		}
		requireSplit(t, selected, memberIDs(got.TeamA), memberIDs(got.TeamB))
		stored := drawsOn(t, pool, match.ID)
		if len(stored) != 1 || stored[0].id != got.ID || stored[0].drawnBy != creator || !stored[0].drawnAt.Equal(drawnAt) {
			t.Fatalf("stored draws = %+v, want draw %d by the creator at %v", stored, got.ID, drawnAt)
		}
		if !got.DrawnAt.Equal(drawnAt) || got.DrawnAt.Location() != time.UTC {
			t.Fatalf("DrawnAt = %v, want %v in UTC", got.DrawnAt, drawnAt)
		}
		a, b := storedTeams(t, pool, got.ID)
		if !slices.Equal(a, sortedIDs(got.TeamA)) || !slices.Equal(b, sortedIDs(got.TeamB)) || len(a) != 2 || len(b) != 2 {
			t.Fatalf("stored teams %v and %v, answered %v and %v; want the same two teams of 2", a, b, sortedIDs(got.TeamA), sortedIDs(got.TeamB))
		}
		for _, m := range slices.Concat(got.TeamA, got.TeamB) {
			if !m.InEvent || m.Login == "" {
				t.Fatalf("member %+v, want inEvent true with a login", m)
			}
		}

		page, err := svc.Page(t.Context(), outsider, room, match.ID)
		if err != nil || page.LatestDraw == nil || page.LatestDraw.ID != got.ID {
			t.Fatalf("Page latest draw = %+v, %v; want draw %d", page.LatestDraw, err, got.ID)
		}
		again, err := svc.Draw(t.Context(), creator, room, match.ID, drawOf(selected...))
		if err != nil || again.ID <= got.ID {
			t.Fatalf("second Draw = %d, %v; want an ID above %d", again.ID, err, got.ID)
		}
		if n := len(drawsOn(t, pool, match.ID)); n != 2 {
			t.Fatalf("stored draws = %d, want both kept", n)
		}
		page, err = svc.Page(t.Context(), anna, room, match.ID)
		if err != nil || page.LatestDraw == nil || page.LatestDraw.ID != again.ID {
			t.Fatalf("Page latest draw = %+v, %v; want draw %d", page.LatestDraw, err, again.ID)
		}
	})

	t.Run("refused draws store nothing (AC-T008, AC-T009, AC-T024)", func(t *testing.T) {
		t.Parallel()
		match := createMatch(t, svc, creator, room, 4, 2)
		joinAll(t, svc, room, match.ID, anna)
		in := validCreate()
		in.StartsAt = matchStartsAt
		plain, err := svc.Create(t.Context(), creator, room, in)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		cases := []struct {
			caller, eventID int64
			in              events.DrawInput
			want            error
		}{
			{anna, match.ID, drawOf(creator, anna), events.ErrNotCreator},
			{creator, plain.ID, drawOf(creator), events.ErrNotFootballMatch},
			{creator, match.ID, drawOf(ben), events.ErrValidation},
			{creator, match.ID, drawOf(creator, ben), events.ErrSelectedNotParticipant},
			{outsider, match.ID, drawOf(creator, anna), events.ErrNotCreator},
		}
		for _, c := range cases {
			if _, err := svc.Draw(t.Context(), c.caller, room, c.eventID, c.in); !errors.Is(err, c.want) {
				t.Fatalf("Draw by %d on %d with %v error = %v, want %v", c.caller, c.eventID, c.in.UserIDs, err, c.want)
			}
		}
		if n := countWhere(t, pool, `SELECT count(*) FROM event_team_draws WHERE event_id = ANY($1)`, []int64{match.ID, plain.ID}); n != 0 {
			t.Fatalf("draws after the refusals = %d, want none", n)
		}
	})

	t.Run("a delete keeps the draws, and a draw on the deleted event is not_found (AC-T021, REQ-T031)", func(t *testing.T) {
		t.Parallel()
		match := createMatch(t, svc, creator, room, 4, 2)
		joinAll(t, svc, room, match.ID, ben)
		d, err := svc.Draw(t.Context(), creator, room, match.ID, drawOf(creator, ben))
		if err != nil {
			t.Fatalf("Draw: %v", err)
		}
		if err := svc.Delete(t.Context(), creator, room, match.ID); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		if _, err := svc.Draw(t.Context(), creator, room, match.ID, drawOf(creator, ben)); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Draw on the deleted event error = %v, want ErrNotFound", err)
		}
		if a, b := storedTeams(t, pool, d.ID); len(a) != 1 || len(b) != 1 {
			t.Fatalf("stored teams after the delete = %v and %v, want the draw kept", a, b)
		}
	})
}

// TestDrawMembersOnPostgres covers the read of a draw (REQ-T030, REQ-T032, AC-T013, AC-T014): the
// order by name and surname in the column collation, then user ID; inEvent by the counted rule
// (REQ-E081); and soft-deleted accounts left out. The draw is stored through the store, so the
// teams are known.
func TestDrawMembersOnPostgres(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 10)
	s := events.NewPostgresStore(pool)
	creator := insertNamedUser(t, pool, 1, "Zoe", "Creator")
	adam := insertNamedUser(t, pool, 2, "adam", "Young")
	emile := insertNamedUser(t, pool, 3, "Émile", "Zed")
	eveAdams := insertNamedUser(t, pool, 4, "Eve", "Adams")
	eveBrown := insertNamedUser(t, pool, 5, "eve", "Brown")
	leaver := insertNamedUser(t, pool, 6, "Leo", "Left")
	roomLeaver := insertNamedUser(t, pool, 7, "Rita", "Gone")
	deleted := insertNamedUser(t, pool, 8, "Dora", "Deleted")
	room := seedRoom(t, pool, "Members", creator, adam, emile, eveAdams, eveBrown, leaver, roomLeaver, deleted)
	eventID := insertEventRow(t, pool, room, "Members")
	insertRow(t, pool, eventID, creator, "creator", dbNow, nil, nil)
	for _, u := range []int64{adam, emile, eveAdams, eveBrown, roomLeaver, deleted} {
		insertRow(t, pool, eventID, u, "participant", dbNow, nil, nil)
	}
	leftAt := dbNow.Add(time.Minute)
	left := "left"
	insertRow(t, pool, eventID, leaver, "participant", dbNow, &leftAt, &left)
	endMembership(t, pool, room, roomLeaver, leftAt)
	softDeleteUser(t, pool, deleted)

	var id int64
	inTx(t, s, func(tx events.Tx) error {
		var err error
		id, err = tx.InsertDraw(t.Context(), events.NewDraw{
			EventID: eventID, DrawnBy: creator, DrawnAt: dbNow,
			TeamA: []int64{eveBrown, emile, adam, eveAdams},
			TeamB: []int64{creator, leaver, roomLeaver, deleted},
		})
		return err
	})
	var got events.Draw
	inTx(t, s, func(tx events.Tx) error {
		var err error
		got, err = tx.Draw(t.Context(), id)
		return err
	})

	if want := []int64{adam, emile, eveAdams, eveBrown}; !slices.Equal(memberIDs(got.TeamA), want) {
		t.Fatalf("team A order = %v, want %v (adam, Émile, Eve Adams, eve Brown: case and accents ignored)", memberIDs(got.TeamA), want)
	}
	if want := []int64{leaver, roomLeaver, creator}; !slices.Equal(memberIDs(got.TeamB), want) {
		t.Fatalf("team B = %v, want %v (Leo, Rita, Zoe; Dora's account is soft-deleted)", memberIDs(got.TeamB), want)
	}
	inEvent := map[int64]bool{}
	for _, m := range slices.Concat(got.TeamA, got.TeamB) {
		inEvent[m.UserID] = m.InEvent
	}
	for u, want := range map[int64]bool{adam: true, emile: true, eveAdams: true, eveBrown: true, creator: true, leaver: false, roomLeaver: false} {
		if inEvent[u] != want {
			t.Fatalf("inEvent of %d = %t, want %t", u, inEvent[u], want)
		}
	}
	if m := got.TeamA[1]; m.Name != "Émile" || m.Surname != "Zed" || m.Login != "named"+letters(3) {
		t.Fatalf("member = %+v, want the stored login, name and surname", m)
	}
	if a, b := storedTeams(t, pool, id); len(a) != 4 || len(b) != 4 {
		t.Fatalf("stored member rows = %v and %v, want 4 each, the soft-deleted account kept", a, b)
	}

	t.Run("the database refuses a user twice in one draw", func(t *testing.T) {
		err := s.InTx(t.Context(), func(tx events.Tx) error {
			_, err := tx.InsertDraw(t.Context(), events.NewDraw{EventID: eventID, DrawnBy: creator, DrawnAt: dbNow, TeamA: []int64{adam}, TeamB: []int64{adam}})
			return err
		})
		if err == nil {
			t.Fatal("a draw with a user in both teams was stored")
		}
	})

	t.Run("a missing draw is not_found", func(t *testing.T) {
		err := s.InTx(t.Context(), func(tx events.Tx) error {
			_, err := tx.Draw(t.Context(), id+1000)
			return err
		})
		if !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Draw of a missing ID error = %v, want ErrNotFound", err)
		}
	})
}

// TestLatestDrawIsTheHighestID covers AC-T012 (REQ-T029): of two stored draws, the latest is the
// one with the higher ID, even when its draw time is earlier.
func TestLatestDrawIsTheHighestID(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 10)
	s := events.NewPostgresStore(pool)
	creator := insertUser(t, pool, 900)
	anna := insertUser(t, pool, 901)
	room := seedRoom(t, pool, "Latest", creator, anna)
	svc := events.NewService(s, func() time.Time { return dbNow }, nil)
	match := createMatch(t, svc, creator, room, 4, 2)
	joinAll(t, svc, room, match.ID, anna)

	inTx(t, s, func(tx events.Tx) error {
		_, err := tx.LatestDrawID(t.Context(), match.ID)
		if !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("LatestDrawID with no draw error = %v, want ErrNotFound", err)
		}
		return nil
	})
	var d1, d2 int64
	inTx(t, s, func(tx events.Tx) error {
		var err error
		if d1, err = tx.InsertDraw(t.Context(), events.NewDraw{EventID: match.ID, DrawnBy: creator, DrawnAt: dbNow.Add(time.Hour), TeamA: []int64{creator}, TeamB: []int64{anna}}); err != nil {
			return err
		}
		d2, err = tx.InsertDraw(t.Context(), events.NewDraw{EventID: match.ID, DrawnBy: creator, DrawnAt: dbNow.Add(-time.Hour), TeamA: []int64{anna}, TeamB: []int64{creator}})
		return err
	})
	if d2 <= d1 {
		t.Fatalf("draw IDs %d then %d, want the second above the first", d1, d2)
	}
	page, err := svc.Page(t.Context(), anna, room, match.ID)
	if err != nil || page.LatestDraw == nil || page.LatestDraw.ID != d2 || !slices.Equal(memberIDs(page.LatestDraw.TeamA), []int64{anna}) {
		t.Fatalf("Page latest draw = %+v, %v; want draw %d with Anna in team A", page.LatestDraw, err, d2)
	}
}

// holdEventLock opens a transaction that takes the row lock of eventID and then runs stmts, and
// returns it open. It is rolled back when the test ends, unless the test commits it first.
func holdEventLock(ctx context.Context, t *testing.T, pool *pgxpool.Pool, eventID int64, stmts ...string) pgx.Tx {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	if _, err := tx.Exec(ctx, `SELECT 1 FROM events WHERE id = $1 FOR UPDATE`, eventID); err != nil {
		t.Fatalf("locking event %d: %v", eventID, err)
	}
	for _, stmt := range stmts {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	return tx
}

// waitForLockWaits returns once n sessions of the test database wait on a lock.
func waitForLockWaits(ctx context.Context, t *testing.T, pool *pgxpool.Pool, n int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx,
			`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&waiting); err != nil {
			t.Fatalf("reading lock waits: %v", err)
		}
		if waiting >= n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d sessions wait on a lock, want %d", waiting, n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// drawWhileLocked starts the draw, waits until it is blocked on the event row lock that holder
// holds, runs beforeCommit, commits holder, and returns the answer of the draw.
func drawWhileLocked(ctx context.Context, t *testing.T, pool *pgxpool.Pool, holder pgx.Tx, beforeCommit func(), draw func() (events.Draw, error)) (events.Draw, error) {
	t.Helper()
	type outcome struct {
		d   events.Draw
		err error
	}
	done := make(chan outcome, 1)
	go func() {
		d, err := draw()
		done <- outcome{d, err}
	}()
	waitForLockWaits(ctx, t, pool, 1)
	beforeCommit()
	if err := holder.Commit(ctx); err != nil {
		t.Fatalf("commit of the lock holder: %v", err)
	}
	select {
	case o := <-done:
		return o.d, o.err
	case <-time.After(30 * time.Second):
		t.Fatal("the draw did not finish after the lock holder committed")
		return events.Draw{}, nil
	}
}

// lockRace is the set-up of a race test: a football match of maximum 6 and team size 4 with five
// participants: the creator and four members.
type lockRace struct {
	pool    *pgxpool.Pool
	room    int64
	match   events.Event
	creator int64
	members []int64
}

func newLockRace(t *testing.T, base int, clock func() time.Time) (lockRace, *events.Service) {
	t.Helper()
	pool := migratedPool(t, 12)
	r := lockRace{pool: pool, creator: insertUser(t, pool, base)}
	for i := 1; i <= 4; i++ {
		r.members = append(r.members, insertUser(t, pool, base+i))
	}
	r.room = seedRoom(t, pool, "Race", r.creator, r.members...)
	svc := events.NewService(events.NewPostgresStore(pool), clock, nil)
	r.match = createMatch(t, svc, r.creator, r.room, 6, 4)
	joinAll(t, svc, r.room, r.match.ID, r.members...)
	return r, svc
}

// selection is the creator and the first three members: a valid selection of team size 4.
func (r lockRace) selection() events.DrawInput {
	return drawOf(r.creator, r.members[0], r.members[1], r.members[2])
}

// TestDrawRacesOnPostgres covers REQ-T056 and AC-T020 on the real tables. A draw takes the event
// row lock first. A change committed while the draw waits on that lock is seen by every check
// after the lock, and the draw time is read after the lock.
func TestDrawRacesOnPostgres(t *testing.T) {
	t.Parallel()

	t.Run("concurrent draws are all stored, one after the other: the later commit has the higher ID and is the latest (AC-T020)", func(t *testing.T) {
		t.Parallel()
		const draws = 6
		var tick atomic.Int64
		clock := func() time.Time { return dbNow.Add(time.Duration(tick.Add(1)) * time.Second) }
		r, svc := newLockRace(t, 1000, clock)

		start := make(chan struct{})
		var wg sync.WaitGroup
		errs := make(chan error, draws)
		for range draws {
			wg.Go(func() {
				<-start
				_, err := svc.Draw(t.Context(), r.creator, r.room, r.match.ID, r.selection())
				errs <- err
			})
		}
		close(start)
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatalf("concurrent Draw: %v", err)
			}
		}

		stored := drawsOn(t, r.pool, r.match.ID)
		if len(stored) != draws {
			t.Fatalf("stored draws = %d, want %d", len(stored), draws)
		}
		// The clock is read under the lock, which each draw holds until its commit: the order of
		// the draw times is the commit order. In ID order, the draw times must rise.
		for i := 1; i < len(stored); i++ {
			if !stored[i].drawnAt.After(stored[i-1].drawnAt) {
				t.Fatalf("draw %d at %v has a higher ID than draw %d at %v, but did not commit later", stored[i].id, stored[i].drawnAt, stored[i-1].id, stored[i-1].drawnAt)
			}
		}
		for _, d := range stored {
			if a, b := storedTeams(t, r.pool, d.id); len(a) != 2 || len(b) != 2 {
				t.Fatalf("draw %d teams = %v and %v, want 2 each (AC-T030)", d.id, a, b)
			}
		}
		page, err := svc.Page(t.Context(), r.members[3], r.room, r.match.ID)
		if last := stored[len(stored)-1]; err != nil || page.LatestDraw == nil || page.LatestDraw.ID != last.id {
			t.Fatalf("Page latest draw = %+v, %v; want draw %d", page.LatestDraw, err, last.id)
		}
	})

	t.Run("the draw time is read after the event row lock is taken (REQ-T029, AC-T020)", func(t *testing.T) {
		t.Parallel()
		var released, early atomic.Bool
		clock := func() time.Time {
			if !released.Load() {
				early.Store(true)
			}
			return dbNow
		}
		// The create and the joins of the set-up read a clock of their own; only the draw reads clock.
		r, _ := newLockRace(t, 1100, func() time.Time { return dbNow })
		svc := events.NewService(events.NewPostgresStore(r.pool), clock, nil)
		holder := holdEventLock(t.Context(), t, r.pool, r.match.ID)

		_, err := drawWhileLocked(t.Context(), t, r.pool, holder, func() { released.Store(true) }, func() (events.Draw, error) {
			return svc.Draw(t.Context(), r.creator, r.room, r.match.ID, r.selection())
		})
		if err != nil {
			t.Fatalf("Draw: %v", err)
		}
		if early.Load() {
			t.Fatal("the draw read the clock before it held the event row lock")
		}
	})

	t.Run("a team size change committed while the draw waits is the team size the draw checks (AC-T020, REQ-T019)", func(t *testing.T) {
		t.Parallel()
		r, svc := newLockRace(t, 1200, func() time.Time { return dbNow })
		holder := holdEventLock(t.Context(), t, r.pool, r.match.ID, `UPDATE events SET team_size = 2 WHERE team_size = 4`)

		_, err := drawWhileLocked(t.Context(), t, r.pool, holder, func() {}, func() (events.Draw, error) {
			return svc.Draw(t.Context(), r.creator, r.room, r.match.ID, r.selection())
		})
		if !errors.Is(err, events.ErrValidation) {
			t.Fatalf("Draw of 4 after the change to 2 error = %v, want ErrValidation", err)
		}
		if n := len(drawsOn(t, r.pool, r.match.ID)); n != 0 {
			t.Fatalf("stored draws = %d, want none", n)
		}
	})

	t.Run("a draw and a team size change at the same moment: either order leaves team size 2, and a stored draw has 4 members (AC-T020)", func(t *testing.T) {
		t.Parallel()
		r, svc := newLockRace(t, 1300, func() time.Time { return dbNow })
		start := make(chan struct{})
		var drawErr, editErr error
		var wg sync.WaitGroup
		wg.Go(func() {
			<-start
			_, drawErr = svc.Draw(t.Context(), r.creator, r.room, r.match.ID, r.selection())
		})
		wg.Go(func() {
			<-start
			_, editErr = svc.Edit(t.Context(), r.creator, r.room, r.match.ID, events.EditInput{TeamSize: sentTeamSize(2)})
		})
		close(start)
		wg.Wait()

		if editErr != nil {
			t.Fatalf("Edit to team size 2: %v", editErr)
		}
		requireKind(t, r.pool, r.match.ID, "football_match", 2, 6)
		stored := drawsOn(t, r.pool, r.match.ID)
		switch {
		case drawErr == nil:
			if a, b := storedTeams(t, r.pool, stored[0].id); len(stored) != 1 || len(a) != 2 || len(b) != 2 {
				t.Fatalf("stored draw teams = %v and %v, want the draw of 4 kept as it was", a, b)
			}
		case errors.Is(drawErr, events.ErrValidation):
			if len(stored) != 0 {
				t.Fatalf("stored draws = %d after a refused draw, want none", len(stored))
			}
		default:
			t.Fatalf("Draw error = %v, want a draw or validation_failed", drawErr)
		}
	})

	leaves := []struct {
		name string
		stmt string
	}{
		{"an event leave", `UPDATE event_participations SET ended_at = now(), end_reason = 'left'
			WHERE user_id = (SELECT min(user_id) FROM event_participations WHERE role = 'participant') AND ended_at IS NULL`},
		{"a room leave", `UPDATE room_memberships SET ended_at = now(), end_reason = 'left'
			WHERE user_id = (SELECT min(user_id) FROM event_participations WHERE role = 'participant') AND ended_at IS NULL`},
	}
	for i, tt := range leaves {
		t.Run(tt.name+" of a selected user committed while the draw waits is selected_not_participant (AC-T020, REQ-T021)", func(t *testing.T) {
			t.Parallel()
			r, svc := newLockRace(t, 1400+100*i, func() time.Time { return dbNow })
			holder := holdEventLock(t.Context(), t, r.pool, r.match.ID, tt.stmt)

			_, err := drawWhileLocked(t.Context(), t, r.pool, holder, func() {}, func() (events.Draw, error) {
				return svc.Draw(t.Context(), r.creator, r.room, r.match.ID, r.selection())
			})
			if !errors.Is(err, events.ErrSelectedNotParticipant) {
				t.Fatalf("Draw error = %v, want ErrSelectedNotParticipant", err)
			}
			if n := len(drawsOn(t, r.pool, r.match.ID)); n != 0 {
				t.Fatalf("stored draws = %d, want none", n)
			}
		})
	}

	t.Run("a leave after the draw keeps the draw, and the page shows the leaver with inEvent false (AC-T013, AC-T020)", func(t *testing.T) {
		t.Parallel()
		r, svc := newLockRace(t, 1700, func() time.Time { return dbNow })
		d, err := svc.Draw(t.Context(), r.creator, r.room, r.match.ID, r.selection())
		if err != nil {
			t.Fatalf("Draw: %v", err)
		}
		leaver := r.members[0]
		if err := svc.Leave(t.Context(), leaver, r.room, r.match.ID); err != nil {
			t.Fatalf("Leave: %v", err)
		}
		page, err := svc.Page(t.Context(), r.creator, r.room, r.match.ID)
		if err != nil || page.LatestDraw == nil || page.LatestDraw.ID != d.ID {
			t.Fatalf("Page latest draw = %+v, %v; want draw %d", page.LatestDraw, err, d.ID)
		}
		for _, m := range slices.Concat(page.LatestDraw.TeamA, page.LatestDraw.TeamB) {
			if m.InEvent != (m.UserID != leaver) {
				t.Fatalf("member %+v: inEvent %t, want %t", m, m.InEvent, m.UserID != leaver)
			}
		}
		if a, b := storedTeams(t, r.pool, d.ID); len(a)+len(b) != 4 {
			t.Fatalf("stored teams = %v and %v, want the draw of 4 unchanged", a, b)
		}
	})
}
