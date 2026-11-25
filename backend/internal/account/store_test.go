package account

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestMapInsertError(t *testing.T) {
	t.Parallel()
	boom := errors.New("connection reset by peer")

	tests := []struct {
		name string
		err  error
		// want is the sentinel the error must map to. Nil means the error must
		// map to no duplicate sentinel.
		want error
	}{
		{
			name: "login constraint",
			err:  &pgconn.PgError{Code: sqlUniqueViolation, ConstraintName: constraintLoginKey},
			want: ErrLoginTaken,
		},
		{
			name: "name and surname constraint",
			err:  &pgconn.PgError{Code: sqlUniqueViolation, ConstraintName: constraintNameKey},
			want: ErrNameTaken,
		},
		{
			name: "wrapped login constraint",
			err:  fmt.Errorf("inserting: %w", &pgconn.PgError{Code: sqlUniqueViolation, ConstraintName: constraintLoginKey}),
			want: ErrLoginTaken,
		},
		{
			name: "other unique constraint is not a duplicate",
			err:  &pgconn.PgError{Code: sqlUniqueViolation, ConstraintName: "users_pkey"},
		},
		{
			name: "login constraint with another SQLSTATE is not a duplicate",
			err:  &pgconn.PgError{Code: "23503", ConstraintName: constraintLoginKey},
		},
		{
			name: "check violation is not a duplicate",
			err:  &pgconn.PgError{Code: "23514", ConstraintName: "users_login_check"},
		},
		{
			name: "connection failure is not a duplicate",
			err:  &pgconn.PgError{Code: "08006"},
		},
		{
			name: "plain error is not a duplicate",
			err:  boom,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := mapInsertError(tt.err)

			if tt.want != nil {
				if !errors.Is(got, tt.want) {
					t.Fatalf("mapInsertError() = %v, want %v", got, tt.want)
				}
				return
			}
			if errors.Is(got, ErrLoginTaken) || errors.Is(got, ErrNameTaken) {
				t.Fatalf("mapInsertError() = %v, must not be a duplicate sentinel", got)
			}
			if !errors.Is(got, tt.err) {
				t.Fatalf("mapInsertError() = %v, want it to keep %v", got, tt.err)
			}
		})
	}
}
