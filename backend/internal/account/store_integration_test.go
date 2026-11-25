//go:build integration

package account_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/db"
	"github.com/AGranosik/halufka/backend/internal/httpapi"
	"github.com/AGranosik/halufka/backend/internal/password"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/session"
	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// concurrentRegistrations is the number of simultaneous submits of one login (REQ-061).
const concurrentRegistrations = 20

// migratedPool returns a pool on a fresh database with every migration applied.
func migratedPool(ctx context.Context, t *testing.T, maxConns int32) *pgxpool.Pool {
	t.Helper()
	pool := dbtest.NewPool(t, maxConns)
	m, err := db.NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()
	if _, err := m.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}
	return pool
}

// withNames returns the valid registration with the given login and name pair.
func withNames(login, name, surname string) account.Registration {
	in := validRegistration()
	in.Login = login
	in.Name = name
	in.Surname = surname
	return in
}

func registerOK(ctx context.Context, t *testing.T, svc *account.Service, in account.Registration) account.User {
	t.Helper()
	user, err := svc.Register(ctx, in)
	if err != nil {
		t.Fatalf("Register(%q): %v", in.Login, err)
	}
	return user
}

func countUsers(ctx context.Context, t *testing.T, pool *pgxpool.Pool, where string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users WHERE "+where, args...).Scan(&n); err != nil {
		t.Fatalf("count users: %v", err)
	}
	return n
}

// TestRegisterStoresActiveUserWithArgon2idHash covers AC-002 (the row is
// created) and AC-010 (the stored hash has the Argon2id parameters).
func TestRegisterStoresActiveUserWithArgon2idHash(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migratedPool(ctx, t, 2)
	svc := account.NewService(account.NewPostgresStore(pool))
	in := validRegistration()

	user := registerOK(ctx, t, svc, in)

	if user.ID == 0 || user.Login != in.Login || user.Name != "Jose" || user.Surname != "Nunez" || user.IsAdmin {
		t.Fatalf("returned user = %+v", user)
	}
	var hash, status string
	var isAdmin bool
	err := pool.QueryRow(ctx,
		`SELECT password_hash, status, is_admin FROM users WHERE id = $1`, user.ID,
	).Scan(&hash, &status, &isAdmin)
	if err != nil {
		t.Fatalf("read row: %v", err)
	}
	if strings.Contains(hash, in.Password) {
		t.Fatal("stored hash contains the plain password")
	}
	if status != "active" || isAdmin {
		t.Fatalf("status = %q, is_admin = %t; want active, false", status, isAdmin)
	}
	ok, err := password.Verify(in.Password, hash)
	if err != nil || !ok {
		t.Fatalf("Verify(stored hash) = %t, %v; want true, nil", ok, err)
	}

	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		t.Fatalf("stored hash %q is not an Argon2id PHC string", hash)
	}
	var version, memory, iterations, parallelism int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		t.Fatalf("parsing version: %v", err)
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		t.Fatalf("parsing parameters: %v", err)
	}
	if version != 19 || memory != 19456 || iterations != 2 || parallelism != 1 {
		t.Fatalf("hash parameters v=%d m=%d t=%d p=%d, want v=19 m=19456 t=2 p=1",
			version, memory, iterations, parallelism)
	}
}

// TestRegisterLoginIgnoresCase covers AC-005.
func TestRegisterLoginIgnoresCase(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := account.NewService(account.NewPostgresStore(migratedPool(ctx, t, 2)))
	registerOK(ctx, t, svc, withNames("Alice_01", "Ana", "Lima"))

	tests := []struct {
		name, login, first, last string
	}{
		{name: "lower case", login: "alice_01", first: "Bea", last: "Ruiz"},
		{name: "upper case", login: "ALICE_01", first: "Cai", last: "Soto"},
		{name: "mixed case", login: "aLiCe_01", first: "Dan", last: "Vega"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Register(ctx, withNames(tt.login, tt.first, tt.last))
			if !errors.Is(err, account.ErrLoginTaken) {
				t.Fatalf("error = %v, want ErrLoginTaken", err)
			}
		})
	}
}

