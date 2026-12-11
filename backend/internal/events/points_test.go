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

// appearancesOf returns the appearances of a points list, in its order.
func appearancesOf(list []events.MemberPoints) []int {
	out := make([]int, 0, len(list))
	for _, row := range list {
		out = append(out, row.Appearances)
	}
	return out
}

// statsOf returns each row of a points list as [user ID, points, appearances], in its order.
func statsOf(list []events.MemberPoints) [][3]int64 {
	out := make([][3]int64, 0, len(list))
	for _, row := range list {
		out = append(out, [3]int64{row.UserID, int64(row.Points), int64(row.Appearances)})
	}
	return out
}

// requireStats fails the test unless the points list of roomLive that reader reads through svc is
// exactly want, in order: each entry a user ID, its points and its appearances. Every row must also
// have points from 0 to its appearances (AC-PS011).
func requireStats(t *testing.T, svc *events.Service, reader int64, want ...[3]int64) {
	t.Helper()
	got, err := svc.Points(t.Context(), reader, roomLive)
	if err != nil {
		t.Fatalf("Points: %v", err)
	}
	for _, row := range got {
		if row.Points < 0 || row.Points > row.Appearances {
			t.Fatalf("row %+v has points outside 0 to its appearances (AC-PS011)", row)
		}
	}
	if rows := statsOf(got); !slices.Equal(rows, want) {
		t.Fatalf("points list = %v, want %v ([user ID, points, appearances])", rows, want)
	}
}

// statsMatches returns the store of AC-PS001: football match E1 with a draw (Anna and Ben in team A,
// Cara and Dan in team B) and the current result A, with the outsider, made a member, as a
// participant of E1 in no team; and football match E2 with a draw (Anna and Cara in team A, Ben and
// Dan in team B) and no result. The creator is in no team. It returns E1 and its draw.
func statsMatches(t *testing.T) (store *fakeStore, e1, d1 int64) {
	t.Helper()
	store = newFakeStore()
	store.setMember(userOutsider, true)
	e1 = store.seedMatch("E1", pastTime, 6, 2, userCreator)
	for _, u := range []int64{userAnna, userBen, userCara, userDan, userOutsider} {
		store.seedJoin(e1, u, testNow.Add(-2*time.Hour))
	}
	d1 = store.seedDraw(e1, testNow.Add(-time.Hour), []int64{userAnna, userBen}, []int64{userCara, userDan})
	e2 := store.seedMatch("E2", pastTime, 6, 2, userCreator)
	for _, u := range []int64{userAnna, userBen, userCara, userDan} {
		store.seedJoin(e2, u, testNow.Add(-2*time.Hour))
	}
	store.seedDraw(e2, testNow.Add(-time.Hour), []int64{userAnna, userCara}, []int64{userBen, userDan})
	svc, _ := newService(store, testNow)
	if _, err := svc.SetResult(t.Context(), userCreator, roomLive, e1, resultOf(d1, strPtr("A"))); err != nil {
		t.Fatalf("SetResult: %v", err)
	}
	return store, e1, d1
}

