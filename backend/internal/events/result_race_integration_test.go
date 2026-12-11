//go:build integration

package events_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// actWhileLocked starts act, waits until it is blocked on the event row lock that holder holds,
// runs beforeCommit, commits holder, and returns the answer of act.
func actWhileLocked[T any](ctx context.Context, t *testing.T, pool *pgxpool.Pool, holder pgx.Tx, beforeCommit func(), act func() (T, error)) (T, error) {
	t.Helper()
	type outcome struct {
		v   T
		err error
	}
	done := make(chan outcome, 1)
	go func() {
		v, err := act()
		done <- outcome{v, err}
	}()
	waitForLockWaits(ctx, t, pool, 1)
	beforeCommit()
	if err := holder.Commit(ctx); err != nil {
		t.Fatalf("commit of the lock holder: %v", err)
	}
	select {
	case o := <-done:
		return o.v, o.err
	case <-time.After(30 * time.Second):
		t.Fatal("the action did not finish after the lock holder committed")
		var zero T
		return zero, nil
	}
}

// lockedLog is an ActionLogger that keeps every entry. It is safe for concurrent use.
type lockedLog struct {
	mu      sync.Mutex
	entries []events.ActionEntry
}

func (l *lockedLog) LogAction(_ context.Context, e events.ActionEntry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, e)
}

// resultRace is the set-up of a result race: a football match of maximum 4 and team size 2 with the
// creator and one member, and one draw D of the two, on its own database. The service's clock is
// after the start time, so the match has finished.
type resultRace struct {
	pool    *pgxpool.Pool
	room    int64
	match   int64
	creator int64
	member  int64
	draw    int64
}

// afterStart is the application clock of the result races: one minute after the match start.
var afterStart = matchStart.Add(time.Minute)

func newResultRace(t *testing.T, base int) resultRace {
	t.Helper()
	pool := migratedPool(t, 8)
	r := resultRace{pool: pool, creator: insertUser(t, pool, base), member: insertUser(t, pool, base+1)}
	r.room = seedRoom(t, pool, "Result race", r.creator, r.member)
	setup := events.NewService(events.NewPostgresStore(pool), func() time.Time { return dbNow }, nil)
	r.match = createMatch(t, setup, r.creator, r.room, 4, 2).ID
	joinAll(t, setup, r.room, r.match, r.member)
	d, err := setup.Draw(t.Context(), r.creator, r.room, r.match, drawOf(r.creator, r.member))
	if err != nil {
		t.Fatalf("Draw: %v", err)
	}
	r.draw = d.ID
	return r
}

// service returns a service on the race's database with clock and log.
func (r resultRace) service(clock func() time.Time, log events.ActionLogger) *events.Service {
	return events.NewService(events.NewPostgresStore(r.pool), clock, log)
}

// declare sends EV10 for D with team, as the creator.
func (r resultRace) declare(ctx context.Context, svc *events.Service, team *string) (*events.Result, error) {
	return svc.SetResult(ctx, r.creator, r.room, r.match, resultOf(r.draw, team))
}

// insertResultSQL is a statement that stores a result of team A for D, as a committed EV10 does.
func (r resultRace) insertResultSQL() string {
	return fmt.Sprintf(`INSERT INTO event_match_results (event_id, draw_id, winning_team, declared_by_user_id, declared_at)
		VALUES (%d, %d, 'A', %d, now())`, r.match, r.draw, r.creator)
}

// startsAtOf returns the stored start time of the match.
func (r resultRace) startsAtOf(t *testing.T) time.Time {
	t.Helper()
	var at time.Time
	if err := r.pool.QueryRow(t.Context(), `SELECT starts_at FROM events WHERE id = $1`, r.match).Scan(&at); err != nil {
		t.Fatalf("reading starts_at: %v", err)
	}
	return at
}

// laterTime is a new start time of the match in the future of afterStart.
const laterTime = "2026-12-05T10:00:00Z"

