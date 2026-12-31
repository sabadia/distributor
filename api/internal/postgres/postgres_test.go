package postgres_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabadia/distributor/api/internal/postgres"
	"github.com/sabadia/distributor/api/internal/postgres/pgtest"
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
	ctx := t.Context()
	var f fixture
	f.ownerURL, f.appURL = pgtest.New(t)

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

	f.pool, err = postgres.Open(ctx, f.appURL)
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

func ids(t *testing.T, f fixture, scope postgres.Scope, query string) []uuid.UUID {
	t.Helper()
	var got []uuid.UUID
	must(t, postgres.InScope(t.Context(), f.pool, scope, func(tx pgx.Tx) error {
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
			if got := ids(t, f, postgres.Scope{TenantID: f.tenantA}, tc.query); !slices.Equal(got, []uuid.UUID{tc.own}) {
				t.Errorf("tenant scope saw %v, want only %v", got, tc.own)
			}
			if got := ids(t, f, postgres.Scope{}, tc.query); len(got) != 0 {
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
	got := ids(t, f, postgres.Scope{UserID: f.userB}, `SELECT id FROM tenants`)
	if !slices.Equal(got, []uuid.UUID{f.tenantB}) {
		t.Fatalf("got %v, want only %v", got, f.tenantB)
	}
}

func TestServerRoleCannotReadPasswordHashes(t *testing.T) {
	f := setup(t)
	err := postgres.InScope(t.Context(), f.pool, postgres.Scope{UserID: f.userA}, func(tx pgx.Tx) error {
		_, err := tx.Exec(t.Context(), `SELECT password_hash FROM users`)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("err = %v, want permission denied", err)
	}
}

func TestCannotWriteIntoAnotherTenant(t *testing.T) {
	f := setup(t)
	err := postgres.InScope(t.Context(), f.pool, postgres.Scope{TenantID: f.tenantA}, func(tx pgx.Tx) error {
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
	pool, err := postgres.Open(t.Context(), f.ownerURL)
	if pool != nil {
		pool.Close()
	}
	if !errors.Is(err, postgres.ErrRoleBypassesRLS) {
		t.Fatalf("err = %v, want ErrRoleBypassesRLS", err)
	}
}

func TestMigrateTwice(t *testing.T) {
	f := setup(t)
	must(t, postgres.Migrate(t.Context(), f.ownerURL))
}
