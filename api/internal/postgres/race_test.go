package postgres_test

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/sabadia/distributor/api/internal/postgres"
)

// The server role belongs to the whole cluster, so first migrations of several
// databases must not collide over creating it. This bites on a cluster that does
// not have the role yet, which is what CI and a new installation are.
func TestConcurrentFirstMigrations(t *testing.T) {
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL is not set")
		}
		t.Skip("TEST_DATABASE_URL is not set (make verify sets it)")
	}
	admin, err := pgx.Connect(t.Context(), adminURL)
	must(t, err)
	t.Cleanup(func() { _ = admin.Close(context.Background()) })

	var urls []string
	for range 8 {
		name := "t_" + strings.ToLower(rand.Text()[:12])
		_, err := admin.Exec(t.Context(), "CREATE DATABASE "+name)
		must(t, err)
		t.Cleanup(func() {
			_, err := admin.Exec(context.Background(), "DROP DATABASE "+name+" WITH (FORCE)")
			must(t, err)
		})
		u, err := url.Parse(adminURL)
		must(t, err)
		u.Path = "/" + name
		urls = append(urls, u.String())
	}

	var wg sync.WaitGroup
	for _, u := range urls {
		wg.Go(func() {
			if err := postgres.Migrate(t.Context(), u); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}
