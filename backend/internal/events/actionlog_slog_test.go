package events_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// logLines writes the entries through a JSON slog logger and returns the decoded lines.
func logLines(t *testing.T, entries ...events.ActionEntry) []map[string]any {
	t.Helper()
	var buf bytes.Buffer
	l := events.NewSlogActionLogger(slog.New(slog.NewJSONHandler(&buf, nil)))
	for _, e := range entries {
		l.LogAction(t.Context(), e)
	}
	var out []map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("decoding log line %q: %v", line, err)
		}
		out = append(out, rec)
	}
	return out
}

// keysOf returns the sorted attribute names of a decoded line, without the slog keys.
func keysOf(rec map[string]any) []string {
	keys := slices.Collect(maps.Keys(rec))
	keep := keys[:0]
	for _, k := range keys {
		if k != "time" && k != "level" && k != "msg" {
			keep = append(keep, k)
		}
	}
	slices.Sort(keep)
	return keep
}

func TestSlogActionLogger(t *testing.T) {
	t.Parallel()

	t.Run("each action writes one line with the user, the action, the room, the event and the time (REQ-E048)", func(t *testing.T) {
		t.Parallel()
		lines := logLines(t, events.ActionEntry{UserID: 7, Action: events.ActionJoin, RoomID: 3, EventID: 9, At: testNow})
		if len(lines) != 1 {
			t.Fatalf("lines = %d, want 1", len(lines))
		}
		rec := lines[0]
		if rec["user_id"] != float64(7) || rec["action"] != "join_event" || rec["room_id"] != float64(3) || rec["event_id"] != float64(9) {
			t.Fatalf("line = %v, want user_id, action, room_id and event_id", rec)
		}
		if rec["time"] != "2026-12-03T10:00:00Z" {
			t.Fatalf("time = %v, want the action time in RFC 3339", rec["time"])
		}
		if _, ok := rec["target_user_id"]; ok {
			t.Fatal("a join line carries target_user_id")
		}
	})

	t.Run("the remove line adds target_user_id, and no line carries a login, a name or a surname (REQ-E048, REQ-E049)", func(t *testing.T) {
		t.Parallel()
		lines := logLines(t,
			events.ActionEntry{UserID: 1, Action: events.ActionRemove, RoomID: 3, EventID: 9, TargetUserID: 4, At: testNow},
			events.ActionEntry{UserID: 1, Action: events.ActionCreate, RoomID: 3, EventID: 9, At: testNow},
		)
		if len(lines) != 2 {
			t.Fatalf("lines = %d, want 2", len(lines))
		}
		if got := lines[0]["target_user_id"]; got != float64(4) {
			t.Fatalf("remove line target_user_id = %v, want 4", got)
		}
		want := []string{"action", "event_id", "room_id", "target_user_id", "user_id"}
		if got := keysOf(lines[0]); !slices.Equal(got, want) {
			t.Fatalf("remove line keys = %v, want %v", got, want)
		}
		for _, rec := range lines {
			for _, banned := range []string{"login", "name", "surname"} {
				if _, ok := rec[banned]; ok {
					t.Fatalf("line carries %q: %v", banned, rec)
				}
			}
		}
	})

	t.Run("the draw line adds draw_id, and carries no name and no team list (AC-T016, REQ-T057)", func(t *testing.T) {
		t.Parallel()
		lines := logLines(t, events.ActionEntry{UserID: 1, Action: events.ActionDrawTeams, RoomID: 3, EventID: 9, DrawID: 12, At: testNow})
		if len(lines) != 1 {
			t.Fatalf("lines = %d, want 1", len(lines))
		}
		rec := lines[0]
		if rec["action"] != "draw_teams" || rec["draw_id"] != float64(12) || rec["event_id"] != float64(9) || rec["room_id"] != float64(3) || rec["user_id"] != float64(1) {
			t.Fatalf("draw line = %v, want action draw_teams with user, room, event and draw IDs", rec)
		}
		if rec["time"] != "2026-12-03T10:00:00Z" {
			t.Fatalf("time = %v, want the draw time in RFC 3339", rec["time"])
		}
		want := []string{"action", "draw_id", "event_id", "room_id", "user_id"}
		if got := keysOf(rec); !slices.Equal(got, want) {
			t.Fatalf("draw line keys = %v, want %v", got, want)
		}
	})

	t.Run("only the draw line carries draw_id", func(t *testing.T) {
		t.Parallel()
		lines := logLines(t, events.ActionEntry{UserID: 1, Action: events.ActionEdit, RoomID: 3, EventID: 9, DrawID: 12, At: testNow})
		if _, ok := lines[0]["draw_id"]; ok {
			t.Fatalf("edit line = %v, want no draw_id", lines[0])
		}
	})

	t.Run("the result lines add draw_id and result_id, and carry no name and no team list (AC-M016, REQ-M075)", func(t *testing.T) {
		t.Parallel()
		lines := logLines(t,
			events.ActionEntry{UserID: 1, Action: events.ActionDeclareResult, RoomID: 3, EventID: 9, DrawID: 12, ResultID: 40, At: testNow},
			events.ActionEntry{UserID: 1, Action: events.ActionClearResult, RoomID: 3, EventID: 9, DrawID: 12, ResultID: 41, At: testNow},
		)
		if len(lines) != 2 {
			t.Fatalf("lines = %d, want 2", len(lines))
		}
		want := []string{"action", "draw_id", "event_id", "result_id", "room_id", "user_id"}
		for i, action := range []string{"declare_result", "clear_result"} {
			rec := lines[i]
			if rec["action"] != action || rec["draw_id"] != float64(12) || rec["result_id"] != float64(40+i) ||
				rec["event_id"] != float64(9) || rec["room_id"] != float64(3) || rec["user_id"] != float64(1) {
				t.Fatalf("result line = %v, want action %s with user, room, event, draw and result IDs", rec, action)
			}
			if rec["time"] != "2026-12-03T10:00:00Z" {
				t.Fatalf("time = %v, want the declaration time in RFC 3339", rec["time"])
			}
			if got := keysOf(rec); !slices.Equal(got, want) {
				t.Fatalf("result line keys = %v, want %v", got, want)
			}
		}
	})

	t.Run("only the result lines carry result_id", func(t *testing.T) {
		t.Parallel()
		lines := logLines(t, events.ActionEntry{UserID: 1, Action: events.ActionDrawTeams, RoomID: 3, EventID: 9, DrawID: 12, ResultID: 40, At: testNow})
		if _, ok := lines[0]["result_id"]; ok {
			t.Fatalf("draw line = %v, want no result_id", lines[0])
		}
	})

	t.Run("a nil logger drops every line without a panic", func(t *testing.T) {
		t.Parallel()
		events.NewSlogActionLogger(nil).LogAction(t.Context(), events.ActionEntry{Action: events.ActionCreate, At: testNow})
	})
}
