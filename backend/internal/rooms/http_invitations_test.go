package rooms_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// checkBody is the JSON body of routes R10 and R11 for token.
func checkBody(token string) string {
	return fmt.Sprintf(`{"token":%q}`, token)
}

// malformedCheck is a Check that classes its token as malformed.
func malformedCheck(context.Context, int64, string) (rooms.LinkRoom, error) {
	return rooms.LinkRoom{}, fmt.Errorf("checking invitation: %w", rooms.ErrMalformedToken)
}

func TestCheckInvitation(t *testing.T) {
	t.Parallel()
	token := newTestToken(t, 0x44)
	rateLimited := func(e *routeEnv, after time.Duration) {
		e.limiter.allowed = false
		e.limiter.retryAfter = after
	}
	validLink := func(t *testing.T, e *routeEnv) {
		e.joins.check = func(_ context.Context, userID int64, got string) (rooms.LinkRoom, error) {
			if userID != userAlice || got != token {
				t.Errorf("Check got user %d and token %q", userID, got)
			}
			return rooms.LinkRoom{RoomID: 7, RoomName: "Trip", IsMember: false}, nil
		}
	}
	tests := []struct {
		name         string
		call         call
		setup        func(t *testing.T, e *routeEnv)
		want         expect
		wantRetry    string
		wantService  int
		wantFailures int
	}{
		{
			name:        "a valid link shows the room and answers 200 (REQ-R002, REQ-R071)",
			call:        signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody(token)),
			setup:       validLink,
			want:        expect{status: http.StatusOK, json: `{"roomId":7,"roomName":"Trip","isMember":false}`},
			wantService: 1,
		},
		{
			name: "a current member sees isMember true (REQ-R016)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody(token)),
			setup: func(_ *testing.T, e *routeEnv) {
				e.joins.check = func(context.Context, int64, string) (rooms.LinkRoom, error) {
					return rooms.LinkRoom{RoomID: 7, RoomName: "Trip", IsMember: true}, nil
				}
			},
			want:        expect{status: http.StatusOK, json: `{"roomId":7,"roomName":"Trip","isMember":true}`},
			wantService: 1,
		},
		{
			name: "a malformed token gets 400 validation_failed, and is not counted (REQ-R076)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody("short")),
			setup: func(_ *testing.T, e *routeEnv) {
				e.joins.check = malformedCheck
			},
			want:        expect{status: http.StatusBadRequest, code: "validation_failed", message: textLinkNotValid},
			wantService: 1,
		},
		{
			name:        "a missing token field gets 400 validation_failed, and is not counted (REQ-R076)",
			call:        signedIn(http.MethodPost, "/api/v1/invitations/check", `{}`),
			setup:       func(_ *testing.T, e *routeEnv) { e.joins.check = malformedCheck },
			want:        expect{status: http.StatusBadRequest, code: "validation_failed", message: textLinkNotValid},
			wantService: 1,
		},
		{
			name:        "a token that is not text gets 400 and the service is not called (REQ-R076)",
			call:        signedIn(http.MethodPost, "/api/v1/invitations/check", `{"token":5}`),
			want:        expect{status: http.StatusBadRequest, code: "validation_failed", message: textLinkNotValid},
			wantService: 0,
		},
		{
			name: "a dead link gets 404 invitation_not_valid and is counted for the rate limit (REQ-R032, REQ-R034)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody(token)),
			setup: func(_ *testing.T, e *routeEnv) {
				e.joins.check = func(context.Context, int64, string) (rooms.LinkRoom, error) {
					return rooms.LinkRoom{}, fmt.Errorf("checking invitation: %w", rooms.ErrInvitationNotValid)
				}
			},
			want:         expect{status: http.StatusNotFound, code: "invitation_not_valid", message: textLinkNotValid},
			wantService:  1,
			wantFailures: 1,
		},
		{
			name: "a rate-limited request gets 429 with Retry-After, and the service is not called (REQ-R034)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody(token)),
			setup: func(t *testing.T, e *routeEnv) {
				rateLimited(e, 90*time.Second)
				validLink(t, e)
			},
			want:        expect{status: http.StatusTooManyRequests, code: "rate_limited", message: textTooMany},
			wantRetry:   "90",
			wantService: 0,
		},
		{
			name: "while the limit applies, a valid link is refused too with 429 (ANSWER-R82)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody(token)),
			setup: func(t *testing.T, e *routeEnv) {
				rateLimited(e, time.Minute)
				validLink(t, e)
			},
			want:        expect{status: http.StatusTooManyRequests, code: "rate_limited", message: textTooMany},
			wantRetry:   "60",
			wantService: 0,
		},
		{
			name: "the limit is checked before the token is classed: 429, not 400 (ANSWER-R80)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/check", `{"token":5}`),
			setup: func(_ *testing.T, e *routeEnv) {
				rateLimited(e, time.Minute)
			},
			want:        expect{status: http.StatusTooManyRequests, code: "rate_limited", message: textTooMany},
			wantRetry:   "60",
			wantService: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := newRouteEnv(t, nil)
			if tc.setup != nil {
				tc.setup(t, env)
			}
			rec := env.send(tc.call)
			assertResponse(t, rec, tc.want)
			if tc.wantRetry != "" && rec.Header().Get("Retry-After") != tc.wantRetry {
				t.Fatalf("Retry-After = %q, want %q", rec.Header().Get("Retry-After"), tc.wantRetry)
			}
			if len(env.limiter.checks) != 1 || env.limiter.checks[0] != testClientAddr {
				t.Fatalf("limit checks = %v, want one check for %v", env.limiter.checks, testClientAddr)
			}
			if len(env.joins.calls) != tc.wantService {
				t.Fatalf("Check calls = %d, want %d", len(env.joins.calls), tc.wantService)
			}
			if len(env.limiter.failures) != tc.wantFailures {
				t.Fatalf("failures recorded = %d, want %d", len(env.limiter.failures), tc.wantFailures)
			}
			if tc.wantFailures > 0 && env.limiter.failures[0] != testClientAddr {
				t.Fatalf("failure recorded for %v, want %v", env.limiter.failures[0], testClientAddr)
			}
		})
	}
}

