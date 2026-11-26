//go:build smoke

package smoke

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The auth cases (AC-029) run over the HTTPS listener and trust the local
// certificate (REQ-066, AC-043).
//
// They need a fresh stack: they create the one admin account with the admin
// script and leave their accounts behind. They also share the rate limit, 5
// failed attempts per 15 minutes per client address and endpoint (REQ-027).
// One run makes 4 failed logins, 2 failed registrations and 1 failed reset
// check. Keep every endpoint below 5 when you add a case.
const (
	envHTTPSBaseURL = "SMOKE_HTTPS_BASE_URL"
	envCACert       = "SMOKE_CA_CERT"

	// composeDir is the repository root, seen from this package.
	composeDir = "../.."

	sessionCookieName = "halufka_session"

	mismatchMessage   = "The details you entered do not match."
	loginTakenMessage = "This login is already taken"

	requestTimeout     = 15 * time.Second
	adminScriptTimeout = 3 * time.Minute
)

// Routes of the API.
const (
	pathRegister      = "/api/v1/auth/register"
	pathLogin         = "/api/v1/auth/login"
	pathLogout        = "/api/v1/auth/logout"
	pathMe            = "/api/v1/auth/me"
	pathResetCheck    = "/api/v1/password-resets/check"
	pathResetComplete = "/api/v1/password-resets/complete"
	pathAdminUsers    = "/api/v1/admin/users"
)

// TestAuthSmoke creates the admin once and runs the auth flows one after the
// other. Each flow registers its own users, so a failing flow does not break
// the next one.
func TestAuthSmoke(t *testing.T) {
	s := newAuthStack(t)
	s.createAdmin(t)

	t.Run("registration", s.registration)
	t.Run("login", s.login)
	t.Run("failed login", s.failedLogin)
	t.Run("logout", s.logout)
	t.Run("admin list", s.adminList)
	t.Run("admin reset", s.adminReset)
	t.Run("reset completed with the link", s.userCompletesReset)
	t.Run("admin delete", s.adminDelete)
}

// account is what a person types to register or to log in.
type account struct {
	login    string
	password string
	name     string
	surname  string
}

// newAccount returns an account that only the case called tag uses. The tag is
// letters only, because it becomes the surname. The password is random, so no
// account the suite leaves behind has a password that the source gives away.
func newAccount(tag string) account {
	return account{
		login:    "smoke." + strings.ToLower(tag),
		password: rand.Text(),
		name:     "Smoke",
		surname:  tag,
	}
}

func (a account) credentials() map[string]string {
	return map[string]string{"login": a.login, "password": a.password}
}

func (a account) registration() map[string]string {
	return map[string]string{"login": a.login, "password": a.password, "name": a.name, "surname": a.surname}
}

// identity is the body of a reset check for the link that carries token.
func (a account) identity(token string) map[string]string {
	return map[string]string{"token": token, "login": a.login, "name": a.name, "surname": a.surname}
}

type userBody struct {
	ID      int64  `json:"id"`
	Login   string `json:"login"`
	Name    string `json:"name"`
	Surname string `json:"surname"`
	IsAdmin bool   `json:"isAdmin"`
}

type authBody struct {
	User userBody `json:"user"`
}

type adminUser struct {
	ID           int64  `json:"id"`
	Login        string `json:"login"`
	Name         string `json:"name"`
	Surname      string `json:"surname"`
	Status       string `json:"status"`
	RegisteredAt string `json:"registeredAt"`
	ResetOpen    bool   `json:"resetOpen"`
}

type adminUserList struct {
	Users []adminUser `json:"users"`
}

type adminUserView struct {
	User adminUser `json:"user"`
}

// authStack is the running stack as the auth cases see it.
type authStack struct {
	base   *url.URL
	origin string // what a browser sends as Origin from a page of base
	tls    *http.Transport
	admin  account
}