// TestResultRacesOnPostgres covers REQ-M074 and AC-M017 on the real tables: EV10 takes the event row
// lock first, so a draw, a change of the time and EV10 on the same match run one after the other,
// and each one sees what the one before it committed.
func TestResultRacesOnPostgres(t *testing.T) {
	t.Parallel()

	t.Run("EV10 reads the clock after the event row lock is taken (REQ-M074, AC-M017)", func(t *testing.T) {
		t.Parallel()
		r := newResultRace(t, 5000)
		var released, early atomic.Bool
		clock := func() time.Time {
			if !released.Load() {
				early.Store(true)
			}
			return afterStart
		}
		svc := r.service(clock, nil)
		holder := holdEventLock(t.Context(), t, r.pool, r.match)

		got, err := actWhileLocked(t.Context(), t, r.pool, holder, func() { released.Store(true) }, func() (*events.Result, error) {
			return r.declare(t.Context(), svc, strPtr("A"))
		})
		if err != nil {
			t.Fatalf("SetResult: %v", err)
		}
		if early.Load() {
			t.Fatal("EV10 read the clock before it held the event row lock")
		}
		if got == nil || !got.DeclaredAt.Equal(afterStart) {
			t.Fatalf("result = %+v, want declaredAt %v from the clock read after the lock", got, afterStart)
		}
	})

	t.Run("a draw committed while EV10 waits: EV10 is draw_not_latest, and nothing is stored (AC-M017)", func(t *testing.T) {
		t.Parallel()
		r := newResultRace(t, 5100)
		svc := r.service(func() time.Time { return afterStart }, nil)
		holder := holdEventLock(t.Context(), t, r.pool, r.match, fmt.Sprintf(
			`INSERT INTO event_team_draws (event_id, drawn_by_user_id, drawn_at) VALUES (%d, %d, now())`, r.match, r.creator))

		_, err := actWhileLocked(t.Context(), t, r.pool, holder, func() {}, func() (*events.Result, error) {
			return r.declare(t.Context(), svc, strPtr("A"))
		})
		if !errors.Is(err, events.ErrDrawNotLatest) {
			t.Fatalf("SetResult error = %v, want ErrDrawNotLatest", err)
		}
		if rows := resultsOn(t, r.pool, r.match); len(rows) != 0 {
			t.Fatalf("result rows = %+v, want none", rows)
		}
	})

	t.Run("a result committed while the draw waits: the draw is result_declared, and nothing is stored (AC-M017, REQ-M022)", func(t *testing.T) {
		t.Parallel()
		r := newResultRace(t, 5200)
		svc := r.service(func() time.Time { return afterStart }, nil)
		holder := holdEventLock(t.Context(), t, r.pool, r.match, r.insertResultSQL())

		_, err := actWhileLocked(t.Context(), t, r.pool, holder, func() {}, func() (events.Draw, error) {
			return svc.Draw(t.Context(), r.creator, r.room, r.match, drawOf(r.creator, r.member))
		})
		if !errors.Is(err, events.ErrResultBlocksDraw) {
			t.Fatalf("Draw error = %v, want ErrResultBlocksDraw", err)
		}
		if n := len(drawsOn(t, r.pool, r.match)); n != 1 {
			t.Fatalf("draws = %d, want the one draw only", n)
		}
	})

	t.Run("a draw and EV10 at the same moment: either the draw is stored and EV10 is draw_not_latest, or the result is stored and the draw is result_declared (AC-M017)", func(t *testing.T) {
		t.Parallel()
		r := newResultRace(t, 5300)
		svc := r.service(func() time.Time { return afterStart }, nil)
		start := make(chan struct{})
		var drawErr, resultErr error
		var wg sync.WaitGroup
		wg.Go(func() {
			<-start
			_, drawErr = svc.Draw(t.Context(), r.creator, r.room, r.match, drawOf(r.creator, r.member))
		})
		wg.Go(func() {
			<-start
			_, resultErr = r.declare(t.Context(), svc, strPtr("A"))
		})
		close(start)
		wg.Wait()

		draws, rows := len(drawsOn(t, r.pool, r.match)), len(resultsOn(t, r.pool, r.match))
		switch {
		case drawErr == nil && errors.Is(resultErr, events.ErrDrawNotLatest):
			if draws != 2 || rows != 0 {
				t.Fatalf("draw first: %d draws and %d result rows, want 2 and 0", draws, rows)
			}
		case resultErr == nil && errors.Is(drawErr, events.ErrResultBlocksDraw):
			if draws != 1 || rows != 1 {
				t.Fatalf("result first: %d draws and %d result rows, want 1 and 1", draws, rows)
			}
		default:
			t.Fatalf("Draw error = %v, SetResult error = %v; want exactly one of them refused as AC-M017 says", drawErr, resultErr)
		}
	})

	t.Run("a result committed while EV4 waits: the new time is result_declared, and the time is unchanged (REQ-M023, REQ-M074)", func(t *testing.T) {
		t.Parallel()
		r := newResultRace(t, 5400)
		svc := r.service(func() time.Time { return afterStart }, nil)
		holder := holdEventLock(t.Context(), t, r.pool, r.match, r.insertResultSQL())

		_, err := actWhileLocked(t.Context(), t, r.pool, holder, func() {}, func() (events.Event, error) {
			return svc.Edit(t.Context(), r.creator, r.room, r.match, events.EditInput{StartsAt: strPtr(laterTime)})
		})
		if !errors.Is(err, events.ErrResultBlocksTimeChange) {
			t.Fatalf("Edit error = %v, want ErrResultBlocksTimeChange", err)
		}
		if at := r.startsAtOf(t); !at.Equal(matchStart) {
			t.Fatalf("starts_at = %v, want %v unchanged", at, matchStart)
		}
	})

	t.Run("a time change committed while EV10 waits: EV10 checks the new time and is event_not_finished (REQ-M012, REQ-M074)", func(t *testing.T) {
		t.Parallel()
		r := newResultRace(t, 5500)
		svc := r.service(func() time.Time { return afterStart }, nil)
		holder := holdEventLock(t.Context(), t, r.pool, r.match, fmt.Sprintf(
			`UPDATE events SET starts_at = '%s' WHERE id = %d`, laterTime, r.match))

		_, err := actWhileLocked(t.Context(), t, r.pool, holder, func() {}, func() (*events.Result, error) {
			return r.declare(t.Context(), svc, strPtr("A"))
		})
		if !errors.Is(err, events.ErrEventNotFinished) {
			t.Fatalf("SetResult error = %v, want ErrEventNotFinished", err)
		}
		if rows := resultsOn(t, r.pool, r.match); len(rows) != 0 {
			t.Fatalf("result rows = %+v, want none", rows)
		}
	})

	t.Run("EV10 and a time change at the same moment: either the result is stored and the edit is result_declared, or the time moves and EV10 is event_not_finished (REQ-M023, REQ-M074)", func(t *testing.T) {
		t.Parallel()
		r := newResultRace(t, 5600)
		svc := r.service(func() time.Time { return afterStart }, nil)
		start := make(chan struct{})
		var editErr, resultErr error
		var wg sync.WaitGroup
		wg.Go(func() {
			<-start
			_, editErr = svc.Edit(t.Context(), r.creator, r.room, r.match, events.EditInput{StartsAt: strPtr(laterTime)})
		})
		wg.Go(func() {
			<-start
			_, resultErr = r.declare(t.Context(), svc, strPtr("B"))
		})
		close(start)
		wg.Wait()

		at, rows := r.startsAtOf(t), len(resultsOn(t, r.pool, r.match))
		switch {
		case editErr == nil && errors.Is(resultErr, events.ErrEventNotFinished):
			if !at.Equal(matchStart.Add(24*time.Hour)) || rows != 0 {
				t.Fatalf("edit first: starts_at %v and %d result rows, want the new time and none", at, rows)
			}
		case resultErr == nil && errors.Is(editErr, events.ErrResultBlocksTimeChange):
			if !at.Equal(matchStart) || rows != 1 {
				t.Fatalf("result first: starts_at %v and %d result rows, want the old time and 1", at, rows)
			}
		default:
			t.Fatalf("Edit error = %v, SetResult error = %v; want exactly one of them refused", editErr, resultErr)
		}
	})

	t.Run("concurrent declarations of the same team store one row; the others change nothing and write no line (REQ-M032, REQ-M074)", func(t *testing.T) {
		t.Parallel()
		const n = 6
		r := newResultRace(t, 5700)
		log := &lockedLog{}
		svc := r.service(func() time.Time { return afterStart }, log)
		start := make(chan struct{})
		ids := make(chan int64, n)
		errs := make(chan error, n)
		var wg sync.WaitGroup
		for range n {
			wg.Go(func() {
				<-start
				got, err := r.declare(t.Context(), svc, strPtr("A"))
				if err != nil {
					errs <- err
					return
				}
				ids <- got.ID
			})
		}
		close(start)
		wg.Wait()
		close(ids)
		close(errs)
		for err := range errs {
			t.Fatalf("concurrent SetResult: %v", err)
		}

		rows := resultsOn(t, r.pool, r.match)
		if len(rows) != 1 {
			t.Fatalf("result rows = %+v, want exactly one", rows)
		}
		for id := range ids {
			if id != rows[0].id {
				t.Fatalf("answered result %d, want the one stored row %d", id, rows[0].id)
			}
		}
		if len(log.entries) != 1 || log.entries[0].Action != events.ActionDeclareResult || log.entries[0].ResultID != rows[0].id {
			t.Fatalf("log = %+v, want one declare_result line of row %d", log.entries, rows[0].id)
		}
	})

	t.Run("concurrent declarations, changes and clears run one after the other: every stored row changes the result, IDs follow the commit order, and the latest row is the current result (REQ-M030, REQ-M074)", func(t *testing.T) {
		t.Parallel()
		r := newResultRace(t, 5800)
		var tick atomic.Int64
		clock := func() time.Time { return afterStart.Add(time.Duration(tick.Add(1)) * time.Second) }
		log := &lockedLog{}
		svc := r.service(clock, log)
		teams := []*string{strPtr("A"), strPtr("B"), nil, strPtr("A"), strPtr("B"), nil}
		start := make(chan struct{})
		errs := make(chan error, len(teams))
		var wg sync.WaitGroup
		for _, team := range teams {
			wg.Go(func() {
				<-start
				if _, err := r.declare(t.Context(), svc, team); err != nil {
					errs <- err
				}
			})
		}
		close(start)
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Fatalf("concurrent SetResult: %v", err)
		}

		rows := resultsOn(t, r.pool, r.match)
		if len(rows) == 0 || rows[0].team == nil {
			t.Fatalf("result rows = %+v, want at least one, the first naming a team (a clear with no result stores nothing)", rows)
		}
		for i := 1; i < len(rows); i++ {
			if teamText(rows[i].team) == teamText(rows[i-1].team) {
				t.Fatalf("rows %d and %d both name %q: a request that changes nothing stored a row", rows[i-1].id, rows[i].id, teamText(rows[i].team))
			}
			// The clock is read under the lock, which each request holds until its commit.
			if !rows[i].declaredAt.After(rows[i-1].declaredAt) {
				t.Fatalf("row %d at %v has a higher ID than row %d at %v, but did not commit later", rows[i].id, rows[i].declaredAt, rows[i-1].id, rows[i-1].declaredAt)
			}
		}
		if len(log.entries) != len(rows) {
			t.Fatalf("log lines = %d, want one per stored row (%d)", len(log.entries), len(rows))
		}
		last := rows[len(rows)-1]
		page, err := svc.Page(t.Context(), r.member, r.room, r.match)
		if err != nil {
			t.Fatalf("Page: %v", err)
		}
		if last.team == nil {
			if page.Result != nil {
				t.Fatalf("Page result = %+v, want none after the latest row, a clear", page.Result)
			}
			return
		}
		if page.Result == nil || page.Result.ID != last.id || string(page.Result.WinningTeam) != *last.team {
			t.Fatalf("Page result = %+v, want the latest row %+v", page.Result, last)
		}
	})
}

