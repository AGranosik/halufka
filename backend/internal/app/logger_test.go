package app

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// TestRoomActionLineKeepsItsTimeField covers REQ-R035 through the app's logger: the
// action's time is written once, under "time", and the record's own time once, under
// "ts". The app's handler must not rename the action's time field to "ts".
func TestRoomActionLineKeepsItsTimeField(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	actionLogger := rooms.NewSlogActionLogger(NewLogger(&buf, slog.LevelInfo))

	actionLogger.LogAction(context.Background(), rooms.ActionEntry{
		UserID:       11,
		Action:       rooms.ActionRemoveMember,
		RoomID:       42,
		TargetUserID: 13,
		At:           time.Date(2026, 12, 2, 9, 15, 30, 0, time.UTC),
	})

	line := strings.TrimSpace(buf.String())
	if n := strings.Count(line, `"time":`); n != 1 {
		t.Fatalf(`"time" keys = %d, want 1: %s`, n, line)
	}
	if n := strings.Count(line, `"ts":`); n != 1 {
		t.Fatalf(`"ts" keys = %d, want 1: %s`, n, line)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("line is not JSON: %v: %s", err, line)
	}
	if got := m["time"]; got != "2026-12-02T09:15:30Z" {
		t.Fatalf("time = %v, want the action time", got)
	}
	if got := m["target_user_id"]; got != float64(13) {
		t.Fatalf("target_user_id = %v, want 13", got)
	}
}
