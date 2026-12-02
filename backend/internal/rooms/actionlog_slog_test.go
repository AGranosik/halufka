package rooms_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// logAt is the action time of the log tests.
var logAt = time.Date(2026, 12, 2, 9, 15, 30, 0, time.UTC)

// allActions are the eight logged action names of REQ-R035.
var allActions = []rooms.Action{
	rooms.ActionCreateRoom,
	rooms.ActionRenameRoom,
	rooms.ActionDeleteRoom,
	rooms.ActionJoinRoom,
	rooms.ActionLeaveRoom,
	rooms.ActionRemoveMember,
	rooms.ActionCreateInvitation,
	rooms.ActionRevokeInvitation,
}

// dropRecordTime removes the record's own time, so that the line's "time" field is the
// action's time and nothing else. The app's logger renames the record time to "ts"
// (app.NewLogger), and app's tests cover that handler.
func dropRecordTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey && a.Value.Kind() == slog.KindTime {
		return slog.Attr{}
	}
	return a
}

// writeEntries logs the entries through the writer, to a JSON handler, and returns one
// decoded object per line. It fails the test unless there is exactly one line per entry.
func writeEntries(t *testing.T, entries ...rooms.ActionEntry) []map[string]any {
	t.Helper()
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{ReplaceAttr: dropRecordTime}))
	w := rooms.NewSlogActionLogger(logger)
	for _, e := range entries {
		w.LogAction(t.Context(), e)
	}
	raw := strings.TrimSpace(buf.String())
	if raw == "" {
		return nil
	}
	lines := strings.Split(raw, "\n")
	if len(lines) != len(entries) {
		t.Fatalf("log lines = %d, want %d (one per entry): %q", len(lines), len(entries), raw)
	}
	out := make([]map[string]any, 0, len(lines))
	for _, line := range lines {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("log line is not JSON: %q: %v", line, err)
		}
		out = append(out, m)
	}
	return out
}

// keysOf returns the keys of a decoded line, sorted.
func keysOf(m map[string]any) []string {
	return slices.Sorted(maps.Keys(m))
}

func TestSlogActionLoggerWritesTheFieldsOfEachAction(t *testing.T) {
	t.Parallel()
	for _, action := range allActions {
		t.Run(string(action), func(t *testing.T) {
			t.Parallel()
			lines := writeEntries(t, rooms.ActionEntry{UserID: 11, Action: action, RoomID: 42, At: logAt})

			line := lines[0]
			if got := line["user_id"]; got != float64(11) {
				t.Errorf("user_id = %v, want 11", got)
			}
			if got := line["action"]; got != string(action) {
				t.Errorf("action = %v, want %q", got, action)
			}
			if got := line["room_id"]; got != float64(42) {
				t.Errorf("room_id = %v, want 42", got)
			}
			if got := line["time"]; got != "2026-12-02T09:15:30Z" {
				t.Errorf("time = %v, want the action time 2026-12-02T09:15:30Z", got)
			}
			if _, ok := line["target_user_id"]; ok {
				t.Errorf("target_user_id present on %s, want it only on remove_member", action)
			}
			wantKeys := []string{"action", "level", "msg", "room_id", "time", "user_id"}
			if got := keysOf(line); !reflect.DeepEqual(got, wantKeys) {
				t.Errorf("keys = %v, want exactly %v (no token, no digest, no name)", got, wantKeys)
			}
		})
	}
}

func TestSlogActionLoggerTargetUserIDOnlyForRemoveMember(t *testing.T) {
	t.Parallel()
	t.Run("remove_member with a target carries target_user_id", func(t *testing.T) {
		t.Parallel()
		lines := writeEntries(t, rooms.ActionEntry{UserID: 11, Action: rooms.ActionRemoveMember, RoomID: 42, TargetUserID: 13, At: logAt})
		if got := lines[0]["target_user_id"]; got != float64(13) {
			t.Fatalf("target_user_id = %v, want 13", got)
		}
	})

	t.Run("remove_member with no target leaves target_user_id out", func(t *testing.T) {
		t.Parallel()
		lines := writeEntries(t, rooms.ActionEntry{UserID: 11, Action: rooms.ActionRemoveMember, RoomID: 42, At: logAt})
		if _, ok := lines[0]["target_user_id"]; ok {
			t.Fatal("target_user_id present for a zero target, want it left out")
		}
	})

	t.Run("a target on any other action is never written", func(t *testing.T) {
		t.Parallel()
		for _, action := range allActions {
			if action == rooms.ActionRemoveMember {
				continue
			}
			lines := writeEntries(t, rooms.ActionEntry{UserID: 11, Action: action, RoomID: 42, TargetUserID: 13, At: logAt})
			if _, ok := lines[0]["target_user_id"]; ok {
				t.Errorf("target_user_id present on %s, want it only on remove_member", action)
			}
		}
	})
}

func TestSlogActionLoggerOneLinePerEntry(t *testing.T) {
	t.Parallel()
	entries := []rooms.ActionEntry{
		{UserID: 1, Action: rooms.ActionCreateRoom, RoomID: 5, At: logAt},
		{UserID: 2, Action: rooms.ActionJoinRoom, RoomID: 5, At: logAt},
		{UserID: 1, Action: rooms.ActionRemoveMember, RoomID: 5, TargetUserID: 2, At: logAt},
	}
	lines := writeEntries(t, entries...)
	wantActions := []string{"create_room", "join_room", "remove_member"}
	for i, line := range lines {
		if got := line["action"]; got != wantActions[i] {
			t.Errorf("line %d action = %v, want %q", i, got, wantActions[i])
		}
	}
}