// stats is the [user ID, points, appearances] entry of requireStats.
func stats(userID int64, points, appearances int64) [3]int64 {
	return [3]int64{userID, points, appearances}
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
		// Every player of the result's draw has 1 appearance; Dan, a participant in no team, has 0
		// (REQ-PS010, REQ-PS013).
		if want := []int{1, 1, 1, 1, 0}; !slices.Equal(appearancesOf(got), want) {
			t.Fatalf("appearances = %v, want %v", appearancesOf(got), want)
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
			team        *string
			want        map[int64]int
			appearances int
		}{
			{strPtr("A"), map[int64]int{userCreator: 1, userAnna: 0}, 1},
			{strPtr("B"), map[int64]int{userCreator: 0, userAnna: 1}, 1},
			{nil, map[int64]int{userCreator: 0, userAnna: 0}, 0},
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
				// A change keeps the appearances of both players, and a clear removes them (AC-PS002).
				if _, ok := step.want[row.UserID]; ok && row.Appearances != step.appearances {
					t.Fatalf("after %v, user %d has %d appearances, want %d", step.team, row.UserID, row.Appearances, step.appearances)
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
			if row.Points != 0 || row.Appearances != 0 {
				t.Fatalf("row %+v after the delete, want 0 points and 0 appearances (REQ-PS011)", row)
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
		for _, row := range got {
			if row.Points != 0 || row.Appearances != 0 {
				t.Fatalf("row %+v with no match, want 0 points and 0 appearances", row)
			}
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

// TestAppearances covers the appearances of the points list (REQ-PS010 to REQ-PS015, REQ-PS032):
// the players of the draw that the current result names, counted per match, and never fewer than
// the points.
func TestAppearances(t *testing.T) {
	t.Parallel()

	t.Run("the players of both teams of the result's draw have 1 appearance; a participant in no team, the creator in no team, and a match with no result give none (AC-PS001)", func(t *testing.T) {
		t.Parallel()
		store, _, _ := statsMatches(t)
		svc, _ := newService(store, testNow)

		requireStats(t, svc, userCreator,
			stats(userAnna, 1, 1), stats(userBen, 1, 1),
			stats(userCara, 0, 1), stats(userCreator, 0, 0), stats(userDan, 0, 1), stats(userOutsider, 0, 0))
	})

	t.Run("a change keeps the appearances and moves the points; a clear removes them; a deleted match counts for no one (AC-PS002)", func(t *testing.T) {
		t.Parallel()
		store, e1, d1 := statsMatches(t)
		svc, _ := newService(store, testNow)

		if _, err := svc.SetResult(t.Context(), userCreator, roomLive, e1, resultOf(d1, strPtr("B"))); err != nil {
			t.Fatalf("change to B: %v", err)
		}
		requireStats(t, svc, userAnna,
			stats(userCara, 1, 1), stats(userDan, 1, 1),
			stats(userAnna, 0, 1), stats(userBen, 0, 1), stats(userCreator, 0, 0), stats(userOutsider, 0, 0))

		if _, err := svc.SetResult(t.Context(), userCreator, roomLive, e1, resultOf(d1, nil)); err != nil {
			t.Fatalf("clear: %v", err)
		}
		noneCount := [][3]int64{
			stats(userAnna, 0, 0), stats(userBen, 0, 0), stats(userCara, 0, 0),
			stats(userCreator, 0, 0), stats(userDan, 0, 0), stats(userOutsider, 0, 0),
		}
		requireStats(t, svc, userAnna, noneCount...)

		if _, err := svc.SetResult(t.Context(), userCreator, roomLive, e1, resultOf(d1, strPtr("A"))); err != nil {
			t.Fatalf("declare again: %v", err)
		}
		requireStats(t, svc, userAnna,
			stats(userAnna, 1, 1), stats(userBen, 1, 1),
			stats(userCara, 0, 1), stats(userCreator, 0, 0), stats(userDan, 0, 1), stats(userOutsider, 0, 0))
		if err := svc.Delete(t.Context(), userCreator, roomLive, e1); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		requireStats(t, svc, userAnna, noneCount...)
	})

	t.Run("a player who left the room keeps the appearance and is listed with it after a rejoin; a player who left or was removed from the match after the draw keeps it (AC-PS003, REQ-PS012)", func(t *testing.T) {
		t.Parallel()
		store, e1, _ := statsMatches(t)
		svc, _ := newService(store, testNow)

		store.setMember(userBen, false)
		requireStats(t, svc, userAnna,
			stats(userAnna, 1, 1),
			stats(userCara, 0, 1), stats(userCreator, 0, 0), stats(userDan, 0, 1), stats(userOutsider, 0, 0))
		store.joinRoom(userBen, testNow)
		requireStats(t, svc, userAnna,
			stats(userAnna, 1, 1), stats(userBen, 1, 1),
			stats(userCara, 0, 1), stats(userCreator, 0, 0), stats(userDan, 0, 1), stats(userOutsider, 0, 0))

		// A leave and a removal are refused once the match has started, so they run on a clock
		// before its start time, which is after the draw.
		early, _ := newService(store, pastTime.Add(-time.Minute))
		if err := early.Leave(t.Context(), userAnna, roomLive, e1); err != nil {
			t.Fatalf("Leave: %v", err)
		}
		if err := early.Remove(t.Context(), userCreator, roomLive, e1, userDan); err != nil {
			t.Fatalf("Remove: %v", err)
		}
		requireStats(t, svc, userAnna,
			stats(userAnna, 1, 1), stats(userBen, 1, 1),
			stats(userCara, 0, 1), stats(userCreator, 0, 0), stats(userDan, 0, 1), stats(userOutsider, 0, 0))
	})

	t.Run("a match with many result rows gives each player of its draw 1 appearance, with a clear between them (REQ-PS010, REQ-PS011)", func(t *testing.T) {
		t.Parallel()
		store, match, draw := finishedMatch()
		svc, _ := newService(store, testNow)
		creatorWon := [][3]int64{
			stats(userCreator, 1, 1), stats(userAnna, 0, 1), stats(userBen, 0, 0), stats(userCara, 0, 0), stats(userDan, 0, 0),
		}
		annaWon := [][3]int64{
			stats(userAnna, 1, 1), stats(userBen, 0, 0), stats(userCara, 0, 0), stats(userCreator, 0, 1), stats(userDan, 0, 0),
		}
		noResult := [][3]int64{
			stats(userAnna, 0, 0), stats(userBen, 0, 0), stats(userCara, 0, 0), stats(userCreator, 0, 0), stats(userDan, 0, 0),
		}
		steps := []struct {
			team *string
			want [][3]int64
		}{
			{strPtr("A"), creatorWon},
			{strPtr("B"), annaWon},
			{strPtr("A"), creatorWon},
			{nil, noResult},
			{strPtr("B"), annaWon},
		}
		for i, step := range steps {
			if _, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, step.team)); err != nil {
				t.Fatalf("step %d SetResult %v: %v", i, step.team, err)
			}
			requireStats(t, svc, userBen, step.want...)
		}
		if n := len(store.resultsOf(match)); n != len(steps) {
			t.Fatalf("result rows = %d, want %d: one per step", n, len(steps))
		}
	})

	t.Run("appearances add up over the matches of the room and do not change the order: points, then name, surname and user ID (REQ-PS014, REQ-PS032)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		m1 := store.seedMatch("M1", pastTime, 6, 2, userCreator)
		d1 := store.seedDraw(m1, testNow.Add(-time.Hour), []int64{userAnna, userBen}, []int64{userCreator, userDan})
		m2 := store.seedMatch("M2", pastTime, 6, 2, userCreator)
		d2 := store.seedDraw(m2, testNow.Add(-time.Hour), []int64{userCara}, []int64{userAnna, userCreator})
		store.seedResult(m1, d1, events.TeamA)
		store.seedResult(m2, d2, events.TeamA)
		svc, _ := newService(store, testNow)

		// Anna (1 of 2) is listed before Ben and Cara (1 of 1): neither appearances nor the ratio
		// decide the order. The creator (0 of 2) is before Dan (0 of 1) by name.
		requireStats(t, svc, userDan,
			stats(userAnna, 1, 2), stats(userBen, 1, 1), stats(userCara, 1, 1),
			stats(userCreator, 0, 2), stats(userDan, 0, 1))
	})

	t.Run("a result row on an event with no type gives no appearance (REQ-PS011)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		plain := store.seedEvent("Plain", pastTime, 6, userCreator)
		draw := store.seedDraw(plain, testNow.Add(-time.Hour), []int64{userAnna}, []int64{userBen})
		store.seedResult(plain, draw, events.TeamA)
		svc, _ := newService(store, testNow)

		requireStats(t, svc, userAnna,
			stats(userAnna, 0, 0), stats(userBen, 0, 0), stats(userCara, 0, 0), stats(userCreator, 0, 0), stats(userDan, 0, 0))
	})
}
