//go:build integration

package db

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// encodedArgon2 is an Argon2id encoded string with the REQ-016 parameters. It is
// a format sample, not a real hash.
const encodedArgon2 = "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNo"

const (
	sqlCheckViolation  = "23514"
	sqlUniqueViolation = "23505"
	sqlForeignKey      = "23503"
	sqlInvalidText     = "22P02"
)

const insertUserSQL = `INSERT INTO users (login, password_hash, name, surname, is_admin, status, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)`

var snakeCaseRe = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// migratedPool returns a pool on a fresh database with every migration applied.
func migratedPool(ctx context.Context, t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := dbtest.NewPool(t, 4)
	m, err := NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()
	if _, err := m.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}
	return pool
}

func execOK(ctx context.Context, t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(ctx, sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

// execFails fails the test unless the statement is refused with the given
// SQLSTATE and, when constraint is not empty, that constraint name.
func execFails(ctx context.Context, t *testing.T, pool *pgxpool.Pool, code, constraint, sql string, args ...any) {
	t.Helper()
	_, err := pool.Exec(ctx, sql, args...)
	if err == nil {
		t.Fatalf("exec %q succeeded, want SQLSTATE %s constraint %q", sql, code, constraint)
	}
	expectSQLError(t, err, code, constraint)
}

func expectSQLError(t *testing.T, err error, code, constraint string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("error = %v, want SQLSTATE %s constraint %q", err, code, constraint)
	}
	if pgErr.Code != code || pgErr.ConstraintName != constraint {
		t.Fatalf("error SQLSTATE %s constraint %q (%s), want SQLSTATE %s constraint %q",
			pgErr.Code, pgErr.ConstraintName, pgErr.Message, code, constraint)
	}
}

// insertUserRow inserts an active, non-admin user and returns its id.
func insertUserRow(ctx context.Context, t *testing.T, pool *pgxpool.Pool, login, name, surname string) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(ctx,
		`INSERT INTO users (login, password_hash, name, surname) VALUES ($1, $2, $3, $4) RETURNING id`,
		login, encodedArgon2, name, surname).Scan(&id)
	if err != nil {
		t.Fatalf("insert user %s: %v", login, err)
	}
	return id
}

// hashOf returns a 32-byte digest value, the length the schema requires.
func hashOf(b byte) []byte {
	return bytes.Repeat([]byte{b}, 32)
}

// userRow is one users insert with the constraint it must hit.
type userRow struct {
	desc       string
	login      string
	name       string
	surname    string
	code       string
	constraint string
}

func runUserRejections(ctx context.Context, t *testing.T, pool *pgxpool.Pool, rows []userRow) {
	t.Helper()
	for _, r := range rows {
		t.Run(r.desc, func(t *testing.T) {
			execFails(ctx, t, pool, r.code, r.constraint, insertUserSQL,
				r.login, encodedArgon2, r.name, r.surname, false, "active", nil)
		})
	}
}