// newAuthStack reads the two variables of the auth cases and waits until the
// API answers over HTTPS.
func newAuthStack(t *testing.T) *authStack {
	t.Helper()
	raw := baseURL(t, envHTTPSBaseURL)
	base, err := url.Parse(raw)
	if err != nil || base.Scheme != "https" || base.Host == "" || base.Path != "" {
		t.Fatalf("%s = %q, want an address like https://localhost:3443", envHTTPSBaseURL, raw)
	}

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: localCertPool(t), MinVersion: tls.VersionTLS12},
	}
	t.Cleanup(transport.CloseIdleConnections)

	client := &http.Client{Transport: transport, Timeout: 5 * time.Second}
	if err := waitReady(t.Context(), client, raw+"/api/v1/health", readyTimeout, readyInterval); err != nil {
		t.Fatalf("stack not ready (%s): %v", envHTTPSBaseURL, err)
	}

	return &authStack{
		base:   base,
		origin: base.Scheme + "://" + base.Host,
		tls:    transport,
		admin:  newAccount("Admin"),
	}
}

// localCertPool holds the certificate named by SMOKE_CA_CERT and nothing else.
func localCertPool(t *testing.T) *x509.CertPool {
	t.Helper()
	path := strings.TrimSpace(os.Getenv(envCACert))
	if path == "" {
		t.Fatalf("%s is not set (see README, one-time setup)", envCACert)
	}
	if !filepath.IsAbs(path) {
		t.Fatalf("%s = %q, want the absolute path to certs/tls.crt", envCACert, path)
	}
	// The read is confined to the folder of the certificate.
	dir, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		t.Fatalf("opening the folder of %s: %v", envCACert, err)
	}
	defer func() { _ = dir.Close() }()
	pem, err := dir.ReadFile(filepath.Base(path))
	if err != nil {
		t.Fatalf("reading %s: %v", envCACert, err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		t.Fatalf("%s = %q holds no PEM certificate", envCACert, path)
	}
	return pool
}

// createAdmin runs the admin script inside the compose stack and pipes the four
// values to it, one per line. The password never appears on a command line. It
// changes nothing when an admin already exists.
func (s *authStack) createAdmin(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), adminScriptTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "compose", "run", "--rm", "-T", "api", "admin", "create")
	cmd.Dir = composeDir
	cmd.Stdin = strings.NewReader(strings.Join(
		[]string{s.admin.name, s.admin.surname, s.admin.login, s.admin.password}, "\n") + "\n")
	cmd.WaitDelay = 10 * time.Second

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("admin script (docker compose run --rm -T api admin create): %v\n"+
			"The auth cases need a fresh stack. If an admin already exists, they have run on this database before: "+
			"`docker compose down -v` deletes it.\noutput:\n%s", err, out)
	}
	if !strings.Contains(string(out), "Admin account created.") {
		t.Fatalf("admin script exited 0 without saying it created the account; output:\n%s", out)
	}
}

// browser is one device: its own cookie jar, talking to the HTTPS address.
type browser struct {
	stack  *authStack
	client *http.Client
}

func (s *authStack) newBrowser(t *testing.T) *browser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("creating cookie jar: %v", err)
	}
	return &browser{
		stack:  s,
		client: &http.Client{Transport: s.tls, Jar: jar, Timeout: requestTimeout},
	}
}

// call sends one request and requires the answer to have status want. A body
// is sent as JSON. As a browser does on a same-origin page, it sends Origin on
// requests that change data and not on GET.
func (b *browser) call(t *testing.T, method, path string, body map[string]string, want int) response {
	t.Helper()
	target := b.stack.origin + path
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encoding the body of %s %s: %v", method, target, err)
		}
		payload = strings.NewReader(string(encoded))
	}
	req, err := http.NewRequestWithContext(t.Context(), method, target, payload)
	if err != nil {
		t.Fatalf("building %s %s: %v", method, target, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet {
		req.Header.Set("Origin", b.stack.origin)
	}
	resp, err := b.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	defer func() { _ = resp.Body.Close() }()
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading body of %s %s: %v", method, target, err)
	}
	if resp.StatusCode != want {
		t.Fatalf("%s %s (Origin %q): status = %d, want %d; body: %s",
			method, target, req.Header.Get("Origin"), resp.StatusCode, want, got)
	}
	return response{status: resp.StatusCode, header: resp.Header, body: got}
}

