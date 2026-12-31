package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabadia/distributor/api/internal/settings"
)

// SettingsStore implements settings.Store.
type SettingsStore struct{ pool *pgxpool.Pool }

var _ settings.Store = (*SettingsStore)(nil)

// NewSettingsStore returns a store on the server role's pool.
func NewSettingsStore(pool *pgxpool.Pool) *SettingsStore { return &SettingsStore{pool: pool} }

// Changes implements settings.Store. Ids are time-ordered, so they give the order made.
func (s *SettingsStore) Changes(ctx context.Context, tenantID uuid.UUID) ([]settings.Change, error) {
	var changes []settings.Change
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT key, level, coalesce(scope_id, '00000000-0000-0000-0000-000000000000'), value, effective_from
			FROM setting_changes WHERE tenant_id = $1 ORDER BY id`, tenantID)
		if err != nil {
			return err
		}
		changes, err = pgx.CollectRows(rows, pgx.RowToStructByPos[settings.Change])
		return err
	})
	return changes, wrap("read settings", err)
}

// Append implements settings.Store.
func (s *SettingsStore) Append(ctx context.Context, tenantID, userID uuid.UUID, c settings.Change) error {
	var scope *uuid.UUID
	if c.ScopeID != uuid.Nil {
		scope = &c.ScopeID
	}
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO setting_changes (tenant_id, key, level, scope_id, value, effective_from, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			tenantID, c.Key, c.Level, scope, c.Value, c.EffectiveFrom, userID)
		return err
	})
	return wrap("save setting", err)
}