func TestUsersConstraints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := migratedPool(ctx, t)

	t.Run("valid rows are accepted", func(t *testing.T) {
		rows := []struct{ login, name, surname string }{
			{"alice", "Jose", "Smith"},
			{strings.Repeat("a", 30), "Anne-Marie", "O'Neil"},
			{"ab.cde", "Zoë", "Ng"},
			{"abcde", "Łukasz", "Øster"},
		}
		for _, r := range rows {
			execOK(ctx, t, pool, insertUserSQL, r.login, encodedArgon2, r.name, r.surname, false, "active", nil)
		}
	})

	t.Run("login rules and uniqueness", func(t *testing.T) {
		runUserRejections(ctx, t, pool, []userRow{
			{"login of 4 characters", "abcd", "Ann", "Lee", sqlCheckViolation, "users_login_check"},
			{"login of 31 characters", strings.Repeat("a", 31), "Ann", "Lee", sqlCheckViolation, "users_login_check"},
			{"login with an accented letter", "josé12", "Ann", "Lee", sqlCheckViolation, "users_login_check"},
			{"login with a space", "ab cde", "Ann", "Lee", sqlCheckViolation, "users_login_check"},
			{"login with an at sign", "ab@cde", "Ann", "Lee", sqlCheckViolation, "users_login_check"},
			{"login equal ignoring case", "ALICE", "Ann", "Lee", sqlUniqueViolation, "users_login_key"},
			{"30-character login equal ignoring case", strings.Repeat("A", 30), "Ann", "Lee", sqlUniqueViolation, "users_login_key"},
		})
	})

	t.Run("name and surname rules and pair uniqueness", func(t *testing.T) {
		runUserRejections(ctx, t, pool, []userRow{
			{"name of 1 character", "nm.one", "A", "Lee", sqlCheckViolation, "users_name_check"},
			{"name of 51 characters", "nm.two", strings.Repeat("N", 51), "Lee", sqlCheckViolation, "users_name_check"},
			{"name with leading space", "nm.three", " Ann", "Lee", sqlCheckViolation, "users_name_check"},
			{"name with trailing space", "nm.four", "Ann ", "Lee", sqlCheckViolation, "users_name_check"},
			{"name with a digit", "nm.five", "Ann2", "Lee", sqlCheckViolation, "users_name_check"},
			{"name with a tab", "nm.six", "Ann\tX", "Lee", sqlCheckViolation, "users_name_check"},
			{"surname with an exclamation mark", "nm.seven", "Ann", "Smith!", sqlCheckViolation, "users_surname_check"},
			{"surname of 1 character", "nm.eight", "Ann", "L", sqlCheckViolation, "users_surname_check"},
			{"pair equal ignoring case and accents", "nm.nine", "JOSÉ", "smith", sqlUniqueViolation, "users_name_surname_key"},
		})
	})

	t.Run("password hash must be Argon2id with the REQ-016 parameters", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "users_password_hash_check", insertUserSQL,
			"pw.plain", "not-an-argon2-hash", "Ann", "Lee", false, "active", nil)
		execFails(ctx, t, pool, sqlCheckViolation, "users_password_hash_check", insertUserSQL,
			"pw.params", "$argon2id$v=19$m=65536,t=3,p=4$c2FsdA$aGFzaA", "Ann", "Lee", false, "active", nil)
	})

	t.Run("status and deleted_at agree", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "users_status_check", insertUserSQL,
			"st.one", encodedArgon2, "Ann", "Lee", false, "archived", nil)
		execFails(ctx, t, pool, sqlCheckViolation, "users_status_deleted_at_check", insertUserSQL,
			"st.two", encodedArgon2, "Ann", "Lee", false, "deleted", nil)
		execFails(ctx, t, pool, sqlCheckViolation, "users_status_deleted_at_check", insertUserSQL,
			"st.three", encodedArgon2, "Ann", "Lee", false, "active", time.Now())
	})

	t.Run("soft-deleted rows keep their login and pair reserved", func(t *testing.T) {
		execOK(ctx, t, pool, insertUserSQL, "gone.user", encodedArgon2, "Carol", "Dee", false, "deleted", time.Now())
		runUserRejections(ctx, t, pool, []userRow{
			{"deleted login reused in other case", "GONE.USER", "Ann", "Lee", sqlUniqueViolation, "users_login_key"},
			{"deleted pair reused ignoring case", "st.fresh", "carol", "DEE", sqlUniqueViolation, "users_name_surname_key"},
		})
	})

	t.Run("one admin, and the admin is never deleted", func(t *testing.T) {
		execOK(ctx, t, pool, insertUserSQL, "admin.root", encodedArgon2, "Ada", "Admin", true, "active", nil)
		execFails(ctx, t, pool, sqlUniqueViolation, "users_one_admin_key", insertUserSQL,
			"admin.two", encodedArgon2, "Bo", "Second", true, "active", nil)
		execFails(ctx, t, pool, sqlCheckViolation, "users_admin_not_deleted_check",
			`UPDATE users SET status = 'deleted', deleted_at = now() WHERE is_admin`)
	})
}