// TestCheckInvitationRetryAfter checks that Retry-After is whole seconds, rounded up, and at least one.
func TestCheckInvitationRetryAfter(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		after time.Duration
		want  string
	}{
		{"rounds a fraction of a second up", 1500 * time.Millisecond, "2"},
		{"a whole number of seconds is kept", 30 * time.Second, "30"},
		{"never less than one second", 0, "1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := newRouteEnv(t, nil)
			env.limiter.allowed = false
			env.limiter.retryAfter = tc.after
			rec := env.send(signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody(newTestToken(t, 0x44))))
			assertResponse(t, rec, expect{status: http.StatusTooManyRequests, code: "rate_limited", message: textTooMany})
			if got := rec.Header().Get("Retry-After"); got != tc.want {
				t.Fatalf("Retry-After = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestCheckInvitationGuards checks that the rate limit runs after the Origin and the
// session checks (REQ-R033): a refused request is not counted or looked at by the limit.
func TestCheckInvitationGuards(t *testing.T) {
	t.Parallel()
	body := checkBody(newTestToken(t, 0x44))
	t.Run("a foreign Origin gets 403 and the limit is not consulted (REQ-R033)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		rec := env.send(call{method: http.MethodPost, path: "/api/v1/invitations/check", body: body, origin: "https://evil.example", session: true})
		assertResponse(t, rec, expect{status: http.StatusForbidden})
		if len(env.limiter.checks) != 0 || len(env.joins.calls) != 0 {
			t.Fatalf("limit checks = %d, service calls = %d; want none", len(env.limiter.checks), len(env.joins.calls))
		}
	})
	t.Run("no session gets 401 and the limit is not consulted (REQ-R048)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		rec := env.send(call{method: http.MethodPost, path: "/api/v1/invitations/check", body: body, origin: allowedOrigin})
		assertResponse(t, rec, expect{status: http.StatusUnauthorized})
		if len(env.limiter.checks) != 0 {
			t.Fatalf("limit checks = %d, want none", len(env.limiter.checks))
		}
	})
}

// TestCheckInvitationNeverShowsOrLogsTheToken checks REQ-R036 and REQ-R050: the
// token is not in a response other than the creation response, and not in a log line.
func TestCheckInvitationNeverShowsOrLogsTheToken(t *testing.T) {
	t.Parallel()
	token := newTestToken(t, 0x45)
	t.Run("the success body has no token (REQ-R050)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.joins.check = func(context.Context, int64, string) (rooms.LinkRoom, error) {
			return rooms.LinkRoom{RoomID: 7, RoomName: "Trip"}, nil
		}
		rec := env.send(signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody(token)))
		if strings.Contains(rec.Body.String(), token) {
			t.Fatalf("response carries the token: %s", rec.Body.String())
		}
	})
	t.Run("a failure is logged without the token (REQ-R036)", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		env := newRouteEnv(t, slog.New(slog.NewTextHandler(&buf, nil)))
		env.joins.check = func(context.Context, int64, string) (rooms.LinkRoom, error) {
			return rooms.LinkRoom{}, errors.New("store exploded")
		}
		rec := env.send(signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody(token)))
		assertResponse(t, rec, expect{status: http.StatusInternalServerError, code: "internal", message: textServer})
		if !strings.Contains(buf.String(), "store exploded") {
			t.Fatalf("log does not carry the failure: %s", buf.String())
		}
		if strings.Contains(buf.String(), token) {
			t.Fatalf("log carries the token: %s", buf.String())
		}
	})
}