func decodeBody[T any](t *testing.T, r response) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(r.body, &v); err != nil {
		t.Fatalf("body is not the expected JSON: %v; body: %s", err, r.body)
	}
	return v
}

// requireError checks the code, and the message when want is not empty, of an
// error envelope.
func requireError(t *testing.T, r response, code, message string) {
	t.Helper()
	got := decodeBody[struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}](t, r)
	if got.Error.Code != code {
		t.Fatalf("error.code = %q, want %q; body: %s", got.Error.Code, code, r.body)
	}
	if message != "" && got.Error.Message != message {
		t.Fatalf("error.message = %q, want %q", got.Error.Message, message)
	}
}

func cookiesOf(r response) []*http.Cookie {
	return (&http.Response{Header: r.header}).Cookies()
}

// requireSessionCookie checks that r starts a session as REQ-032 describes.
func requireSessionCookie(t *testing.T, r response) {
	t.Helper()
	for _, c := range cookiesOf(r) {
		if c.Name != sessionCookieName {
			continue
		}
		if c.Value == "" || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
			t.Fatalf("session cookie: empty = %t, HttpOnly = %t, Secure = %t, SameSite = %d; "+
				"want a value, HttpOnly, Secure and SameSite=Lax", c.Value == "", c.HttpOnly, c.Secure, c.SameSite)
		}
		return
	}
	t.Fatalf("no %s cookie in the response; body: %s", sessionCookieName, r.body)
}

func requireNoCookie(t *testing.T, r response) {
	t.Helper()
	if got := cookiesOf(r); len(got) != 0 {
		t.Fatalf("response sets %d cookie(s), first %q; want none", len(got), got[0].Name)
	}
}

// register creates a on this device, which is then logged in.
func (b *browser) register(t *testing.T, a account) userBody {
	t.Helper()
	r := b.call(t, http.MethodPost, pathRegister, a.registration(), http.StatusCreated)
	requireSessionCookie(t, r)
	return decodeBody[authBody](t, r).User
}

func (b *browser) login(t *testing.T, a account) userBody {
	t.Helper()
	r := b.call(t, http.MethodPost, pathLogin, a.credentials(), http.StatusOK)
	requireSessionCookie(t, r)
	return decodeBody[authBody](t, r).User
}

// refusedLogin is one failed attempt: it counts against the rate limit.
func (b *browser) refusedLogin(t *testing.T, a account) {
	t.Helper()
	r := b.call(t, http.MethodPost, pathLogin, a.credentials(), http.StatusUnauthorized)
	requireError(t, r, "invalid_credentials", mismatchMessage)
	requireNoCookie(t, r)
}

func (b *browser) requireLoggedIn(t *testing.T, a account) {
	t.Helper()
	got := decodeBody[authBody](t, b.call(t, http.MethodGet, pathMe, nil, http.StatusOK)).User
	if got.Login != a.login || got.Name != a.name || got.Surname != a.surname {
		t.Fatalf("logged-in user = %+v, want login %q, name %q, surname %q", got, a.login, a.name, a.surname)
	}
}

func (b *browser) requireLoggedOut(t *testing.T) {
	t.Helper()
	requireError(t, b.call(t, http.MethodGet, pathMe, nil, http.StatusUnauthorized), "unauthenticated", "")
}

// adminBrowser returns a new device with the admin logged in.
func (s *authStack) adminBrowser(t *testing.T) (*browser, userBody) {
	t.Helper()
	b := s.newBrowser(t)
	u := b.login(t, s.admin)
	if !u.IsAdmin {
		t.Fatalf("the account of the admin script has isAdmin = false: %+v", u)
	}
	return b, u
}