// TestRegisterNamePairIgnoresCaseAndAccent covers AC-004. The second and third
// submits use other logins, so only the name pair can refuse them.
func TestRegisterNamePairIgnoresCaseAndAccent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := account.NewService(account.NewPostgresStore(migratedPool(ctx, t, 2)))
	registerOK(ctx, t, svc, withNames("ana_lima01", "José", "Núñez"))

	tests := []struct {
		name, login, first, last string
	}{
		{name: "no accent, lower case", login: "ana_lima02", first: "jose", last: "nunez"},
		{name: "upper case", login: "ana_lima03", first: "JOSÉ", last: "NÚÑEZ"},
		{name: "accents typed as combining marks", login: "ana_lima04", first: "José", last: "Núñez"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Register(ctx, withNames(tt.login, tt.first, tt.last))
			if !errors.Is(err, account.ErrNameTaken) {
				t.Fatalf("error = %v, want ErrNameTaken", err)
			}
		})
	}
}

// TestRegisterNamePairTreatsTypographicApostropheAsPlain checks that U+2019
// and U+0027 store the same surname, so they collide (REQ-037).
func TestRegisterNamePairTreatsTypographicApostropheAsPlain(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := account.NewService(account.NewPostgresStore(migratedPool(ctx, t, 2)))
	first := registerOK(ctx, t, svc, withNames("mary_obrien", "Mary", "O’Brien"))
	if first.Surname != "O'Brien" {
		t.Fatalf("stored surname = %q, want the plain apostrophe", first.Surname)
	}

	_, err := svc.Register(ctx, withNames("mary_obrien2", "Mary", "O'Brien"))
	if !errors.Is(err, account.ErrNameTaken) {
		t.Fatalf("error = %v, want ErrNameTaken", err)
	}
}