func TestSessionsConstraints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := migratedPool(ctx, t)
	userID := insertUserRow(ctx, t, pool, "sess.user", "Sam", "Ray")

	const insertSession = `INSERT INTO sessions (token_hash, user_id) VALUES ($1, $2)`

	t.Run("digest must be 32 bytes", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "sessions_token_hash_check", insertSession, hashOf(1)[:31], userID)
	})
	t.Run("digest is the primary key", func(t *testing.T) {
		execOK(ctx, t, pool, insertSession, hashOf(2), userID)
		execFails(ctx, t, pool, sqlUniqueViolation, "sessions_pkey", insertSession, hashOf(2), userID)
	})
	t.Run("user must exist", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "sessions_user_id_fkey", insertSession, hashOf(3), int64(987654))
	})
	t.Run("last_seen_at is not before created_at", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "sessions_last_seen_check",
			`INSERT INTO sessions (token_hash, user_id, created_at, last_seen_at) VALUES ($1, $2, now(), now() - interval '1 day')`,
			hashOf(4), userID)
	})
	t.Run("a user with sessions cannot be hard-deleted", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "sessions_user_id_fkey", `DELETE FROM users WHERE id = $1`, userID)
	})
	t.Run("ending every session of a user is allowed", func(t *testing.T) {
		execOK(ctx, t, pool, `DELETE FROM sessions WHERE user_id = $1`, userID)
	})
}

func TestPasswordResetsConstraints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := migratedPool(ctx, t)
	first := insertUserRow(ctx, t, pool, "rst.one", "Rae", "Fox")
	second := insertUserRow(ctx, t, pool, "rst.two", "Ray", "Doe")

	const insertReset = `INSERT INTO password_resets (user_id, token_hash) VALUES ($1, $2)`

	t.Run("digest must be 32 bytes", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "password_resets_token_hash_check", insertReset, first, hashOf(5)[:31])
	})
	t.Run("one open reset per user", func(t *testing.T) {
		execOK(ctx, t, pool, insertReset, first, hashOf(6))
		execFails(ctx, t, pool, sqlUniqueViolation, "password_resets_pkey", insertReset, first, hashOf(7))
	})
	t.Run("a second reset replaces the first (REQ-048)", func(t *testing.T) {
		execOK(ctx, t, pool,
			`INSERT INTO password_resets (user_id, token_hash) VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET token_hash = EXCLUDED.token_hash, created_at = now()`,
			first, hashOf(7))
		var stillOld int
		if err := pool.QueryRow(ctx,
			`SELECT count(*) FROM password_resets WHERE user_id = $1 AND token_hash = $2`,
			first, hashOf(6)).Scan(&stillOld); err != nil {
			t.Fatalf("count old token: %v", err)
		}
		if stillOld != 0 {
			t.Fatalf("old reset token still stored after replacement")
		}
	})
	t.Run("a reset token is unique", func(t *testing.T) {
		execFails(ctx, t, pool, sqlUniqueViolation, "password_resets_token_hash_key", insertReset, second, hashOf(7))
	})
	t.Run("user must exist", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "password_resets_user_id_fkey", insertReset, int64(987654), hashOf(8))
	})
	t.Run("a user with an open reset cannot be hard-deleted", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "password_resets_user_id_fkey", `DELETE FROM users WHERE id = $1`, first)
	})
	t.Run("cancelling deletes the row", func(t *testing.T) {
		execOK(ctx, t, pool, `DELETE FROM password_resets WHERE user_id = $1`, first)
	})
}

func TestRateLimitCountersConstraints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := migratedPool(ctx, t)

	const insertCounter = `INSERT INTO rate_limit_counters (endpoint, client_ip, window_start, failures) VALUES ($1, $2, $3, $4)`
	start := time.Now().UTC()

	t.Run("endpoint must be one of the limited endpoints", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "rate_limit_counters_endpoint_check",
			insertCounter, "logout", "192.0.2.10", start, 1)
	})
	t.Run("client_ip must be an address", func(t *testing.T) {
		execFails(ctx, t, pool, sqlInvalidText, "", insertCounter, "login", "not-an-ip", start, 1)
	})
	t.Run("failures cannot be negative", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "rate_limit_counters_failures_check",
			insertCounter, "login", "192.0.2.10", start, -1)
	})
	t.Run("one counter per endpoint and address", func(t *testing.T) {
		execOK(ctx, t, pool, insertCounter, "login", "192.0.2.10", start, 1)
		execFails(ctx, t, pool, sqlUniqueViolation, "rate_limit_counters_pkey",
			insertCounter, "login", "192.0.2.10", start, 1)
		execOK(ctx, t, pool, insertCounter, "register", "192.0.2.10", start, 1)
		execOK(ctx, t, pool, insertCounter, "login", "192.0.2.11", start, 1)
	})
	t.Run("counting a failure increments the window counter", func(t *testing.T) {
		execOK(ctx, t, pool,
			`INSERT INTO rate_limit_counters (endpoint, client_ip, window_start, failures) VALUES ($1, $2, $3, 1)
ON CONFLICT (endpoint, client_ip) DO UPDATE SET failures = rate_limit_counters.failures + 1`,
			"login", "192.0.2.10", start)
		var failures int
		if err := pool.QueryRow(ctx,
			`SELECT failures FROM rate_limit_counters WHERE endpoint = $1 AND client_ip = $2`,
			"login", "192.0.2.10").Scan(&failures); err != nil {
			t.Fatalf("read counter: %v", err)
		}
		if failures != 2 {
			t.Fatalf("failures = %d, want 2", failures)
		}
	})
}