func adminUserPath(id int64) string {
	return pathAdminUsers + "/" + strconv.FormatInt(id, 10)
}

func adminResetPath(id int64) string {
	return adminUserPath(id) + "/password-reset"
}

// startReset starts a reset as the admin and returns the token of the one-time
// link, after checking that the link opens a page of this site.
func (b *browser) startReset(t *testing.T, id int64) string {
	t.Helper()
	r := b.call(t, http.MethodPost, adminResetPath(id), nil, http.StatusOK)
	if got := r.header.Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control of the reset link response = %q, want no-store", got)
	}
	link := decodeBody[struct {
		ResetLink string `json:"resetLink"`
	}](t, r).ResetLink
	u, err := url.Parse(link)
	if err != nil {
		t.Fatalf("reset link %q is not a URL: %v", link, err)
	}
	if u.Scheme+"://"+u.Host != b.stack.origin || u.Path != "/reset" || u.Fragment == "" {
		t.Fatalf("reset link = %q, want %s/reset#<token>", link, b.stack.origin)
	}
	return u.Fragment
}

func (b *browser) viewUser(t *testing.T, id int64) (adminUser, response) {
	t.Helper()
	r := b.call(t, http.MethodGet, adminUserPath(id), nil, http.StatusOK)
	return decodeBody[adminUserView](t, r).User, r
}

// requireListed checks the row of a in the admin list.
func (b *browser) requireListed(t *testing.T, id int64, a account, status string) {
	t.Helper()
	r := b.call(t, http.MethodGet, pathAdminUsers, nil, http.StatusOK)
	requireNoPasswordData(t, r)
	for _, u := range decodeBody[adminUserList](t, r).Users {
		if u.ID != id {
			continue
		}
		if u.Login != a.login || u.Name != a.name || u.Surname != a.surname || u.Status != status {
			t.Fatalf("admin list row = %+v, want login %q, name %q, surname %q, status %q",
				u, a.login, a.name, a.surname, status)
		}
		return
	}
	t.Fatalf("user %d is not in the admin list: %s", id, r.body)
}

// requireNoPasswordData checks that an admin answer shows no password and no
// hash (REQ-043).
func requireNoPasswordData(t *testing.T, r response) {
	t.Helper()
	body := strings.ToLower(string(r.body))
	for _, banned := range []string{"password", "argon2"} {
		if strings.Contains(body, banned) {
			t.Fatalf("admin response contains %q: %s", banned, r.body)
		}
	}
}

func (s *authStack) registration(t *testing.T) {
	a := newAccount("Registration")
	b := s.newBrowser(t)

	got := b.register(t, a)
	if got.ID < 1 || got.Login != a.login || got.Name != a.name || got.Surname != a.surname || got.IsAdmin {
		t.Fatalf("registered user = %+v, want login %q, name %q, surname %q, not admin",
			got, a.login, a.name, a.surname)
	}
	b.requireLoggedIn(t, a) // registration logs the new user in (REQ-036)

	// The same login in other letter case is taken (REQ-011, REQ-012).
	duplicate := newAccount("Duplicate")
	duplicate.login = strings.ToUpper(a.login)
	r := s.newBrowser(t).call(t, http.MethodPost, pathRegister, duplicate.registration(), http.StatusConflict)
	requireError(t, r, "login_taken", loginTakenMessage)
	requireNoCookie(t, r)
}

func (s *authStack) login(t *testing.T) {
	a := newAccount("Login")
	first := s.newBrowser(t)
	registered := first.register(t, a)

	second := s.newBrowser(t)
	second.requireLoggedOut(t)
	if got := second.login(t, a); got != registered {
		t.Fatalf("login returned %+v, want the registered user %+v", got, registered)
	}
	second.requireLoggedIn(t, a)
	first.requireLoggedIn(t, a) // several devices at once (REQ-038)
}