// pointsViewProblem returns what is wrong with a PT1 answer of a result race, or "" when the answer
// is one view of the database: the two members, each with points from 0 to its appearances
// (AC-PS011), and either no result (0 points and 0 appearances for both) or one result of the draw
// of both (1 appearance each, 1 point in all).
func pointsViewProblem(list []events.MemberPoints) string {
	if len(list) != 2 {
		return fmt.Sprintf("points list %+v, want the two members", list)
	}
	points := 0
	for _, row := range list {
		if row.Points < 0 || row.Points > row.Appearances {
			return fmt.Sprintf("points row %+v has points outside 0 to its appearances (AC-PS011)", row)
		}
		points += row.Points
	}
	a0, a1 := list[0].Appearances, list[1].Appearances
	if (a0 == 0 && a1 == 0 && points == 0) || (a0 == 1 && a1 == 1 && points == 1) {
		return ""
	}
	return fmt.Sprintf("points list %+v is not one view: want 0 and 0 for both, or 1 appearance each and 1 point in all (REQ-PS015)", list)
}

// TestPointsWhileResultsChangeOnPostgres covers REQ-PS015 and AC-PS011 on the real tables: a reader
// reads PT1 again and again while a writer declares team A, clears and declares team B, 100 times.
// Points and appearances come from one statement, so every answer sees one result or none, and no
// row has more points than appearances. The writer stops the reader through the context when it is
// done, or either one stops both at the first problem; the test waits for both.
func TestPointsWhileResultsChangeOnPostgres(t *testing.T) {
	t.Parallel()
	const rounds = 100
	teams := []*string{strPtr("A"), nil, strPtr("B")}
	r := newResultRace(t, 5900)
	svc := r.service(func() time.Time { return afterStart }, nil)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var (
		mu       sync.Mutex
		problems []string
		reads    int
	)
	report := func(format string, args ...any) {
		mu.Lock()
		defer mu.Unlock()
		problems = append(problems, fmt.Sprintf(format, args...))
		cancel()
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		defer cancel()
		for i := range rounds {
			for _, team := range teams {
				if ctx.Err() != nil {
					return
				}
				if _, err := r.declare(t.Context(), svc, team); err != nil {
					report("round %d, team %q: SetResult: %v", i, teamText(team), err)
					return
				}
			}
		}
	})
	// The reader reads at least once, and then until the context is cancelled. Its reads run on the
	// test's context, so that a cancel never fails a read.
	wg.Go(func() {
		for {
			list, err := svc.Points(t.Context(), r.member, r.room)
			if err != nil {
				report("Points: %v", err)
				return
			}
			if msg := pointsViewProblem(list); msg != "" {
				report("read %d: %s", reads+1, msg)
				return
			}
			reads++
			select {
			case <-ctx.Done():
				return
			default:
			}
		}
	})
	wg.Wait()

	if len(problems) != 0 {
		t.Fatalf("after %d good reads: %v", reads, problems)
	}
	if n := len(resultsOn(t, r.pool, r.match)); n != rounds*len(teams) {
		t.Fatalf("result rows = %d, want %d: every request changed the result", n, rounds*len(teams))
	}
	t.Logf("%d reads of PT1 while %d results were stored", reads, rounds*len(teams))
}

// teamText is the team of a stored row, and "" for a clear.
func teamText(team *string) string {
	if team == nil {
		return ""
	}
	return *team
}
