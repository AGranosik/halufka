package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/session"
)

const (
	adminUsersPath = "/api/v1/admin/users"
	adminUserPath  = "/api/v1/admin/users/{id}"
)

// msgUserNotFound is the 404 message for an unknown user id. Placeholder until
// the UI copy is wired in the frontend step.
const msgUserNotFound = "The user was not found."

// adminUserSummary is one row of the admin list (REQ-042). It has no password
// field of any kind (REQ-043).
type adminUserSummary struct {
	ID      int64  `json:"id"`
	Login   string `json:"login"`
	Name    string `json:"name"`
	Surname string `json:"surname"`
	Status  string `json:"status"`
}

// adminUserDetail is the admin view of one user: the summary, the registration
// time (REQ-042) and whether a reset is open (REQ-069). resetOpen is always
// sent; the reset link and its hash never are.
type adminUserDetail struct {
	adminUserSummary
	RegisteredAt string `json:"registeredAt"`
	ResetOpen    bool   `json:"resetOpen"`
}

type adminUsersBody struct {
	Users []adminUserSummary `json:"users"`
}

type adminUserBody struct {
	User adminUserDetail `json:"user"`
}

func summaryOf(u account.AdminUser) adminUserSummary {
	return adminUserSummary{
		ID:      u.ID,
		Login:   u.Login,
		Name:    u.Name,
		Surname: u.Surname,
		Status:  u.Status,
	}
}

func detailOf(u account.AdminUser) adminUserDetail {
	return adminUserDetail{
		adminUserSummary: summaryOf(u),
		RegisteredAt:     u.RegisteredAt.UTC().Format(time.RFC3339Nano),
		ResetOpen:        u.ResetOpen,
	}
}

// listUsersHandler serves GET /api/v1/admin/users. It runs behind RequireAdmin.
type listUsersHandler struct {
	users  account.AdminReader
	logger *slog.Logger
}

func (h listUsersHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.ListUsers(r.Context())
	if err != nil {
		failInternal(w, r, h.logger, "admin: listing users", err)
		return
	}
	body := adminUsersBody{Users: make([]adminUserSummary, 0, len(users))}
	for _, u := range users {
		body.Users = append(body.Users, summaryOf(u))
	}
	writeJSON(w, http.StatusOK, body)
}

// getUserHandler serves GET /api/v1/admin/users/{id}. It runs behind RequireAdmin.
// A malformed or unknown id is 404.
type getUserHandler struct {
	users  account.AdminReader
	logger *slog.Logger
}

func (h getUserHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUserID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", msgUserNotFound)
		return
	}
	u, err := h.users.GetUser(r.Context(), id)
	if errors.Is(err, account.ErrUserNotFound) {
		writeError(w, http.StatusNotFound, "not_found", msgUserNotFound)
		return
	}
	if err != nil {
		failInternal(w, r, h.logger, "admin: getting user", err)
		return
	}
	writeJSON(w, http.StatusOK, adminUserBody{User: detailOf(u)})
}

// parseUserID accepts a positive decimal id and nothing else.
func parseUserID(s string) (int64, bool) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id < 1 {
		return 0, false
	}
	return id, true
}

// mountAdmin registers the admin read routes. Each one sits behind RequireAdmin:
// no session is 401 and a logged-in non-admin is 403 (REQ-041).
func mountAdmin(mux *http.ServeMux, d Deps, logger *slog.Logger) {
	if d.Resolver == nil || d.AdminUsers == nil {
		return
	}
	guard := session.NewGuard(d.Resolver, authRefuser{logger: logger})
	mux.Handle("GET "+adminUsersPath, guard.RequireAdmin(listUsersHandler{users: d.AdminUsers, logger: logger}))
	mux.HandleFunc(adminUsersPath, methodNotAllowed(http.MethodGet))
	mux.Handle("GET "+adminUserPath, guard.RequireAdmin(getUserHandler{users: d.AdminUsers, logger: logger}))
	mux.HandleFunc(adminUserPath, methodNotAllowed(http.MethodGet))
}
