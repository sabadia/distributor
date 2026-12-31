// Package pgtest gives a test its own migrated database.
package pgtest

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/sabadia/distributor/api/internal/postgres"
)

// New creates a throwaway database and returns the schema owner's url and the
// server role's url. It needs TEST_DATABASE_URL to point at a superuser.
func New(t *testing.T) (ownerURL, appURL string) {
	t.Helper()
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		// A silent skip in CI would report tenant isolation as tested when it was not.
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL is not set")
		}
		t.Skip("TEST_DATABASE_URL is not set (make verify sets it)")
	}
	name := "t_" + strings.ToLower(rand.Text()[:12])

	admin, err := pgx.Connect(t.Context(), adminURL)
	must(t, err)
	exec := func(sql string) {
		_, err := admin.Exec(context.Background(), sql)
		must(t, err)
	}
	exec("CREATE DATABASE " + name)
	t.Cleanup(func() {
		exec("DROP DATABASE " + name + " WITH (FORCE)")
		exec("DROP ROLE IF EXISTS " + name)
		_ = admin.Close(context.Background())
	})

	u, err := url.Parse(adminURL)
	must(t, err)
	u.Path = "/" + name
	ownerURL = u.String()
	must(t, postgres.Migrate(t.Context(), ownerURL))
	exec("CREATE ROLE " + name + " LOGIN PASSWORD 'test' IN ROLE distributor_app")
	u.User = url.UserPassword(name, "test")
	return ownerURL, u.String()
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