func (s *authStack) failedLogin(t *testing.T) {
	a := newAccount("Failed")
	s.newBrowser(t).register(t, a)

	wrongPassword := a
	wrongPassword.password = rand.Text()
	unknownLogin := a
	unknownLogin.login = "smoke.nobody"

	for _, tc := range []struct {
		name  string
		input account
	}{
		{"wrong password", wrongPassword},
		{"unknown login", unknownLogin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := s.newBrowser(t)
			b.refusedLogin(t, tc.input)
			b.requireLoggedOut(t)
		})
	}
}

func (s *authStack) logout(t *testing.T) {
	a := newAccount("Logout")
	first := s.newBrowser(t)
	first.register(t, a)
	second := s.newBrowser(t)
	second.login(t, a)

	// A copy of the cookie of the first device, to send it again after logout.
	// The server must refuse it, not only tell the browser to drop it.
	copied := s.newBrowser(t)
	copied.client.Jar.SetCookies(s.base, first.client.Jar.Cookies(s.base))
	copied.requireLoggedIn(t, a)

	first.call(t, http.MethodPost, pathLogout, nil, http.StatusNoContent)

	if left := first.client.Jar.Cookies(s.base); len(left) != 0 {
		t.Fatalf("the browser still holds %d cookie(s) after logout", len(left))
	}
	first.requireLoggedOut(t)
	copied.requireLoggedOut(t)
	second.requireLoggedIn(t, a) // logout ends one device only (REQ-014)
}

func (s *authStack) adminList(t *testing.T) {
	a := newAccount("Listed")
	user := s.newBrowser(t)
	registered := user.register(t, a)
	admin, adminSelf := s.adminBrowser(t)

	admin.requireListed(t, registered.ID, a, "active")
	admin.requireListed(t, adminSelf.ID, s.admin, "active")

	view, r := admin.viewUser(t, registered.ID)
	requireNoPasswordData(t, r)
	if view.Login != a.login || view.Name != a.name || view.Surname != a.surname ||
		view.Status != "active" || view.ResetOpen {
		t.Fatalf("admin view = %+v, want the active user %q with no open reset", view, a.login)
	}
	if _, err := time.Parse(time.RFC3339Nano, view.RegisteredAt); err != nil {
		t.Fatalf("registeredAt = %q is not a time: %v", view.RegisteredAt, err)
	}

	// Only the admin reads the list (REQ-041).
	requireError(t, user.call(t, http.MethodGet, pathAdminUsers, nil, http.StatusForbidden), "forbidden", "")
	requireError(t, s.newBrowser(t).call(t, http.MethodGet, pathAdminUsers, nil, http.StatusUnauthorized),
		"unauthenticated", "")
}

func (s *authStack) adminReset(t *testing.T) {
	a := newAccount("Adminreset")
	first := s.newBrowser(t)
	registered := first.register(t, a)
	second := s.newBrowser(t)
	second.login(t, a)
	admin, _ := s.adminBrowser(t)

	token := admin.startReset(t, registered.ID)

	// All sessions of the user end at once (REQ-026); the admin keeps theirs.
	first.requireLoggedOut(t)
	second.requireLoggedOut(t)
	admin.requireLoggedIn(t, s.admin)

	view, r := admin.viewUser(t, registered.ID)
	if !view.ResetOpen {
		t.Fatalf("admin view has resetOpen = false after a reset was started: %s", r.body)
	}
	if strings.Contains(string(r.body), token) {
		t.Fatalf("admin view shows the reset link again (REQ-069): %s", r.body)
	}

	// Cancelling makes the link dead (REQ-047).
	admin.call(t, http.MethodDelete, adminResetPath(registered.ID), nil, http.StatusNoContent)
	gone := s.newBrowser(t).call(t, http.MethodPost, pathResetCheck, a.identity(token), http.StatusNotFound)
	requireError(t, gone, "not_found", "")
	s.newBrowser(t).login(t, a) // the old password works again (AC-034)
}

