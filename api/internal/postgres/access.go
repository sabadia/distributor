package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabadia/distributor/api/internal/access"
)

// AccessStore implements access.Store.
//
// Its queries are scoped to the tenant alone. Adding the user to the scope would
// also expose that user's rows in other tenants, because row policies add up.
type AccessStore struct{ pool *pgxpool.Pool }

var _ access.Store = (*AccessStore)(nil)

// NewAccessStore returns a store on the server role's pool.
func NewAccessStore(pool *pgxpool.Pool) *AccessStore { return &AccessStore{pool: pool} }

// Actor implements access.Store.
func (s *AccessStore) Actor(ctx context.Context, tenantID, userID uuid.UUID) (access.Actor, error) {
	actor := access.Actor{UserID: userID, TenantID: tenantID}
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			SELECT t.name, array_agg(m.role ORDER BY m.role)
			FROM memberships m
			JOIN tenants t ON t.id = m.tenant_id
			JOIN users u ON u.id = m.user_id
			WHERE m.tenant_id = $1 AND m.user_id = $2 AND t.status = 'active' AND u.disabled_at IS NULL
			GROUP BY t.name`, tenantID, userID).Scan(&actor.TenantName, &actor.Roles)
		if errors.Is(err, pgx.ErrNoRows) {
			return access.ErrNotMember
		}
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx,
			`SELECT role, permission, allowed FROM role_permissions WHERE tenant_id = $1`, tenantID)
		if err != nil {
			return err
		}
		overrides, err := pgx.CollectRows(rows, pgx.RowToStructByPos[access.Override])
		actor.Permissions = access.Resolve(actor.Roles, overrides)
		return err
	})
	return actor, wrap("read access", err)
}

// Members implements access.Store.
func (s *AccessStore) Members(ctx context.Context, tenantID uuid.UUID) ([]access.Member, error) {
	var members []access.Member
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT u.id, u.name, u.phone, array_agg(m.role ORDER BY m.role)
			FROM memberships m JOIN users u ON u.id = m.user_id
			WHERE m.tenant_id = $1
			GROUP BY u.id, u.name, u.phone ORDER BY u.name, u.id`, tenantID)
		if err != nil {
			return err
		}
		members, err = pgx.CollectRows(rows, pgx.RowToStructByPos[access.Member])
		return err
	})
	return members, wrap("list members", err)
}