func TestJoinInvitation(t *testing.T) {
	t.Parallel()
	token := newTestToken(t, 0x46)
	tests := []struct {
		name      string
		call      call
		setup     func(t *testing.T, e *routeEnv)
		want      expect
		wantJoins int
	}{
		{
			name: "a new member joins and gets 200 with joined true (REQ-R002, REQ-R017, REQ-R071)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/join", checkBody(token)),
			setup: func(t *testing.T, e *routeEnv) {
				e.joins.join = func(_ context.Context, userID int64, got string) (rooms.JoinResult, error) {
					if userID != userAlice || got != token {
						t.Errorf("Join got user %d and token %q", userID, got)
					}
					return rooms.JoinResult{RoomID: 7, RoomName: "Trip", Joined: true}, nil
				}
			},
			want:      expect{status: http.StatusOK, json: `{"roomId":7,"roomName":"Trip","joined":true}`},
			wantJoins: 1,
		},
		{
			name: "a current member gets 200 with joined false and no change (REQ-R016, REQ-R071)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/join", checkBody(token)),
			setup: func(_ *testing.T, e *routeEnv) {
				e.joins.join = func(context.Context, int64, string) (rooms.JoinResult, error) {
					return rooms.JoinResult{RoomID: 7, RoomName: "Trip", Joined: false}, nil
				}
			},
			want:      expect{status: http.StatusOK, json: `{"roomId":7,"roomName":"Trip","joined":false}`},
			wantJoins: 1,
		},
		{
			name: "a full room gets 409 room_full (REQ-R025)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/join", checkBody(token)),
			setup: func(_ *testing.T, e *routeEnv) {
				e.joins.join = func(context.Context, int64, string) (rooms.JoinResult, error) {
					return rooms.JoinResult{}, fmt.Errorf("joining room: %w", rooms.ErrRoomFull)
				}
			},
			want:      expect{status: http.StatusConflict, code: "room_full", message: textRoomFull},
			wantJoins: 1,
		},
		{
			name: "the 21st room gets 409 room_limit_reached (REQ-R026)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/join", checkBody(token)),
			setup: func(_ *testing.T, e *routeEnv) {
				e.joins.join = func(context.Context, int64, string) (rooms.JoinResult, error) {
					return rooms.JoinResult{}, fmt.Errorf("joining room: %w", rooms.ErrRoomLimitReached)
				}
			},
			want:      expect{status: http.StatusConflict, code: "room_limit_reached", message: textRoomLimit},
			wantJoins: 1,
		},
		{
			name: "a dead link gets 404 invitation_not_valid (REQ-R032)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/join", checkBody(token)),
			setup: func(_ *testing.T, e *routeEnv) {
				e.joins.join = func(context.Context, int64, string) (rooms.JoinResult, error) {
					return rooms.JoinResult{}, fmt.Errorf("joining room: %w", rooms.ErrInvitationNotValid)
				}
			},
			want:      expect{status: http.StatusNotFound, code: "invitation_not_valid", message: textLinkNotValid},
			wantJoins: 1,
		},
		{
			name: "a malformed token gets 400 validation_failed (REQ-R076)",
			call: signedIn(http.MethodPost, "/api/v1/invitations/join", checkBody("short")),
			setup: func(_ *testing.T, e *routeEnv) {
				e.joins.join = func(context.Context, int64, string) (rooms.JoinResult, error) {
					return rooms.JoinResult{}, fmt.Errorf("joining room: %w", rooms.ErrMalformedToken)
				}
			},
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textLinkNotValid},
			wantJoins: 1,
		},
		{
			name:      "a token that is not text gets 400 and the service is not called (REQ-R076)",
			call:      signedIn(http.MethodPost, "/api/v1/invitations/join", `{"token":[1]}`),
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textLinkNotValid},
			wantJoins: 0,
		},
		{
			name:      "malformed JSON gets 400 and the service is not called",
			call:      signedIn(http.MethodPost, "/api/v1/invitations/join", `{"token"`),
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textLinkNotValid},
			wantJoins: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := newRouteEnv(t, nil)
			if tc.setup != nil {
				tc.setup(t, env)
			}
			rec := env.send(tc.call)
			assertResponse(t, rec, tc.want)
			if len(env.joins.calls) != tc.wantJoins {
				t.Fatalf("Join calls = %d, want %d", len(env.joins.calls), tc.wantJoins)
			}
		})
	}
}

