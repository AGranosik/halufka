package events_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// pointsOf returns the user IDs and the points of a points list, in its order.
func pointsOf(list []events.MemberPoints) (ids []int64, points []int) {
	for _, row := range list {
		ids = append(ids, row.UserID)
		points = append(points, row.Points)
	}
	return ids, points
}

func TestPoints(t *testing.T) {
	t.Parallel()

	t.Run("each player of the winning team gets 1 point; the losing team, a participant in no team and other members get 0 (AC-M010)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		match := store.seedMatch("Match", pastTime, 6, 4, userCreator)
		for _, u := range []int64{userAnna, userBen, userCara, userDan} {
			store.seedJoin(match, u, testNow.Add(-2*time.Hour))
		}
		draw := store.seedDraw(match, testNow.Add(-time.Hour), []int64{userCreator, userAnna}, []int64{userBen, userCara})
		svc, _ := newService(store, testNow)
		if _, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, strPtr("A"))); err != nil {
			t.Fatalf("SetResult: %v", err)
		}

		got, err := svc.Points(t.Context(), userDan, roomLive)
		if err != nil {
			t.Fatalf("Points: %v", err)
		}
		ids, points := pointsOf(got)
		// Names are "first-<login>": anna, creator with 1; then ben, cara, dan with 0.
		if want := []int64{userAnna, userCreator, userBen, userCara, userDan}; !slices.Equal(ids, want) {
			t.Fatalf("listed users = %v, want %v (the outsider is not a member)", ids, want)
		}
		if want := []int{1, 1, 0, 0, 0}; !slices.Equal(points, want) {
			t.Fatalf("points = %v, want %v", points, want)
		}
		if row := got[0]; row.Login != "anna" || row.Name != "first-anna" || row.Surname != "last-anna" {
			t.Fatalf("row = %+v, want Anna's login, name and surname", row)
		}
	})

	t.Run("a change moves the points, and a clear removes them (AC-M009)", func(t *testing.T) {
		t.Parallel()
		store, match, draw := finishedMatch()
		svc, _ := newService(store, testNow)
		steps := []struct {
			team *string
			want map[int64]int
		}{
			{strPtr("A"), map[int64]int{userCreator: 1, userAnna: 0}},
			{strPtr("B"), map[int64]int{userCreator: 0, userAnna: 1}},
			{nil, map[int64]int{userCreator: 0, userAnna: 0}},
		}
		for _, step := range steps {
			if _, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, step.team)); err != nil {
				t.Fatalf("SetResult %v: %v", step.team, err)
			}
			got, err := svc.Points(t.Context(), userAnna, roomLive)
			if err != nil {
				t.Fatalf("Points: %v", err)
			}
			for _, row := range got {
				if want, ok := step.want[row.UserID]; ok && row.Points != want {
					t.Fatalf("after %v, user %d has %d points, want %d", step.team, row.UserID, row.Points, want)
				}
			}
		}
	})

	t.Run("a deleted match no longer counts, and its result rows are kept (AC-M012)", func(t *testing.T) {
		t.Parallel()
		store, match, draw, _ := decidedMatch()
		svc, _ := newService(store, testNow)
		if err := svc.Delete(t.Context(), userCreator, roomLive, match); err != nil {
			t.Fatalf("Delete: %v", err)
		}

		got, err := svc.Points(t.Context(), userAnna, roomLive)
		if err != nil {
			t.Fatalf("Points: %v", err)
		}
		for _, row := range got {
			if row.Points != 0 {
				t.Fatalf("row %+v after the delete, want 0 points", row)
			}
		}
		if rows := store.resultsOf(match); len(rows) != 1 || rows[0].drawID != draw {
			t.Fatalf("result rows = %+v, want the row kept", rows)
		}
	})

	t.Run("a member with 0 points is listed; a non-member gets not_found (AC-M014, REQ-M051)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		svc, _ := newService(store, testNow)

		got, err := svc.Points(t.Context(), userBen, roomLive)
		if err != nil || len(got) != 5 {
			t.Fatalf("Points = %+v, %v; want the five members with 0", got, err)
		}
		if _, err := svc.Points(t.Context(), userOutsider, roomLive); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Points by a non-member error = %v, want ErrNotFound", err)
		}
		if _, err := svc.Points(t.Context(), userBen, 77); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Points of a missing room error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a failed read fails the list", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		store.fault("Points", errBoom)
		svc, _ := newService(store, testNow)

		if _, err := svc.Points(t.Context(), userBen, roomLive); !errors.Is(err, errBoom) {
			t.Fatalf("Points error = %v, want the failure", err)
		}
	})
}
