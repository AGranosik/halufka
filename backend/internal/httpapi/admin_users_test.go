package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/session"
)

const (
	adminToken  = "admin-token"
	memberToken = "member-token"
	listTarget  = "/api/v1/admin/users"
)

// fakeAdminReader is an in-memory account.AdminReader.
type fakeAdminReader struct {
	users   []account.AdminUser
	listErr error
	getErr  error
}

func (f *fakeAdminReader) ListUsers(_ context.Context) ([]account.AdminUser, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.users, nil
}

func (f *fakeAdminReader) GetUser(_ context.Context, id int64) (account.AdminUser, error) {
	if f.getErr != nil {
		return account.AdminUser{}, f.getErr
	}
	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return account.AdminUser{}, account.ErrUserNotFound
}

// adminRouter wires the admin routes to a resolver that knows the admin and a
// member session.
func adminRouter(reader account.AdminReader) http.Handler {
	res := &fakeResolver{users: map[string]session.User{
		adminToken:  {ID: 1, Login: "peter_h", Name: "Peter", Surname: "Hall", IsAdmin: true},
		memberToken: {ID: 2, Login: loginUser, Name: "Anna", Surname: "Kovacs", IsAdmin: false},
	}}
	return NewRouter(Deps{Pinger: okPinger(), Resolver: res, AdminUsers: reader})
}

// newAdminRequest builds a GET from the test peer, with the session cookie when
// token is not empty.
func newAdminRequest(target, token string) *http.Request {
	req, _ := http.NewRequest(http.MethodGet, target, nil)
	req.Host = testHost
	req.RemoteAddr = testPeer
	if token != "" {
		req.Header.Set("Cookie", session.CookieName+"="+token)
	}
	return req
}

func sampleUsers() []account.AdminUser {
	registered := time.Date(2026, time.March, 12, 9, 30, 0, 0, time.UTC)
	return []account.AdminUser{
		{ID: 1, Login: "peter_h", Name: "Peter", Surname: "Hall", Status: account.StatusActive, RegisteredAt: registered},
		{ID: 2, Login: loginUser, Name: "Anna", Surname: "Kovacs", Status: account.StatusActive, RegisteredAt: registered},
		{ID: 3, Login: "lena_b", Name: "Lena", Surname: "Brandt", Status: account.StatusDeleted, RegisteredAt: registered},
	}
}

func TestAdminRoutesRefuseWithoutAdmin(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		target string
		token  string
		status int
		code   string
	}{
		{name: "list without a session", target: listTarget, token: "", status: http.StatusUnauthorized, code: "unauthenticated"},
		{name: "list by a non-admin", target: listTarget, token: memberToken, status: http.StatusForbidden, code: "forbidden"},
		{name: "view without a session", target: listTarget + "/2", token: "", status: http.StatusUnauthorized, code: "unauthenticated"},
		{name: "view by a non-admin", target: listTarget + "/2", token: memberToken, status: http.StatusForbidden, code: "forbidden"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			reader := &fakeAdminReader{users: sampleUsers()}
			rec := serve(adminRouter(reader), newAdminRequest(tt.target, tt.token))
			assertRefusedError(t, rec, tt.status, tt.code, "")
		})
	}
}