func (s *authStack) userCompletesReset(t *testing.T) {
	a := newAccount("Reset")
	before := s.newBrowser(t)
	registered := before.register(t, a)
	admin, _ := s.adminBrowser(t)
	token := admin.startReset(t, registered.ID)

	// The person with the link has no session.
	visitor := s.newBrowser(t)
	page := visitor.call(t, http.MethodGet, "/reset", nil, http.StatusOK)
	if !strings.Contains(string(page.body), `<div id="root">`) {
		t.Fatalf("the reset page is not the SPA index.html: %s", page.body)
	}

	wrong := a.identity(token)
	wrong["surname"] = "Somebody"
	mismatch := visitor.call(t, http.MethodPost, pathResetCheck, wrong, http.StatusUnauthorized)
	requireError(t, mismatch, "invalid_credentials", mismatchMessage)

	// Letter case does not matter in the identity check (REQ-022).
	typed := a.identity(token)
	typed["login"] = strings.ToUpper(a.login)
	typed["name"] = strings.ToUpper(a.name)
	typed["surname"] = strings.ToUpper(a.surname)
	visitor.call(t, http.MethodPost, pathResetCheck, typed, http.StatusNoContent)

	changed := a
	changed.password = rand.Text()
	complete := a.identity(token)
	complete["password"] = changed.password
	done := visitor.call(t, http.MethodPost, pathResetComplete, complete, http.StatusNoContent)
	requireNoCookie(t, done) // the user goes to the login screen (REQ-050)
	visitor.requireLoggedOut(t)
	before.requireLoggedOut(t)

	// The link works once.
	used := visitor.call(t, http.MethodPost, pathResetCheck, a.identity(token), http.StatusNotFound)
	requireError(t, used, "not_found", "")
	again := visitor.call(t, http.MethodPost, pathResetComplete, complete, http.StatusNotFound)
	requireError(t, again, "not_found", "")

	after := s.newBrowser(t)
	after.refusedLogin(t, a)
	after.login(t, changed)
	after.requireLoggedIn(t, changed)
}

func (s *authStack) adminDelete(t *testing.T) {
	a := newAccount("Deleted")
	user := s.newBrowser(t)
	registered := user.register(t, a)
	pending := newAccount("Pending")
	pendingID := s.newBrowser(t).register(t, pending).ID
	admin, adminSelf := s.adminBrowser(t)
	user.requireLoggedIn(t, a)

	admin.call(t, http.MethodDelete, adminUserPath(registered.ID), nil, http.StatusNoContent)

	user.requireLoggedOut(t) // sessions end at once (REQ-044)
	s.newBrowser(t).refusedLogin(t, a)
	admin.requireListed(t, registered.ID, a, "deleted")
	if view, r := admin.viewUser(t, registered.ID); view.Status != "deleted" {
		t.Fatalf("admin view of the deleted user has status %q: %s", view.Status, r.body)
	}

	// The login of a deleted user stays reserved (REQ-035).
	reuse := newAccount("Reuse")
	reuse.login = a.login
	r := s.newBrowser(t).call(t, http.MethodPost, pathRegister, reuse.registration(), http.StatusConflict)
	requireError(t, r, "login_taken", loginTakenMessage)

	// Deleting a user kills their open reset link (REQ-060).
	token := admin.startReset(t, pendingID)
	admin.call(t, http.MethodDelete, adminUserPath(pendingID), nil, http.StatusNoContent)
	gone := s.newBrowser(t).call(t, http.MethodPost, pathResetCheck, pending.identity(token), http.StatusNotFound)
	requireError(t, gone, "not_found", "")

	// The admin cannot delete the own account (REQ-020).
	refused := admin.call(t, http.MethodDelete, adminUserPath(adminSelf.ID), nil, http.StatusForbidden)
	requireError(t, refused, "forbidden", "")
	admin.requireLoggedIn(t, s.admin)
	admin.requireListed(t, adminSelf.ID, s.admin, "active")
}
