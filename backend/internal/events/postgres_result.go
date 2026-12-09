package events

import (
	"context"
	"fmt"
)

// The SQL of the results of a football match and the points of a room, on the table of migration
// 0017 (docs/spec/match-results.md section 6). Points are not stored: they are computed here, when
// read (REQ-M044).
const (
	// latestResultSQL is the result row with the highest ID, a clear included (REQ-M030). It reads
	// one entry of event_match_results_event_id_id_idx. A clear has no winning team.
	latestResultSQL = `
SELECT id, draw_id, COALESCE(winning_team, ''), declared_at
FROM event_match_results
WHERE event_id = $1
ORDER BY id DESC
LIMIT 1`

	insertResultSQL = `
INSERT INTO event_match_results (event_id, draw_id, winning_team, declared_by_user_id, declared_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id`

	// pointsSQL is the points list of a room (REQ-M040 to REQ-M045, REQ-M051, REQ-M052). The CTE
	// takes the current result of each football match of the room that is not deleted (its row with
	// the highest ID, read from event_match_results_event_id_id_idx), and counts, per user, the
	// member rows of the winning team of the draw that the result names. A clear names no team, so
	// it joins no member. A player is a stored member of the team, whether or not the player is
	// still a participant or a member (REQ-M040). The list is every active member of the room: the
	// membership is open, the room is not deleted, and the account is not soft-deleted (REQ-M051,
	// rooms section 6), with 0 points when the member won nothing. The order is points, highest
	// first, then name and surname in their column collation (halufka_ci_ai), then user ID.
	pointsSQL = `
WITH won AS (
    SELECT m.user_id, count(*) AS points
    FROM events e
    CROSS JOIN LATERAL (
        SELECT r.draw_id, r.winning_team
        FROM event_match_results r
        WHERE r.event_id = e.id
        ORDER BY r.id DESC
        LIMIT 1) cur
    JOIN event_team_draw_members m ON m.draw_id = cur.draw_id AND m.team = cur.winning_team
    WHERE e.room_id = $1 AND e.type = 'football_match' AND e.deleted_at IS NULL
    GROUP BY m.user_id)
SELECT u.id, u.login, u.name, u.surname, COALESCE(w.points, 0) AS points
FROM room_memberships rm
JOIN rooms ro ON ro.id = rm.room_id
JOIN users u ON u.id = rm.user_id
LEFT JOIN won w ON w.user_id = u.id
WHERE rm.room_id = $1 AND rm.ended_at IS NULL AND ro.deleted_at IS NULL AND u.status = 'active'
ORDER BY points DESC, u.name, u.surname, u.id`
)

func (t pgTx) LatestResult(ctx context.Context, eventID int64) (Result, error) {
	var r Result
	var team string
	err := t.tx.QueryRow(ctx, latestResultSQL, eventID).Scan(&r.ID, &r.DrawID, &team, &r.DeclaredAt)
	if err != nil {
		return Result{}, readError("reading latest result", err)
	}
	r.WinningTeam = Team(team)
	r.DeclaredAt = r.DeclaredAt.UTC()
	return r, nil
}

func (t pgTx) InsertResult(ctx context.Context, in NewResult) (int64, error) {
	var team *string
	if in.WinningTeam != "" {
		s := string(in.WinningTeam)
		team = &s
	}
	var id int64
	err := t.tx.QueryRow(ctx, insertResultSQL, in.EventID, in.DrawID, team, in.DeclaredBy, in.DeclaredAt).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("inserting result: %w", err)
	}
	return id, nil
}

func (t pgTx) Points(ctx context.Context, roomID int64) ([]MemberPoints, error) {
	rows, err := t.tx.Query(ctx, pointsSQL, roomID)
	if err != nil {
		return nil, fmt.Errorf("listing points: %w", err)
	}
	defer rows.Close()
	out := []MemberPoints{}
	for rows.Next() {
		var p MemberPoints
		if err := rows.Scan(&p.UserID, &p.Login, &p.Name, &p.Surname, &p.Points); err != nil {
			return nil, fmt.Errorf("scanning points: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing points: %w", err)
	}
	return out, nil
}
