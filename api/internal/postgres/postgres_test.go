package postgres

import (
	"context"
	"crypto/rand"
	"errors"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type fixture struct {
	ownerURL, appURL string
	pool             *pgxpool.Pool
	tenantA, tenantB uuid.UUID
	userA, userB     uuid.UUID
}

// setup builds a throwaway database holding two tenants with one user each.
func setup(t *testing.T) fixture {
	t.Helper()
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		// A silent skip in CI would report tenant isolation as tested when it was not.
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL is not set")
		}
		t.Skip("TEST_DATABASE_URL is not set (make verify sets it)")
	}
	ctx := t.Context()
	name := "t_" + strings.ToLower(rand.Text()[:12])

	admin, err := pgx.Connect(ctx, adminURL)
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
	f := fixture{ownerURL: u.String()}
	must(t, Migrate(ctx, f.ownerURL))
	exec("CREATE ROLE " + name + " LOGIN PASSWORD 'test' IN ROLE distributor_app")
	u.User = url.UserPassword(name, "test")
	f.appURL = u.String()

	owner, err := pgx.Connect(ctx, f.ownerURL)
	must(t, err)
	defer func() { _ = owner.Close(context.Background()) }()
	seed := func(tenant, phone string) (tid, uid uuid.UUID) {
		must(t, owner.QueryRow(ctx, `INSERT INTO tenants (name) VALUES ($1) RETURNING id`, tenant).Scan(&tid))
		must(t, owner.QueryRow(ctx,
			`INSERT INTO users (phone, name, password_hash) VALUES ($1, $2, 'x') RETURNING id`,
			phone, tenant+" user").Scan(&uid))
		_, err := owner.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner')`, tid, uid)
		must(t, err)
		return tid, uid
	}
	f.tenantA, f.userA = seed("Alpha", "+8801000000001")
	f.tenantB, f.userB = seed("Beta", "+8801000000002")

	f.pool, err = Open(ctx, f.appURL)
	must(t, err)
	t.Cleanup(f.pool.Close)
	return f
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func ids(t *testing.T, f fixture, scope Scope, query string) []uuid.UUID {
	t.Helper()
	var got []uuid.UUID
	must(t, InScope(t.Context(), f.pool, scope, func(tx pgx.Tx) error {
		rows, err := tx.Query(t.Context(), query)
		if err != nil {
			return err
		}
		got, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	}))
	return got
}

func TestTenantIsolation(t *testing.T) {
	f := setup(t)
	tables := map[string]struct {
		query string
		own   uuid.UUID
	}{
		"tenants":     {`SELECT id FROM tenants`, f.tenantA},
		"users":       {`SELECT id FROM users`, f.userA},
		"memberships": {`SELECT tenant_id FROM memberships`, f.tenantA},
	}
	for name, tc := range tables {
		t.Run(name, func(t *testing.T) {
			if got := ids(t, f, Scope{TenantID: f.tenantA}, tc.query); !slices.Equal(got, []uuid.UUID{tc.own}) {
				t.Errorf("tenant scope saw %v, want only %v", got, tc.own)
			}
			if got := ids(t, f, Scope{}, tc.query); len(got) != 0 {
				t.Errorf("empty scope saw %v", got)
			}
			// Same pooled connection after a scoped transaction: nothing may linger.
			var n int
			must(t, f.pool.QueryRow(t.Context(), `SELECT count(*) FROM (`+tc.query+`) q`).Scan(&n))
			if n != 0 {
				t.Errorf("unscoped query saw %d rows", n)
			}
		})
	}
}

func TestUserSeesOwnTenantsBeforeChoosingOne(t *testing.T) {
	f := setup(t)
	got := ids(t, f, Scope{UserID: f.userB}, `SELECT id FROM tenants`)
	if !slices.Equal(got, []uuid.UUID{f.tenantB}) {
		t.Fatalf("got %v, want only %v", got, f.tenantB)
	}
}

func TestServerRoleCannotReadPasswordHashes(t *testing.T) {
	f := setup(t)
	err := InScope(t.Context(), f.pool, Scope{UserID: f.userA}, func(tx pgx.Tx) error {
		_, err := tx.Exec(t.Context(), `SELECT password_hash FROM users`)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("err = %v, want permission denied", err)
	}
}

func TestCannotWriteIntoAnotherTenant(t *testing.T) {
	f := setup(t)
	err := InScope(t.Context(), f.pool, Scope{TenantID: f.tenantA}, func(tx pgx.Tx) error {
		_, err := tx.Exec(t.Context(),
			`INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner')`, f.tenantB, f.userA)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "row-level security") {
		t.Fatalf("err = %v, want a row-level security violation", err)
	}
}

func TestOpenRefusesOwnerRole(t *testing.T) {
	f := setup(t)
	pool, err := Open(t.Context(), f.ownerURL)
	if pool != nil {
		pool.Close()
	}
	if !errors.Is(err, ErrRoleBypassesRLS) {
		t.Fatalf("err = %v, want ErrRoleBypassesRLS", err)
	}
}

func TestMigrateTwice(t *testing.T) {
	f := setup(t)
	must(t, Migrate(t.Context(), f.ownerURL))
}
