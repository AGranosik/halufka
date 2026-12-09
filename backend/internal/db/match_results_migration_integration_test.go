//go:build integration

package db

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// drawRowQueries return one text line per row of the columns and tables that 0013 to 0016
// added: the event type and team size, the draws and the draw members.
var drawRowQueries = []string{
	`SELECT 'row events.type ' || id::text || ' ' || coalesce(type, '') || ' ' || coalesce(team_size::text, '') FROM events`,
	`SELECT 'row event_team_draws ' || id::text || ' ' || event_id::text || ' ' || drawn_by_user_id::text || ' ' ||
	        drawn_at::text FROM event_team_draws`,
	`SELECT 'row event_team_draw_members ' || id::text || ' ' || draw_id::text || ' ' || user_id::text || ' ' || team
	 FROM event_team_draw_members`,
}

// matchResultsEntry reports whether a snapshot line is a catalog entry that 0017 may add:
// a column, a constraint or an index of event_match_results.
func matchResultsEntry(line string) bool {
	for _, prefix := range []string{
		"column event_match_results.", "constraint event_match_results ", "index event_match_results_",
	} {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

// matchResultsSnapshot is eventsSnapshot plus the rows of drawRowQueries.
func matchResultsSnapshot(ctx context.Context, t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	out := eventsSnapshot(ctx, t, pool)
	for _, q := range drawRowQueries {
		rows, err := pool.Query(ctx, q)
		if err != nil {
			t.Fatalf("draw rows query: %v", err)
		}
		lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatalf("collect draw rows: %v", err)
		}
		out = append(out, lines...)
	}
	slices.Sort(out)
	return out
}

// TestMatchResultsMigrationKeepsExistingData applies 0001 to 0016, writes users, a room, an event
// with no type, a football match with a draw and a deleted football match with a draw, then applies
// 0017 alone (match results spec section 6, section 11, AC-M018, AC-M019). Every existing catalog
// entry and row is unchanged, the only new catalog entries are those of event_match_results, the
// table starts empty (existing football matches have no result), and a result for an existing
// match is accepted. It stops at 0017 (UpTo 17), so a later migration does not change it.
func TestMatchResultsMigrationKeepsExistingData(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := dbtest.NewPool(t, 4)
	m, err := NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()

	if _, err := m.provider.UpTo(ctx, 16); err != nil {
		t.Fatalf("UpTo 16: %v", err)
	}
	if tableExists(ctx, t, pool, "event_match_results") {
		t.Fatal("event_match_results exists before 0017")
	}

	creator := insertUserRow(ctx, t, pool, "res.creator", "Ada", "Nord")
	joiner := insertUserRow(ctx, t, pool, "res.joiner", "Bo", "Ek")
	roomID := insertRoomRow(ctx, t, pool, creator)
	joinedAt := eventCreatedAt

	untyped := insertEventRow(ctx, t, pool, roomID, "Board game night", 10)
	match := insertTypedEventRow(ctx, t, pool, roomID, 10, footballMatch, 2)
	deleted := insertTypedEventRow(ctx, t, pool, roomID, 10, footballMatch, 2)
	for _, id := range []int64{untyped, match, deleted} {
		execOK(ctx, t, pool, insertParticipationSQL, id, creator, "creator", joinedAt, nil, nil)
		execOK(ctx, t, pool, insertParticipationSQL, id, joiner, "participant", joinedAt, nil, nil)
	}
	drawIDs := make(map[int64]int64, 2)
	for _, id := range []int64{match, deleted} {
		drawID := insertDrawRow(ctx, t, pool, id, creator, drawnAt)
		execOK(ctx, t, pool, insertDrawMemberSQL, drawID, creator, "A")
		execOK(ctx, t, pool, insertDrawMemberSQL, drawID, joiner, "B")
		drawIDs[id] = drawID
	}
	execOK(ctx, t, pool, `UPDATE events SET deleted_at = $2 WHERE id = $1`, deleted, drawnAt.Add(time.Hour))
	before := matchResultsSnapshot(ctx, t, pool)

	upToOne(ctx, t, m, 17, "0017_create_event_match_results_table.sql")
	if !tableExists(ctx, t, pool, "event_match_results") {
		t.Fatal("event_match_results is missing after 0017")
	}

	after := matchResultsSnapshot(ctx, t, pool)
	for _, line := range before {
		if !slices.Contains(after, line) {
			t.Errorf("existing entry or row changed or removed: %s", line)
		}
	}
	for _, line := range after {
		if !slices.Contains(before, line) && !matchResultsEntry(line) {
			t.Errorf("new entry outside event_match_results: %s", line)
		}
	}

	if n := queryCount(ctx, t, pool, `SELECT count(*) FROM event_match_results`); n != 0 {
		t.Fatalf("result rows after 0017 = %d, want none (existing football matches have no result, section 11)", n)
	}

	resultID := insertResultRow(ctx, t, pool, match, drawIDs[match], "A", creator, resultDeclaredAt)
	var id, gotDraw int64
	var team *string
	if err := pool.QueryRow(ctx, currentResultSQL, match).Scan(&id, &gotDraw, &team); err != nil {
		t.Fatalf("read current result: %v", err)
	}
	if id != resultID || gotDraw != drawIDs[match] || team == nil || *team != "A" {
		t.Fatalf("current result = id %d draw %d team %v, want id %d draw %d team A", id, gotDraw, team, resultID, drawIDs[match])
	}
}
