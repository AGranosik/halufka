//go:build integration

package events_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// joinOutcome is the answer of one concurrent join.
type joinOutcome struct {
	result events.JoinResult
	err    error
}

// TestJoinOfTheLastSeatIsExactUnderConcurrency covers AC-E007 and REQ-E019: an event with a
// maximum of 2 and its creator as the first participant. Twenty members join at the same
// moment. Exactly one join passes, and the others get event_full.
func TestJoinOfTheLastSeatIsExactUnderConcurrency(t *testing.T) {
	t.Parallel()
	const joiners = 20
	pool := migratedPool(t, joiners+5)
	ctx := t.Context()
	creator := insertUser(t, pool, 100)
	members := make([]int64, joiners)
	for i := range members {
		members[i] = insertUser(t, pool, 101+i)
	}
	room := seedRoom(t, pool, "Crowd", creator, members...)
	svc := events.NewService(events.NewPostgresStore(pool), func() time.Time { return dbNow }, nil)
	ev, err := svc.Create(ctx, creator, room, events.CreateInput{Name: "Crowded", StartsAt: "2026-12-04T10:00:00Z", MaximumUsers: 2})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	start := make(chan struct{})
	outcomes := make(chan joinOutcome, joiners)
	var wg sync.WaitGroup
	for _, u := range members {
		wg.Add(1)
		go func(userID int64) {
			defer wg.Done()
			<-start
			res, err := svc.Join(ctx, userID, room, ev.ID)
			outcomes <- joinOutcome{result: res, err: err}
		}(u)
	}
	close(start)
	wg.Wait()
	close(outcomes)

	var joined, full int
	for o := range outcomes {
		switch {
		case o.err == nil && o.result.Joined:
			joined++
		case errors.Is(o.err, events.ErrEventFull):
			full++
		default:
			t.Errorf("join error = %v (joined %v), want a join or event_full", o.err, o.result.Joined)
		}
	}
	if joined != 1 || full != joiners-1 {
		t.Fatalf("joined = %d, event_full = %d; want 1 and %d", joined, full, joiners-1)
	}
	if n := countWhere(t, pool, `SELECT count(*) FROM event_participations WHERE event_id = $1 AND ended_at IS NULL`, ev.ID); n != 2 {
		t.Fatalf("active participations = %d, want 2 (the creator and one joiner)", n)
	}
}