func TestListUsersReturnsEveryUserWithoutPasswordFields(t *testing.T) {
	t.Parallel()
	rec := serve(adminRouter(&fakeAdminReader{users: sampleUsers()}), newAdminRequest(listTarget, adminToken))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %q", rec.Code, rec.Body.String())
	}
	var got struct {
		Users []map[string]any `json:"users"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got.Users) != 3 {
		t.Fatalf("got %d users, want 3 (deleted users included, REQ-042)", len(got.Users))
	}
	deleted := got.Users[2]
	if deleted["status"] != account.StatusDeleted {
		t.Errorf("third user status = %v, want deleted", deleted["status"])
	}
	for _, u := range got.Users {
		if len(u) != 5 {
			t.Errorf("row has %d fields, want exactly id, login, name, surname, status: %v", len(u), u)
		}
		for key := range u {
			if strings.Contains(strings.ToLower(key), "password") || strings.Contains(strings.ToLower(key), "hash") {
				t.Errorf("row exposes %q (REQ-043)", key)
			}
		}
	}
}

func TestListUsersEmptyIsAnEmptyArray(t *testing.T) {
	t.Parallel()
	rec := serve(adminRouter(&fakeAdminReader{}), newAdminRequest(listTarget, adminToken))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if body := strings.TrimSpace(rec.Body.String()); !strings.Contains(body, `"users":[]`) {
		t.Errorf("body = %s, want an empty users array, not null", body)
	}
}

func TestGetUserReturnsDetailWithRegistrationTime(t *testing.T) {
	t.Parallel()
	rec := serve(adminRouter(&fakeAdminReader{users: sampleUsers()}), newAdminRequest(listTarget+"/2", adminToken))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %q", rec.Code, rec.Body.String())
	}
	var got struct {
		User struct {
			ID           int64  `json:"id"`
			Login        string `json:"login"`
			Name         string `json:"name"`
			Surname      string `json:"surname"`
			Status       string `json:"status"`
			RegisteredAt string `json:"registeredAt"`
		} `json:"user"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := struct {
		id                   int64
		login, name, surname string
		status, registeredAt string
	}{2, loginUser, "Anna", "Kovacs", account.StatusActive, "2026-03-12T09:30:00Z"}
	if got.User.ID != want.id || got.User.Login != want.login || got.User.Name != want.name ||
		got.User.Surname != want.surname || got.User.Status != want.status {
		t.Errorf("user = %+v, want id %d, login %q, name %q, surname %q, status %q",
			got.User, want.id, want.login, want.name, want.surname, want.status)
	}
	if got.User.RegisteredAt != want.registeredAt {
		t.Errorf("registeredAt = %q, want %q", got.User.RegisteredAt, want.registeredAt)
	}
}

// The view always says whether a reset is open (REQ-069), and carries no token
// or hash. The list does not carry the field.
func TestGetUserSaysWhetherAResetIsOpen(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		open bool
	}{
		{name: "open reset", open: true},
		{name: "no open reset", open: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			users := sampleUsers()
			users[1].ResetOpen = tt.open
			router := adminRouter(&fakeAdminReader{users: users})

			rec := serve(router, newAdminRequest(listTarget+"/2", adminToken))
			if rec.Code != http.StatusOK {
				t.Fatalf("view status = %d, want 200; body %q", rec.Code, rec.Body.String())
			}
			var view struct {
				User map[string]any `json:"user"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&view); err != nil {
				t.Fatalf("decode view: %v", err)
			}
			if got, ok := view.User["resetOpen"].(bool); !ok || got != tt.open {
				t.Errorf("resetOpen = %v, want the boolean %t", view.User["resetOpen"], tt.open)
			}
			keys := slices.Sorted(maps.Keys(view.User))
			want := []string{"id", "login", "name", "registeredAt", "resetOpen", "status", "surname"}
			if !slices.Equal(keys, want) {
				t.Errorf("view fields = %v, want exactly %v", keys, want)
			}

			rec = serve(router, newAdminRequest(listTarget, adminToken))
			if strings.Contains(rec.Body.String(), "resetOpen") {
				t.Errorf("list carries resetOpen: %s", rec.Body.String())
			}
		})
	}
}

func TestGetUserUnknownOrMalformedIdIsNotFound(t *testing.T) {
	t.Parallel()
	tests := []string{"99", "0", "-3", "abc", "1.5", "99999999999999999999999"}
	for _, id := range tests {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			rec := serve(adminRouter(&fakeAdminReader{users: sampleUsers()}), newAdminRequest(listTarget+"/"+id, adminToken))
			assertRefusedError(t, rec, http.StatusNotFound, "not_found", "The user was not found.")
		})
	}
}

func TestAdminReadsReportStoreFailuresAsInternal(t *testing.T) {
	t.Parallel()
	failing := errors.New("connection reset")
	tests := []struct {
		name   string
		reader *fakeAdminReader
		target string
	}{
		{name: "list", reader: &fakeAdminReader{listErr: failing}, target: listTarget},
		{name: "view", reader: &fakeAdminReader{getErr: failing}, target: listTarget + "/2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := serve(adminRouter(tt.reader), newAdminRequest(tt.target, adminToken))
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500; body %q", rec.Code, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "connection reset") {
				t.Errorf("the database error leaked into the response: %q", rec.Body.String())
			}
		})
	}
}

func TestAdminListRefusesOtherMethods(t *testing.T) {
	t.Parallel()
	req, _ := http.NewRequest(http.MethodPost, listTarget, nil)
	req.Host = testHost
	req.RemoteAddr = testPeer
	req.Header.Set("Cookie", session.CookieName+"="+adminToken)
	rec := serve(adminRouter(&fakeAdminReader{}), req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}
