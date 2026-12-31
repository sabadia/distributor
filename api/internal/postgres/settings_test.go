package postgres_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/sabadia/distributor/api/internal/postgres/pgtest"
)

// The server must not be able to rewrite what a rule used to be.
func TestSettingHistoryIsAppendOnly(t *testing.T) {
	t.Parallel()
	_, appURL := pgtest.New(t)
	conn, err := pgx.Connect(t.Context(), appURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(t.Context()) }()

	for _, statement := range []string{`UPDATE setting_changes SET value = 'x'`, `DELETE FROM setting_changes`} {
		_, err := conn.Exec(t.Context(), statement)
		var refused *pgconn.PgError
		if !errors.As(err, &refused) || refused.Code != "42501" {
			t.Errorf("%s: want permission denied, got %v", statement, err)
		}
	}
}
