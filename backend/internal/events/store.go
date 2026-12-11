package events

import (
	"context"
	"time"
)

// Role is a participation's role in an event (section 6). The creator's row is the
// creator identity of the event (OQ-E75 (ii)).
type Role string

// The two roles of a participation row.
const (
	RoleCreator     Role = "creator"
	RoleParticipant Role = "participant"
)

// EventType is the type of an event (REQ-T001, REQ-T014). The empty type is an event with no
// type, which follows docs/spec/events.md unchanged (REQ-T010).
type EventType string

// The event types of this version (REQ-T002). TypeFootballMatch is also the API value.
const (
	TypeNone          EventType = ""
	TypeFootballMatch EventType = "football_match"
)

// EndReason says why a participation ended (REQ-E077). A room leave, removal or delete
// writes no event row, so no room reason is written in v1 (REQ-E028 to REQ-E030).
type EndReason string

// The end reasons this package writes.
const (
	EndLeft         EndReason = "left"
	EndRemoved      EndReason = "removed"
	EndEventDeleted EndReason = "event_deleted"
	// EndRoomMembershipEnded closes an open row that is not counted, when its user joins
	// the event again (REQ-E082).
	EndRoomMembershipEnded EndReason = "room_membership_ended"
)

// Store runs the transactions of the event services. InTx runs fn in one READ
// COMMITTED transaction: it commits when fn returns nil and rolls back when fn returns
// an error, so a failed multi-step action changes nothing (REQ-E074). Event transactions
// are READ COMMITTED, not the REPEATABLE READ of rooms, so that a statement after the
// event lock sees the commit of the action that held the lock (REQ-E080, OQ-E73).
type Store interface {
	InTx(ctx context.Context, fn func(tx Tx) error) error
}

// Tx is the set of reads and writes inside one transaction. PostgresStore implements
// it. The storage rules that the services rely on:
//   - a deleted event (deleted_at set) is hidden from every read (REQ-E064);
//   - a counted participation is one that the room membership counts (REQ-E081). Every count,
//     list and check below counts participations that way, and no other rule decides it;
//   - at most one open participation (ended_at null) per user and event (REQ-E023), and one
//     open creator row per event (REQ-E031).
//
// Times are passed in by the services, from the application clock.
type Tx interface {
	// ActiveMember returns ErrNotFound unless userID is an active member of roomID: the
	// room is live, the membership has no end, and the account is active (REQ-E015, REQ-E066).
	ActiveMember(ctx context.Context, roomID, userID int64) error
	// Event returns the live event eventID of roomID, with its seat count. It returns
	// ErrNotFound when the event is missing, deleted, or in another room.
	Event(ctx context.Context, roomID, eventID int64) (Event, error)
	// LockEvent is Event, and it holds the row lock until the transaction ends. Every event
	// action takes it before it checks membership or participation (REQ-E080).
	LockEvent(ctx context.Context, roomID, eventID int64) (Event, error)
	// CountedParticipation returns the counted participation of userID in eventID (REQ-E081).
	// It returns ErrNotFound when there is none.
	CountedParticipation(ctx context.Context, eventID, userID int64) (Participation, error)
	// Removed reports whether userID has a participation of eventID that ended as removed,
	// which blocks a join again (REQ-E021).
	Removed(ctx context.Context, eventID, userID int64) (bool, error)
	// LatestEndReason returns the end reason of the participation row of userID in eventID with
	// the latest joined_at (the order is spec writer's derivation for EV3). It returns an empty
	// reason when that row is open, and ErrNotFound when the user has no row.
	LatestEndReason(ctx context.Context, eventID, userID int64) (EndReason, error)
	// Seats returns the number of counted participations of eventID (REQ-E006, REQ-E081).
	Seats(ctx context.Context, eventID int64) (int, error)
	// Participants returns the counted participations of eventID, in the order of REQ-E067:
	// the creator first, then by join time, then by user ID.
	Participants(ctx context.Context, eventID int64) ([]Participant, error)
	// Events returns the live events of roomID in the order of REQ-E040, each with its seat count.
	Events(ctx context.Context, roomID int64) ([]Event, error)
	// InsertEvent stores a new event and returns its ID (REQ-E053).
	InsertEvent(ctx context.Context, in NewEvent) (int64, error)
	// InsertParticipation stores a new participation row (REQ-E022). The database refuses it
	// while the user has another open row in the event (REQ-E023).
	InsertParticipation(ctx context.Context, p Participation) error
	// UpdateEvent stores the name, time and maximum of a live event (REQ-E033 to REQ-E036).
	UpdateEvent(ctx context.Context, e Event) error
	// EndParticipation ends the counted participation of userID in eventID with reason. It
	// returns ErrNotFound when there is none.
	EndParticipation(ctx context.Context, eventID, userID int64, at time.Time, reason EndReason) error
	// EndUncountedParticipation closes the open row of userID in eventID when that row is not
	// counted, with reason (REQ-E082). It does nothing when there is no such row. Rows of
	// soft-deleted accounts are left alone (REQ-E032).
	EndUncountedParticipation(ctx context.Context, eventID, userID int64, at time.Time, reason EndReason) error
	// EndOpenParticipations ends every open participation (ended_at null) of eventID, of
	// accounts that are not soft-deleted, with reason (REQ-E038). Soft-deleted accounts keep
	// their rows (REQ-E032).
	EndOpenParticipations(ctx context.Context, eventID int64, at time.Time, reason EndReason) error
	// HideEvent sets deleted_at on a live event (REQ-E038). The row is kept.
	HideEvent(ctx context.Context, eventID int64, at time.Time) error
	// InsertDraw stores a draw and one member row per user of its two teams, and returns the
	// draw ID (REQ-T029). The database refuses a user twice in one draw.
	InsertDraw(ctx context.Context, in NewDraw) (int64, error)
	// LatestDrawID returns the ID of the latest draw of eventID: its draw with the highest ID,
	// whatever the draw times (REQ-T029). It returns ErrNotFound when the event has no draw.
	LatestDrawID(ctx context.Context, eventID int64) (int64, error)
	// Draw returns the draw drawID with its two teams (REQ-T030, REQ-T032). Members whose account
	// is soft-deleted are left out. InEvent is true when the member has a counted participation of
	// the event now (REQ-E081). Each team is sorted by name, then surname (the column collation),
	// then user ID. It returns ErrNotFound when there is no such draw.
	Draw(ctx context.Context, drawID int64) (Draw, error)
	// LatestResult returns the result row of eventID with the highest ID, a clear included
	// (REQ-M030). Its WinningTeam is empty for a clear. It returns ErrNotFound when the event has
	// no result row.
	LatestResult(ctx context.Context, eventID int64) (Result, error)
	// InsertResult stores a result row and returns its ID (REQ-M030). No row is ever changed or
	// deleted. The caller holds the event row lock and has checked that the draw is the latest
	// draw of the event (REQ-M021, REQ-M074); the database does not check it.
	InsertResult(ctx context.Context, in NewResult) (int64, error)
	// Points returns the points list of roomID (REQ-M042, REQ-M051, REQ-M052): every active member
	// of the room, with the number of football matches of the room that are not deleted and whose
	// current result names a winning team of which the member is a player (REQ-M040), and the
	// number of those matches whose result's draw has the member in team A or team B, the
	// appearances (REQ-PS010 to REQ-PS014). Both counts are read in one statement, so that they see
	// the same results (REQ-PS015). The order is points, highest first, then name and surname (the
	// column collation), then user ID; appearances do not change it (REQ-PS032).
	Points(ctx context.Context, roomID int64) ([]MemberPoints, error)
}