// TestJoinInvitationHasNoRateLimit checks that R11 keeps no failed-attempt count and
// returns no 429 (REQ-R034): the limit is not consulted, even while it is applied.
func TestJoinInvitationHasNoRateLimit(t *testing.T) {
	t.Parallel()
	t.Run("a full room is 409 room_full, never 429, and the limit is not consulted", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.limiter.allowed = false
		env.limiter.retryAfter = time.Minute
		env.joins.join = func(context.Context, int64, string) (rooms.JoinResult, error) {
			return rooms.JoinResult{}, rooms.ErrRoomFull
		}
		rec := env.send(signedIn(http.MethodPost, "/api/v1/invitations/join", checkBody(newTestToken(t, 0x46))))
		assertResponse(t, rec, expect{status: http.StatusConflict, code: "room_full", message: textRoomFull})
		if len(env.limiter.checks) != 0 || len(env.limiter.failures) != 0 {
			t.Fatalf("limit checks = %d, failures = %d; want none", len(env.limiter.checks), len(env.limiter.failures))
		}
	})
	t.Run("a dead link is 404, and is not counted for the rate limit", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.joins.join = func(context.Context, int64, string) (rooms.JoinResult, error) {
			return rooms.JoinResult{}, rooms.ErrInvitationNotValid
		}
		rec := env.send(signedIn(http.MethodPost, "/api/v1/invitations/join", checkBody(newTestToken(t, 0x46))))
		assertResponse(t, rec, expect{status: http.StatusNotFound, code: "invitation_not_valid", message: textLinkNotValid})
		if len(env.limiter.failures) != 0 {
			t.Fatalf("failures recorded = %d, want none", len(env.limiter.failures))
		}
	})
}

