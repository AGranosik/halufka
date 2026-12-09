package db

import (
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// expectedMigrations is the embedded set for the auth feature: the baseline plus
// one file per step (plan A1). Adding a file means updating this list on purpose.
var expectedMigrations = []string{
	"0001_baseline.sql",
	"0002_create_collation_ci_ai.sql",
	"0003_create_users_table.sql",
	"0004_create_users_one_admin_index.sql",
	"0005_create_sessions_table.sql",
	"0006_create_password_resets_table.sql",
	"0007_create_rate_limit_counters.sql",
	"0008_create_rooms_table.sql",
	"0009_create_room_memberships_table.sql",
	"0010_create_room_invitations_table.sql",
	"0011_create_events_table.sql",
	"0012_create_event_participations_table.sql",
	"0013_add_events_type.sql",
	"0014_add_events_team_size.sql",
	"0015_create_event_team_draws_table.sql",
	"0016_create_event_team_draw_members_table.sql",
	"0017_create_event_match_results_table.sql",
}

const baselineName = "0001_baseline.sql"

var (
	fileNameRe      = regexp.MustCompile(`^[0-9]{4}_(create|add)_[a-z][a-z0-9_]*\.sql$`)
	destructiveRe   = regexp.MustCompile(`(?i)\b(DROP|RENAME|TRUNCATE)\b|ALTER\s+COLUMN\s+\S+\s+(SET\s+DATA\s+)?TYPE`)
	serialRe        = regexp.MustCompile(`(?i)\b(big|small)?serial\b`)
	timestampRe     = regexp.MustCompile(`(?i)\btimestamp\b`)
	timestampTzRe   = regexp.MustCompile(`(?i)\btimestamp\s+with\s+time\s+zone\b`)
	constraintKind  = regexp.MustCompile(`(?i)\b(PRIMARY KEY|UNIQUE|REFERENCES|CHECK)\b`)
	constraintName  = regexp.MustCompile(`(?i:\bCONSTRAINT)\s+[a-z][a-z0-9_]*\b`)
	referencesRe    = regexp.MustCompile(`(?i)\bREFERENCES\b`)
	onDeleteRe      = regexp.MustCompile(`(?i)\bON DELETE RESTRICT\b`)
	concurrentlyRe  = regexp.MustCompile(`(?i)\bCONCURRENTLY\b`)
	createTableRe   = regexp.MustCompile(`^CREATE TABLE ([a-z][a-z0-9_]*) \(`)
	createIndexRe   = regexp.MustCompile(`^CREATE (?:UNIQUE )?INDEX (?:CONCURRENTLY )?[a-z][a-z0-9_]* ON ([a-z][a-z0-9_]*) `)
	createCollation = regexp.MustCompile(`^CREATE COLLATION [a-z][a-z0-9_]* `)
	alterTableRe    = regexp.MustCompile(`^ALTER TABLE ([a-z][a-z0-9_]*) (.+);$`)
	addColumnRe     = regexp.MustCompile(`^ADD COLUMN [a-z][a-z0-9_]* [a-z][a-z0-9_]*(\([0-9]+(, ?[0-9]+)?\))?$`)
	addCheckRe      = regexp.MustCompile(`^ADD CONSTRAINT [a-z][a-z0-9_]* CHECK (\(.*\))$`)
	notNullRe       = regexp.MustCompile(`(?i)\bNOT\s+NULL\b`)
)

// codeLines returns the non-empty lines with -- comments removed. Goose directives are
// comments too, so callers that need them read the raw text.
func codeLines(raw string) []string {
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		if i := strings.Index(line, "--"); i >= 0 {
			line = line[:i]
		}
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// splitStatements groups code lines into statements. A statement ends at a line
// that ends with ';', the same rule goose applies to these files. open reports
// text after the last terminator.
func splitStatements(code []string) (stmts []string, open bool) {
	var cur []string
	for _, line := range code {
		cur = append(cur, line)
		if strings.HasSuffix(line, ";") {
			stmts = append(stmts, strings.Join(cur, " "))
			cur = nil
		}
	}
	return stmts, len(cur) > 0
}

// migrationViolations returns every REQ-058 rule the file breaks. An empty result
// means the file passes.
func migrationViolations(name, raw string) []string {
	var out []string
	add := func(format string, args ...any) {
		out = append(out, name+": "+fmt.Sprintf(format, args...))
	}

	if strings.Contains(raw, "\r") {
		add("contains CR; files are LF (.gitattributes)")
	}
	if !strings.HasSuffix(raw, "\n") {
		add("missing final newline")
	}

	// Forward-only: exactly one Up directive, no Down, no other goose directive.
	ups, noTransaction := 0, false
	for _, line := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(line)
		if !strings.Contains(t, "+goose") {
			continue
		}
		switch {
		case t == "-- +goose Up":
			ups++
		case t == "-- +goose NO TRANSACTION":
			noTransaction = true
		case strings.Contains(strings.ToLower(t), "down"):
			add("has a Down section; migrations are forward-only (REQ-058)")
		default:
			add("unknown goose directive %q", t)
		}
	}
	if ups != 1 {
		add("want exactly one '-- +goose Up' directive, found %d", ups)
	}

	code := codeLines(raw)
	text := strings.Join(code, "\n")

	// Expand/contract only: nothing destructive.
	if m := destructiveRe.FindString(text); m != "" {
		add("destructive statement %q; use expand/contract (REQ-058)", m)
	}
	// Identity columns, not serial pseudo-types.
	if serialRe.MatchString(text) {
		add("serial column type; use GENERATED ALWAYS AS IDENTITY (REQ-058)")
	}
	// timestamptz for every time: every bare timestamp must carry "with time zone".
	if len(timestampRe.FindAllString(text, -1)) > len(timestampTzRe.FindAllString(text, -1)) {
		add("timestamp without time zone; use timestamptz (REQ-058)")
	}

	// One concern per migration: a collation, or one table with indexes on that table,
	// or one index on an existing table, or one column added to an existing table.
	stmts, open := splitStatements(code)
	if open {
		add("last statement is not terminated with ';'")
	}
	var tables, indexTables []string
	collations, alters := 0, 0
	for _, s := range stmts {
		switch {
		case createTableRe.MatchString(s):
			tables = append(tables, createTableRe.FindStringSubmatch(s)[1])
		case createIndexRe.MatchString(s):
			indexTables = append(indexTables, createIndexRe.FindStringSubmatch(s)[1])
		case createCollation.MatchString(s):
			collations++
		case alterTableRe.MatchString(s):
			alters++
			for _, v := range addColumnViolations(alterTableRe.FindStringSubmatch(s)[2]) {
				add("%s", v)
			}
		default:
			add("statement is not CREATE TABLE, CREATE INDEX, CREATE COLLATION or ALTER TABLE ... ADD COLUMN, or a name is not snake_case: %.80s", s)
		}
	}
	oneConcern := false
	switch {
	case len(stmts) == 0:
		oneConcern = name == baselineName
	case len(stmts) == 1 && (collations == 1 || alters == 1):
		oneConcern = true
	case len(tables) == 1 && collations == 0 && alters == 0 && onlyOn(indexTables, tables[0]):
		oneConcern = true
	case len(tables) == 0 && collations == 0 && alters == 0 && len(indexTables) == 1:
		oneConcern = true
	}
	if !oneConcern {
		add("one concern per migration: %d statements (%d tables, %d indexes, %d collations, %d alters)",
			len(stmts), len(tables), len(indexTables), collations, alters)
	}

	// Explicit constraint names on every PRIMARY KEY, UNIQUE, REFERENCES and CHECK.
	for _, line := range code {
		if strings.HasPrefix(line, "CREATE ") {
			continue
		}
		if constraintKind.MatchString(line) && !constraintName.MatchString(line) {
			add("constraint without an explicit snake_case CONSTRAINT name: %s", line)
		}
		if referencesRe.MatchString(line) && !onDeleteRe.MatchString(line) {
			add("foreign key without explicit ON DELETE RESTRICT (REQ-058, plan C3): %s", line)
		}
	}

	if concurrentlyRe.MatchString(text) && !noTransaction {
		add("CREATE INDEX CONCURRENTLY needs '-- +goose NO TRANSACTION' (REQ-058)")
	}
	return out
}

// addColumnViolations checks the parts of one ALTER TABLE statement (the text after
// the table name). The only expand step allowed is exactly one ADD COLUMN with a
// snake_case name and a type, nullable and with no default, plus any number of
// ADD CONSTRAINT <name> CHECK (...) parts. Every other subcommand is refused.
func addColumnViolations(subcommands string) []string {
	var out []string
	columns := 0
	for _, part := range splitTopLevel(subcommands) {
		part = strings.Join(strings.Fields(part), " ")
		switch {
		case strings.HasPrefix(part, "ADD COLUMN "):
			columns++
			if notNullRe.MatchString(part) {
				out = append(out, "added column is NOT NULL; add it nullable (expand/contract, REQ-058): "+part)
			} else if !addColumnRe.MatchString(part) {
				out = append(out, "ADD COLUMN takes only a snake_case name and a type, with no default or inline constraint: "+part)
			}
		case addCheckRe.MatchString(part) && wrappedInParens(addCheckRe.FindStringSubmatch(part)[1]):
		default:
			out = append(out, fmt.Sprintf("ALTER TABLE subcommand not allowed; only ADD COLUMN and ADD CONSTRAINT <name> CHECK (...) (expand only, REQ-058): %.80s", part))
		}
	}
	if columns != 1 {
		out = append(out, fmt.Sprintf("ALTER TABLE must add exactly one column (ADD COLUMN), found %d", columns))
	}
	return out
}

// splitTopLevel splits s at the commas that are outside parentheses and outside
// single-quoted strings.
func splitTopLevel(s string) []string {
	var parts []string
	depth, quoted, start := 0, false, 0
	for i, r := range s {
		switch {
		case r == '\'':
			quoted = !quoted
		case quoted:
		case r == '(':
			depth++
		case r == ')':
			depth--
		case r == ',' && depth == 0:
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	return append(parts, s[start:])
}

// wrappedInParens reports whether s starts with '(' and the parenthesis that
// closes it is the last character of s. Quoted text is skipped.
func wrappedInParens(s string) bool {
	depth, quoted := 0, false
	for i, r := range s {
		switch {
		case r == '\'':
			quoted = !quoted
		case quoted:
		case r == '(':
			depth++
		case r == ')':
			depth--
			if depth == 0 {
				return i == len(s)-1
			}
		}
		if depth == 0 {
			return false
		}
	}
	return false
}

func onlyOn(indexTables []string, table string) bool {
	for _, t := range indexTables {
		if t != table {
			return false
		}
	}
	return true
}

func TestMigrationFileNamesAndSequence(t *testing.T) {
	t.Parallel()
	entries, err := fs.ReadDir(embeddedFS, "migrations")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, expectedMigrations) {
		t.Fatalf("embedded migrations = %v, want %v", names, expectedMigrations)
	}
	for i, name := range names {
		if name == baselineName {
			continue
		}
		if !fileNameRe.MatchString(name) {
			t.Errorf("%s: file name must be NNNN_verb_object.sql (REQ-058)", name)
			continue
		}
		if version, _ := strconv.Atoi(name[:4]); version != i+1 {
			t.Errorf("%s: version %d at position %d; versions must be contiguous", name, version, i+1)
		}
	}
}

func TestMigrationFilesFollowRules(t *testing.T) {
	t.Parallel()
	for _, name := range expectedMigrations {
		raw, err := fs.ReadFile(embeddedFS, "migrations/"+name)
		if err != nil {
			t.Fatalf("ReadFile %s: %v", name, err)
		}
		for _, v := range migrationViolations(name, string(raw)) {
			t.Error(v)
		}
	}
}

// addColumnWithChecks is the shape of 0013 and 0014: one nullable column and
// named checks, one of them over several lines with commas and parentheses.
const addColumnWithChecks = "-- +goose Up\n" +
	"-- A comment line.\n" +
	"ALTER TABLE widgets\n" +
	"    ADD COLUMN kind text,\n" +
	"    ADD CONSTRAINT widgets_kind_check CHECK (kind IN ('a', 'b')),\n" +
	"    ADD CONSTRAINT widgets_kind_size_check CHECK ((kind IS NULL) = (size IS NULL)\n" +
	"        AND (size IS NULL OR (size BETWEEN 2 AND 50 AND size % 2 = 0)));\n"

// TestMigrationRuleCheckerCatchesViolations proves the rule checks are not vacuous:
// each bad snippet must be reported with the expected message, and a good one passes.
func TestMigrationRuleCheckerCatchesViolations(t *testing.T) {
	t.Parallel()
	const good = "-- +goose Up\n" +
		"CREATE TABLE widgets (\n" +
		"    id bigint GENERATED ALWAYS AS IDENTITY,\n" +
		"    created_at timestamptz NOT NULL DEFAULT now(),\n" +
		"    CONSTRAINT widgets_pkey PRIMARY KEY (id)\n" +
		");\n"
	cases := []struct {
		name string
		sql  string
		want string
	}{
		{name: "valid table passes", sql: good},
		{name: "down section", sql: good + "-- +goose Down\nDROP TABLE widgets;\n", want: "Down section"},
		{name: "no up directive", sql: "CREATE TABLE widgets (\n    CONSTRAINT widgets_pkey PRIMARY KEY (id)\n);\n", want: "exactly one"},
		{name: "drop", sql: "-- +goose Up\nDROP TABLE widgets;\n", want: "destructive"},
		{name: "rename", sql: "-- +goose Up\nALTER TABLE widgets RENAME COLUMN a TO b;\n", want: "destructive"},
		{name: "alter column type", sql: "-- +goose Up\nALTER TABLE widgets ALTER COLUMN a TYPE bigint;\n", want: "destructive"},
		{name: "bigserial", sql: "-- +goose Up\nCREATE TABLE widgets (\n    id bigserial,\n    CONSTRAINT widgets_pkey PRIMARY KEY (id)\n);\n", want: "serial"},
		{name: "timestamp without time zone", sql: "-- +goose Up\nCREATE TABLE widgets (\n    created_at timestamp NOT NULL,\n    CONSTRAINT widgets_pkey PRIMARY KEY (created_at)\n);\n", want: "timestamp without time zone"},
		{name: "unnamed primary key", sql: "-- +goose Up\nCREATE TABLE widgets (\n    id bigint PRIMARY KEY\n);\n", want: "explicit snake_case CONSTRAINT name"},
		{name: "unnamed check", sql: "-- +goose Up\nCREATE TABLE widgets (\n    id bigint,\n    CHECK (id > 0),\n    CONSTRAINT widgets_pkey PRIMARY KEY (id)\n);\n", want: "explicit snake_case CONSTRAINT name"},
		{name: "foreign key without restrict", sql: "-- +goose Up\nCREATE TABLE widgets (\n    owner_id bigint NOT NULL,\n    CONSTRAINT widgets_pkey PRIMARY KEY (owner_id),\n    CONSTRAINT widgets_owner_fkey FOREIGN KEY (owner_id) REFERENCES users (id)\n);\n", want: "ON DELETE RESTRICT"},
		{name: "two tables in one file", sql: good + "CREATE TABLE gadgets (\n    CONSTRAINT gadgets_pkey PRIMARY KEY (id)\n);\n", want: "one concern"},
		{name: "index on another table", sql: good + "CREATE INDEX gadgets_id_idx ON gadgets (id);\n", want: "one concern"},
		{name: "concurrent index without no-transaction", sql: "-- +goose Up\nCREATE INDEX CONCURRENTLY widgets_id_idx ON widgets (id);\n", want: "NO TRANSACTION"},
		{name: "concurrent index with no-transaction passes", sql: "-- +goose Up\n-- +goose NO TRANSACTION\nCREATE INDEX CONCURRENTLY widgets_id_idx ON widgets (id);\n"},
		{name: "uppercase table name", sql: "-- +goose Up\nCREATE TABLE Widgets (\n    CONSTRAINT widgets_pkey PRIMARY KEY (id)\n);\n", want: "not CREATE TABLE"},
		{name: "unterminated statement", sql: "-- +goose Up\nCREATE INDEX widgets_id_idx ON widgets (id)\n", want: "not terminated"},
		{name: "CR line endings", sql: strings.ReplaceAll(good, "\n", "\r\n"), want: "contains CR"},
		{name: "missing final newline", sql: strings.TrimSuffix(good, "\n"), want: "final newline"},
		{name: "unknown goose directive", sql: "-- +goose StatementBegin\n" + good, want: "unknown goose directive"},

		// One expand-only ALTER TABLE ... ADD COLUMN per file (event types spec section 6; plan C1).
		{name: "added nullable column passes", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN size integer;\n"},
		{name: "added column with named checks passes", sql: addColumnWithChecks},
		{name: "added column on one line passes", sql: "-- +goose Up\nALTER TABLE widgets ADD COLUMN kind text, ADD CONSTRAINT widgets_kind_check CHECK (kind IN ('a,b', ')'));\n"},
		{name: "added column with a type modifier passes", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN price numeric(10, 2);\n"},
		{name: "added column is NOT NULL", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN size integer NOT NULL;\n", want: "is NOT NULL"},
		{name: "added column is not null in lower case", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN size integer not null default 0;\n", want: "is NOT NULL"},
		{name: "added column with a default", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN size integer DEFAULT 0;\n", want: "only a snake_case name and a type"},
		{name: "added column with an inline foreign key", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN owner_id bigint REFERENCES users (id) ON DELETE RESTRICT;\n", want: "only a snake_case name and a type"},
		{name: "added column with an uppercase name", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN Size integer;\n", want: "only a snake_case name and a type"},
		{name: "two added columns in one statement", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN a integer,\n    ADD COLUMN b integer;\n", want: "exactly one column"},
		{name: "named check without an added column", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD CONSTRAINT widgets_size_check CHECK (size > 0);\n", want: "exactly one column"},
		{name: "drop column", sql: "-- +goose Up\nALTER TABLE widgets\n    DROP COLUMN size;\n", want: "destructive"},
		{name: "set not null on an existing column", sql: "-- +goose Up\nALTER TABLE widgets\n    ALTER COLUMN size SET NOT NULL;\n", want: "subcommand"},
		{name: "added column with another subcommand", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN size integer,\n    ALTER COLUMN kind SET DEFAULT 'a';\n", want: "subcommand"},
		{name: "added column with a named unique constraint", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN code text,\n    ADD CONSTRAINT widgets_code_key UNIQUE (code);\n", want: "subcommand"},
		{name: "check that is not validated", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN size integer,\n    ADD CONSTRAINT widgets_size_check CHECK (size > 0) NOT VALID;\n", want: "subcommand"},
		{name: "check followed by another statement on its line", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN size integer,\n    ADD CONSTRAINT widgets_size_check CHECK (size > 0); CREATE INDEX widgets_size_idx ON widgets (size);\n", want: "subcommand"},
		{name: "alter only", sql: "-- +goose Up\nALTER TABLE ONLY widgets\n    ADD COLUMN size integer;\n", want: "not CREATE TABLE"},
		{name: "alter on an uppercase table name", sql: "-- +goose Up\nALTER TABLE Widgets\n    ADD COLUMN size integer;\n", want: "not CREATE TABLE"},
		{name: "unnamed inline check on the added column", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN size integer CHECK (size > 0);\n", want: "explicit snake_case CONSTRAINT name"},
		{name: "unnamed check", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN size integer,\n    ADD CHECK (size > 0);\n", want: "explicit snake_case CONSTRAINT name"},
		{name: "added foreign key without restrict", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN owner_id bigint,\n    ADD CONSTRAINT widgets_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES users (id);\n", want: "ON DELETE RESTRICT"},
		{name: "two alter statements in one file", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN a integer;\nALTER TABLE widgets\n    ADD COLUMN b integer;\n", want: "one concern"},
		{name: "alter with an index", sql: "-- +goose Up\nALTER TABLE widgets\n    ADD COLUMN size integer;\nCREATE INDEX widgets_size_idx ON widgets (size);\n", want: "one concern"},
		{name: "alter with a table", sql: good + "ALTER TABLE gadgets\n    ADD COLUMN size integer;\n", want: "one concern"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := migrationViolations("test.sql", tc.sql)
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("violations = %v, want none", got)
				}
				return
			}
			if !slices.ContainsFunc(got, func(v string) bool { return strings.Contains(v, tc.want) }) {
				t.Fatalf("violations = %v, want one containing %q", got, tc.want)
			}
		})
	}
}