// Event is a stored event as the services use it (REQ-E001, section 6). ParticipantCount
// is the seat count: the active participations of active accounts (REQ-E006, REQ-E032).
// TeamSize is the team size of a football match, and 0 for an event with no type, which has
// none (REQ-T015 to REQ-T017); the store keeps 0 as null.
type Event struct {
	ID               int64
	RoomID           int64
	Name             string
	StartsAt         time.Time
	MaximumUsers     int
	ParticipantCount int
	Type             EventType
	TeamSize         int
}

// NewEvent is the input of InsertEvent. Name is already normalised (REQ-E008). Type and
// TeamSize are as in Event.
type NewEvent struct {
	RoomID       int64
	Name         string
	StartsAt     time.Time
	MaximumUsers int
	CreatedAt    time.Time
	Type         EventType
	TeamSize     int
}

// Participation is a participation row: a user's seat in an event (section 6). It is
// counted or not as REQ-E081 says; the store decides that, not the row.
type Participation struct {
	EventID  int64
	UserID   int64
	Role     Role
	JoinedAt time.Time
}

// Participant is a participation as the participant list shows it (REQ-E067).
type Participant struct {
	UserID  int64
	Login   string
	Name    string
	Surname string
	Role    Role
}

// NewDraw is the input of InsertDraw: the event, the user who ran the draw, the time of the
// draw from the application clock, and the user IDs of each team (REQ-T024, REQ-T029, REQ-T032).
type NewDraw struct {
	EventID int64
	DrawnBy int64
	DrawnAt time.Time
	TeamA   []int64
	TeamB   []int64
}

// Draw is a stored team draw as the event page shows it (REQ-T029, REQ-T032). Who ran it is
// stored, not shown, so it is not here.
type Draw struct {
	ID      int64
	DrawnAt time.Time
	TeamA   []DrawMember
	TeamB   []DrawMember
}

// DrawMember is a person in a drawn team (REQ-T030, REQ-T032). InEvent is false when the person
// is no longer a current participant of the event.
type DrawMember struct {
	UserID  int64
	Login   string
	Name    string
	Surname string
	InEvent bool
}

// Team is a team of a draw: team A or team B (REQ-T027). A result names its winning team with it
// (REQ-M020). The values are those of the API and of the team columns.
type Team string

// The two teams of a draw.
const (
	TeamA Team = "A"
	TeamB Team = "B"
)

// Result is a stored result row of a football match (REQ-M030): the draw whose team won, the
// winning team, and when it was declared, from the application clock (REQ-M074). WinningTeam is
// empty for a clear. Who declared is stored, not shown, so it is not here (REQ-M050).
type Result struct {
	ID          int64
	DrawID      int64
	WinningTeam Team
	DeclaredAt  time.Time
}

// NewResult is the input of InsertResult: the event, its latest draw, the winning team (empty for
// a clear), the user who declared, and the time from the application clock (REQ-M030, REQ-M074).
type NewResult struct {
	EventID     int64
	DrawID      int64
	WinningTeam Team
	DeclaredBy  int64
	DeclaredAt  time.Time
}

// MemberPoints is one row of the points list of a room (REQ-M051, REQ-M052, REQ-PS050): an active
// member, their points, 0 or more, and their appearances, 0 or more (REQ-PS010). Both counts come
// from one view of the database, so Points is never above Appearances (REQ-PS015, AC-PS011).
type MemberPoints struct {
	UserID      int64
	Login       string
	Name        string
	Surname     string
	Points      int
	Appearances int
}