// TestRegisterDeletedUserStillBlocks covers AC-006 and REQ-035: the login and
// the name pair of a soft-deleted user stay reserved.
func TestRegisterDeletedUserStillBlocks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migratedPool(ctx, t, 2)
	svc := account.NewService(account.NewPostgresStore(pool))
	deleted := registerOK(ctx, t, svc, withNames("dana_keeper", "Dana", "Keeper"))
	if _, err := pool.Exec(ctx,
		`UPDATE users SET status = 'deleted', deleted_at = now() WHERE id = $1`, deleted.ID,
	); err != nil {
		t.Fatalf("soft delete: %v", err)
	}

	tests := []struct {
		name string
		in   account.Registration
		want error
	}{
		{name: "login of a deleted user", in: withNames("dana_keeper", "Eva", "Stone"), want: account.ErrLoginTaken},
		{name: "pair of a deleted user", in: withNames("dana_other", "Dana", "Keeper"), want: account.ErrNameTaken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Register(ctx, tt.in)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

// TestRegisterSameRegistrationTwiceKeepsFirst covers AC-036 and REQ-061.
func TestRegisterSameRegistrationTwiceKeepsFirst(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migratedPool(ctx, t, 2)
	svc := account.NewService(account.NewPostgresStore(pool))
	in := validRegistration()
	first := registerOK(ctx, t, svc, in)

	_, err := svc.Register(ctx, in)
	if !errors.Is(err, account.ErrLoginTaken) {
		t.Fatalf("second submit error = %v, want ErrLoginTaken", err)
	}
	if n := countUsers(ctx, t, pool, "login = $1", in.Login); n != 1 {
		t.Fatalf("rows for the login = %d, want 1", n)
	}
	var id int64
	if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE login = $1`, in.Login).Scan(&id); err != nil {
		t.Fatalf("read first account: %v", err)
	}
	if id != first.ID {
		t.Fatalf("surviving account id = %d, want the first %d", id, first.ID)
	}
}

// TestRegisterConcurrentSameLoginCreatesOneRow covers REQ-061 under a race:
// many submits of one login, with distinct name pairs, so only the login
// constraint can refuse them.
func TestRegisterConcurrentSameLoginCreatesOneRow(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migratedPool(ctx, t, concurrentRegistrations)
	svc := account.NewService(account.NewPostgresStore(pool))

	outcomes := make(chan error, concurrentRegistrations)
	var wg sync.WaitGroup
	for i := range concurrentRegistrations {
		in := withNames("racer_0001", string(rune('A'+i))+"na", "Racer")
		wg.Go(func() {
			_, err := svc.Register(ctx, in)
			outcomes <- err
		})
	}
	wg.Wait()
	close(outcomes)

	var created, taken int
	for err := range outcomes {
		switch {
		case err == nil:
			created++
		case errors.Is(err, account.ErrLoginTaken):
			taken++
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}
	if created != 1 || taken != concurrentRegistrations-1 {
		t.Fatalf("created = %d, login taken = %d; want 1 and %d",
			created, taken, concurrentRegistrations-1)
	}
	if n := countUsers(ctx, t, pool, "login = $1", "racer_0001"); n != 1 {
		t.Fatalf("rows for the login = %d, want exactly 1", n)
	}
}

// postRegister sends a registration to h from peer with its own origin.
func postRegister(h http.Handler, peer, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
	req.Host = "halufka.test"
	req.RemoteAddr = peer
	req.Header.Set("Origin", "http://halufka.test")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// TestRegisterEndpointRateLimitWithRealCounters covers AC-041 through the
// HTTP endpoint and the PostgreSQL counters: five counted failures lock the
// endpoint, and a refused attempt does not raise the count.
func TestRegisterEndpointRateLimitWithRealCounters(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migratedPool(ctx, t, 4)
	svc := account.NewService(account.NewPostgresStore(pool))
	limiter := ratelimit.New(ratelimit.NewPostgresStore(pool), ratelimit.SystemClock{})
	h := httpapi.NewRouter(httpapi.Deps{
		Pinger:    pool,
		Registrar: svc,
		Limiter:   limiter,
		Sessions:  session.NewPostgresStore(pool, time.Now),
	})

	const (
		peer      = "192.0.2.44:4000"
		seedBody  = `{"login":"alice_01","password":"battery-staple-42","name":"Jose","surname":"Nunez"}`
		shortBody = `{"login":"ab","password":"battery-staple-42","name":"Jose","surname":"Nunez"}`
		newBody   = `{"login":"bob_0002","password":"battery-staple-42","name":"Bea","surname":"Ruiz"}`
	)

	if rec := postRegister(h, peer, seedBody); rec.Code != http.StatusCreated {
		t.Fatalf("seed status = %d, want 201; body %q", rec.Code, rec.Body.String())
	}
	// Four validation failures and one duplicate: five counted failures.
	for i := range 4 {
		if rec := postRegister(h, peer, shortBody); rec.Code != http.StatusBadRequest {
			t.Fatalf("validation failure %d: status = %d, want 400", i+1, rec.Code)
		}
	}
	if rec := postRegister(h, peer, seedBody); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate: status = %d, want 409; body %q", rec.Code, rec.Body.String())
	}

	for range 2 {
		rec := postRegister(h, peer, newBody)
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("status = %d, want 429; body %q", rec.Code, rec.Body.String())
		}
		retry, err := strconv.Atoi(rec.Header().Get("Retry-After"))
		if err != nil || retry < 1 || retry > 15*60 {
			t.Fatalf("Retry-After = %q, want whole seconds within the window", rec.Header().Get("Retry-After"))
		}
		if !strings.Contains(rec.Body.String(), `"code":"rate_limited"`) {
			t.Fatalf("body = %q, want code rate_limited", rec.Body.String())
		}
	}

	var failures int
	if err := pool.QueryRow(ctx,
		`SELECT failures FROM rate_limit_counters WHERE endpoint = 'register' AND client_ip = '192.0.2.44'::inet`,
	).Scan(&failures); err != nil {
		t.Fatalf("read counter: %v", err)
	}
	if failures != 5 {
		t.Fatalf("failures = %d, want 5 (refused attempts are not counted)", failures)
	}
	if n := countUsers(ctx, t, pool, "login = $1", "bob_0002"); n != 0 {
		t.Fatalf("refused registration created %d rows", n)
	}
}