// TestSchemaConformsToMigrationRules checks REQ-058 on the migrated catalog:
// types, identity, names, collation, explicit ON DELETE, and an index per foreign key.
func TestSchemaConformsToMigrationRules(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := migratedPool(ctx, t)

	t.Run("public tables are the feature tables plus goose bookkeeping", func(t *testing.T) {
		rows, err := pool.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename`)
		if err != nil {
			t.Fatalf("query tables: %v", err)
		}
		tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatalf("collect tables: %v", err)
		}
		want := append([]string{"goose_db_version"}, featureTables...)
		slices.Sort(want)
		if !slices.Equal(tables, want) {
			t.Fatalf("public tables = %v, want %v", tables, want)
		}
	})

	t.Run("collation halufka_ci_ai is ICU, nondeterministic, level 1", func(t *testing.T) {
		var provider string
		var deterministic bool
		var locale string
		err := pool.QueryRow(ctx, `SELECT c.collprovider::text, c.collisdeterministic, c.colllocale
FROM pg_collation c JOIN pg_namespace n ON n.oid = c.collnamespace
WHERE n.nspname = 'public' AND c.collname = 'halufka_ci_ai'`).Scan(&provider, &deterministic, &locale)
		if err != nil {
			t.Fatalf("read collation: %v", err)
		}
		if provider != "i" || deterministic || locale != "und-u-ks-level1" {
			t.Fatalf("collation provider=%q deterministic=%v locale=%q", provider, deterministic, locale)
		}
	})

	t.Run("login, name and surname use the collation", func(t *testing.T) {
		rows, err := pool.Query(ctx, `SELECT a.attname::text
FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname = 'public' AND c.relname = 'users' AND a.attnum > 0 AND NOT a.attisdropped
  AND a.attcollation = (SELECT co.oid FROM pg_collation co WHERE co.collname = 'halufka_ci_ai')
ORDER BY 1`)
		if err != nil {
			t.Fatalf("query columns: %v", err)
		}
		cols, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatalf("collect columns: %v", err)
		}
		if want := []string{"login", "name", "surname"}; !slices.Equal(cols, want) {
			t.Fatalf("collated columns = %v, want %v", cols, want)
		}
	})

	t.Run("times are timestamptz (no timestamp, time or date)", func(t *testing.T) {
		rows, err := pool.Query(ctx, `SELECT table_name::text, column_name::text, data_type::text
FROM information_schema.columns
WHERE table_schema = 'public' AND table_name = ANY($1)
  AND (data_type ILIKE 'timestamp%' OR data_type ILIKE 'time%' OR data_type ILIKE 'date')`, featureTables)
		if err != nil {
			t.Fatalf("query columns: %v", err)
		}
		defer rows.Close()
		seen := 0
		for rows.Next() {
			var table, column, dataType string
			if err := rows.Scan(&table, &column, &dataType); err != nil {
				t.Fatalf("scan: %v", err)
			}
			seen++
			if dataType != "timestamp with time zone" {
				t.Errorf("%s.%s is %s, want timestamp with time zone", table, column, dataType)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("rows: %v", err)
		}
		if seen == 0 {
			t.Fatal("no time columns found; the check is not testing anything")
		}
	})

	t.Run("identity columns, no serial defaults", func(t *testing.T) {
		var identity, generation string
		err := pool.QueryRow(ctx, `SELECT is_identity::text, identity_generation::text
FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'users' AND column_name = 'id'`).
			Scan(&identity, &generation)
		if err != nil {
			t.Fatalf("read users.id: %v", err)
		}
		if identity != "YES" || generation != "ALWAYS" {
			t.Fatalf("users.id identity=%q generation=%q, want YES ALWAYS", identity, generation)
		}
		var serialDefaults int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns
WHERE table_schema = 'public' AND table_name = ANY($1) AND column_default LIKE 'nextval(%'`, featureTables).
			Scan(&serialDefaults); err != nil {
			t.Fatalf("count nextval defaults: %v", err)
		}
		if serialDefaults != 0 {
			t.Fatalf("%d columns default to nextval (serial)", serialDefaults)
		}
	})

	t.Run("names are snake_case", func(t *testing.T) {
		rows, err := pool.Query(ctx, `SELECT 'table', c.relname::text FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname = 'public' AND c.relkind IN ('r', 'i')
UNION ALL
SELECT 'column', a.attname::text FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname = 'public' AND c.relkind = 'r' AND a.attnum > 0 AND NOT a.attisdropped
UNION ALL
SELECT 'constraint', k.conname::text FROM pg_constraint k JOIN pg_namespace n ON n.oid = k.connamespace
WHERE n.nspname = 'public'
UNION ALL
SELECT 'collation', co.collname::text FROM pg_collation co JOIN pg_namespace n ON n.oid = co.collnamespace
WHERE n.nspname = 'public'`)
		if err != nil {
			t.Fatalf("query names: %v", err)
		}
		defer rows.Close()
		count := 0
		for rows.Next() {
			var kind, name string
			if err := rows.Scan(&kind, &name); err != nil {
				t.Fatalf("scan: %v", err)
			}
			count++
			if !snakeCaseRe.MatchString(name) {
				t.Errorf("%s name %q is not snake_case", kind, name)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("rows: %v", err)
		}
		if count == 0 {
			t.Fatal("no names found; the check is not testing anything")
		}
	})

	t.Run("constraint and index names start with their table name", func(t *testing.T) {
		rows, err := pool.Query(ctx, `SELECT t.relname::text, k.conname::text
FROM pg_constraint k JOIN pg_class t ON t.oid = k.conrelid
WHERE t.relname = ANY($1)
UNION ALL
SELECT t.relname::text, i.relname::text
FROM pg_index x JOIN pg_class i ON i.oid = x.indexrelid JOIN pg_class t ON t.oid = x.indrelid
WHERE t.relname = ANY($1)`, featureTables)
		if err != nil {
			t.Fatalf("query names: %v", err)
		}
		defer rows.Close()
		for rows.Next() {
			var table, name string
			if err := rows.Scan(&table, &name); err != nil {
				t.Fatalf("scan: %v", err)
			}
			if !strings.HasPrefix(name, table+"_") {
				t.Errorf("%q on table %s does not start with the table name", name, table)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("rows: %v", err)
		}
	})

	t.Run("foreign keys: explicit RESTRICT and matching column types", func(t *testing.T) {
		rows, err := pool.Query(ctx, `SELECT k.conname::text, k.confdeltype::text,
       format_type(ca.atttypid, ca.atttypmod), format_type(pa.atttypid, pa.atttypmod)
FROM pg_constraint k
JOIN pg_namespace n ON n.oid = k.connamespace
CROSS JOIN LATERAL unnest(k.conkey, k.confkey) AS cols(child_col, parent_col)
JOIN pg_attribute ca ON ca.attrelid = k.conrelid AND ca.attnum = cols.child_col
JOIN pg_attribute pa ON pa.attrelid = k.confrelid AND pa.attnum = cols.parent_col
WHERE n.nspname = 'public' AND k.contype = 'f'
ORDER BY 1`)
		if err != nil {
			t.Fatalf("query foreign keys: %v", err)
		}
		defer rows.Close()
		var names []string
		for rows.Next() {
			var name, onDelete, childType, parentType string
			if err := rows.Scan(&name, &onDelete, &childType, &parentType); err != nil {
				t.Fatalf("scan: %v", err)
			}
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
			if onDelete != "r" {
				t.Errorf("%s: confdeltype %q, want r (ON DELETE RESTRICT)", name, onDelete)
			}
			if childType != parentType {
				t.Errorf("%s: column type %s references %s", name, childType, parentType)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("rows: %v", err)
		}
		want := []string{"event_match_results_declared_by_user_id_fkey", "event_match_results_draw_id_fkey",
			"event_match_results_event_id_fkey",
			"event_participations_event_id_fkey", "event_participations_user_id_fkey",
			"event_team_draw_members_draw_id_fkey", "event_team_draw_members_user_id_fkey",
			"event_team_draws_drawn_by_user_id_fkey", "event_team_draws_event_id_fkey",
			"events_room_id_fkey", "password_resets_user_id_fkey", "room_invitations_room_id_fkey", "room_memberships_room_id_fkey", "room_memberships_user_id_fkey", "rooms_creator_user_id_fkey", "sessions_user_id_fkey"}
		if !slices.Equal(names, want) {
			t.Fatalf("foreign keys = %v, want %v", names, want)
		}
	})

	t.Run("every foreign key has an index that leads with its columns", func(t *testing.T) {
		rows, err := pool.Query(ctx, `SELECT k.conname::text FROM pg_constraint k
JOIN pg_namespace n ON n.oid = k.connamespace
WHERE n.nspname = 'public' AND k.contype = 'f'
  AND NOT EXISTS (
    SELECT 1 FROM pg_index x
    WHERE x.indrelid = k.conrelid AND x.indisvalid
      AND ARRAY(SELECT v FROM unnest(x.indkey::int2[]) WITH ORDINALITY AS u(v, ord)
                WHERE ord <= cardinality(k.conkey) ORDER BY ord) = k.conkey)`)
		if err != nil {
			t.Fatalf("query: %v", err)
		}
		missing, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatalf("collect: %v", err)
		}
		if len(missing) != 0 {
			t.Fatalf("foreign keys without a leading index: %v", missing)
		}
	})

	t.Run("lookups use their indexes", func(t *testing.T) {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("acquire: %v", err)
		}
		defer conn.Release()
		if _, err := conn.Exec(ctx, "SET enable_seqscan = off"); err != nil {
			t.Fatalf("SET: %v", err)
		}
		defer func() { _, _ = conn.Exec(ctx, "RESET enable_seqscan") }()

		cases := []struct {
			name  string
			query string
			args  []any
			index string
		}{
			{"login lookup", `EXPLAIN SELECT id FROM users WHERE login = $1`, []any{"alice"}, "users_login_key"},
			{"session by digest", `EXPLAIN SELECT user_id FROM sessions WHERE token_hash = $1`, []any{hashOf(9)}, "sessions_pkey"},
			{"sessions of a user", `EXPLAIN SELECT token_hash FROM sessions WHERE user_id = $1`, []any{int64(1)}, "sessions_user_id_idx"},
			{"reset by user", `EXPLAIN SELECT token_hash FROM password_resets WHERE user_id = $1`, []any{int64(1)}, "password_resets_pkey"},
			{"reset by digest", `EXPLAIN SELECT user_id FROM password_resets WHERE token_hash = $1`, []any{hashOf(9)}, "password_resets_token_hash_key"},
			{"counter by key", `EXPLAIN SELECT failures FROM rate_limit_counters WHERE endpoint = $1 AND client_ip = $2`, []any{"login", "192.0.2.10"}, "rate_limit_counters_pkey"},
			{"events of a room in time order", `EXPLAIN SELECT id FROM events WHERE room_id = $1 AND deleted_at IS NULL ORDER BY starts_at, id`, []any{int64(1)}, "events_room_id_starts_at_id_idx"},
			{"participations of an event", `EXPLAIN SELECT user_id FROM event_participations WHERE event_id = $1`, []any{int64(1)}, "event_participations_event_id_idx"},
			{"active participation of a user in an event", `EXPLAIN SELECT id FROM event_participations WHERE event_id = $1 AND user_id = $2 AND ended_at IS NULL`, []any{int64(1), int64(1)}, "event_participations_one_active_key"},
			{"participations of a user", `EXPLAIN SELECT event_id FROM event_participations WHERE user_id = $1`, []any{int64(1)}, "event_participations_user_id_idx"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				rows, err := conn.Query(ctx, c.query, c.args...)
				if err != nil {
					t.Fatalf("explain: %v", err)
				}
				plan, err := pgx.CollectRows(rows, pgx.RowTo[string])
				if err != nil {
					t.Fatalf("collect plan: %v", err)
				}
				if !slices.ContainsFunc(plan, func(line string) bool { return strings.Contains(line, c.index) }) {
					t.Fatalf("plan does not use %s:\n%s", c.index, strings.Join(plan, "\n"))
				}
			})
		}
	})
}
