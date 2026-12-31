// Package postgres is the storage adapter.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrRoleBypassesRLS means the server was given a database login that tenant isolation cannot bind.
var ErrRoleBypassesRLS = errors.New("database role bypasses row-level security")

// Open connects as the server's role and refuses a role that row-level security would not restrict.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	var unsafe bool
	err = pool.QueryRow(ctx, `
		SELECT r.rolsuper OR r.rolbypassrls OR EXISTS (
			SELECT 1 FROM pg_tables t
			WHERE t.schemaname = 'public' AND pg_has_role(current_user, t.tableowner, 'MEMBER'))
		FROM pg_roles r WHERE r.rolname = current_user`).Scan(&unsafe)
	if err == nil && unsafe {
		err = ErrRoleBypassesRLS
	}
	if err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// Scope says on whose behalf a transaction runs. A zero ID matches no rows.
type Scope struct {
	TenantID uuid.UUID
	UserID   uuid.UUID
}

// InScope runs fn in a transaction limited to scope. The limit ends with the transaction,
// so a pooled connection never carries it to the next request.
func InScope(ctx context.Context, pool *pgxpool.Pool, scope Scope, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`SELECT set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)`,
			setting(scope.TenantID), setting(scope.UserID))
		if err != nil {
			return fmt.Errorf("set scope: %w", err)
		}
		return fn(tx)
	})
}

func setting(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}