// TestRemovedMemberThroughTheRoutes checks that the handlers reach the rejoin rule of
// the join service (REQ-R031): a link created before the removal is refused at the
// check and at the join, and a link created after it is accepted. The service is real
// and runs over the fake store.
func TestRemovedMemberThroughTheRoutes(t *testing.T) {
	t.Parallel()
	removedAt := testNow.Add(-time.Hour)
	t.Run("a link created before the removal is refused with 404 at check and join (REQ-R031)", func(t *testing.T) {
		t.Parallel()
		token := newTestToken(t, 0x47)
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedRemoved(trip, userBob, removedAt)
		store.seedLink(trip, hashOf(t, token), removedAt.Add(-time.Hour), false)
		env := newRouteEnv(t, nil)
		env.user = session.User{ID: userBob, Login: fakeLogins[userBob]}
		env.handler = env.mount(t, newJoinService(store, testNow), nil)

		check := env.send(signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody(token)))
		assertResponse(t, check, expect{status: http.StatusNotFound, code: "invitation_not_valid", message: textLinkNotValid})
		if len(env.limiter.failures) != 1 {
			t.Fatalf("check failures recorded = %d, want 1", len(env.limiter.failures))
		}

		join := env.send(signedIn(http.MethodPost, "/api/v1/invitations/join", checkBody(token)))
		assertResponse(t, join, expect{status: http.StatusNotFound, code: "invitation_not_valid", message: textLinkNotValid})
		if n := membershipRows(store, trip, userBob); n != 1 {
			t.Fatalf("membership rows of bob = %d, want 1 (the removed row only)", n)
		}
	})
	t.Run("a link created after the removal joins again with a new row (REQ-R031, REQ-R077)", func(t *testing.T) {
		t.Parallel()
		token := newTestToken(t, 0x48)
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedRemoved(trip, userBob, removedAt)
		store.seedLink(trip, hashOf(t, token), removedAt.Add(30*time.Minute), false)
		env := newRouteEnv(t, nil)
		env.user = session.User{ID: userBob, Login: fakeLogins[userBob]}
		env.handler = env.mount(t, newJoinService(store, testNow), nil)

		check := env.send(signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody(token)))
		assertResponse(t, check, expect{status: http.StatusOK, json: fmt.Sprintf(`{"roomId":%d,"roomName":"Trip","isMember":false}`, trip)})

		join := env.send(signedIn(http.MethodPost, "/api/v1/invitations/join", checkBody(token)))
		assertResponse(t, join, expect{status: http.StatusOK, json: fmt.Sprintf(`{"roomId":%d,"roomName":"Trip","joined":true}`, trip)})
		if n := membershipRows(store, trip, userBob); n != 2 {
			t.Fatalf("membership rows of bob = %d, want 2 (the earlier row is kept)", n)
		}
		if len(env.limiter.failures) != 0 {
			t.Fatalf("failures recorded = %d, want none", len(env.limiter.failures))
		}
	})
}

// TestCheckInvitationNeedsClientAddress checks that a request with no client address
// is a server fault: the attempt cannot be counted, so it is not answered as allowed.
func TestCheckInvitationNeedsClientAddress(t *testing.T) {
	t.Parallel()
	env := newRouteEnv(t, nil)
	env.clientAddr = netip.Addr{}
	env.joins.check = func(context.Context, int64, string) (rooms.LinkRoom, error) {
		return rooms.LinkRoom{RoomID: 7, RoomName: "Trip"}, nil
	}
	rec := env.send(signedIn(http.MethodPost, "/api/v1/invitations/check", checkBody(newTestToken(t, 0x49))))
	assertResponse(t, rec, expect{status: http.StatusInternalServerError, code: "internal", message: textServer})
	if len(env.joins.calls) != 0 || len(env.limiter.checks) != 0 {
		t.Fatalf("service calls = %d, limit checks = %d; want none", len(env.joins.calls), len(env.limiter.checks))
	}
}
