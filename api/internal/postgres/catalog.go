package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabadia/distributor/api/internal/catalog"
)

// CatalogStore implements catalog.Store.
type CatalogStore struct{ pool *pgxpool.Pool }

var _ catalog.Store = (*CatalogStore)(nil)

// NewCatalogStore returns a store on the server role's pool.
func NewCatalogStore(pool *pgxpool.Pool) *CatalogStore { return &CatalogStore{pool: pool} }

var labelTables = map[catalog.LabelKind]string{catalog.Brand: "brands", catalog.ProductGroup: "product_groups"}

func list[T any](ctx context.Context, pool *pgxpool.Pool, tenantID uuid.UUID, query string) ([]T, error) {
	var out []T
	err := InScope(ctx, pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, tenantID)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[T])
		return err
	})
	return out, wrap("list", err)
}

// save runs an insert or update that returns the row's id.
func (s *CatalogStore) save(ctx context.Context, tenantID uuid.UUID, query string, args ...any) (uuid.UUID, error) {
	var id uuid.UUID
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, query, args...).Scan(&id)
	})
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return uuid.Nil, catalog.ErrNotFound
	case errors.As(err, &pg) && pg.Code == "23505":
		return uuid.Nil, catalog.ErrDuplicate
	case errors.As(err, &pg) && pg.Code == "23503":
		return uuid.Nil, catalog.ErrReference
	}
	return id, wrap("save", err)
}

// Companies implements catalog.Store.
func (s *CatalogStore) Companies(ctx context.Context, tenantID uuid.UUID) ([]catalog.Company, error) {
	return list[catalog.Company](ctx, s.pool, tenantID,
		`SELECT id, name, active FROM companies WHERE tenant_id = $1 ORDER BY lower(name)`)
}

// SaveCompany implements catalog.Store.
func (s *CatalogStore) SaveCompany(ctx context.Context, tenantID uuid.UUID, c catalog.Company) (uuid.UUID, error) {
	if c.ID == uuid.Nil {
		return s.save(ctx, tenantID, `INSERT INTO companies (tenant_id, name, active) VALUES ($1, $2, $3) RETURNING id`,
			tenantID, c.Name, c.Active)
	}
	return s.save(ctx, tenantID, `UPDATE companies SET name = $3, active = $4 WHERE tenant_id = $1 AND id = $2 RETURNING id`,
		tenantID, c.ID, c.Name, c.Active)
}

// Labels implements catalog.Store.
func (s *CatalogStore) Labels(ctx context.Context, tenantID uuid.UUID, kind catalog.LabelKind) ([]catalog.Label, error) {
	return list[catalog.Label](ctx, s.pool, tenantID,
		`SELECT id, company_id, name, active FROM `+labelTables[kind]+` WHERE tenant_id = $1 ORDER BY lower(name), id`)
}

// SaveLabel implements catalog.Store. A label never moves to another company.
func (s *CatalogStore) SaveLabel(ctx context.Context, tenantID uuid.UUID, kind catalog.LabelKind, l catalog.Label) (uuid.UUID, error) {
	table := labelTables[kind]
	if l.ID == uuid.Nil {
		return s.save(ctx, tenantID, `INSERT INTO `+table+` (tenant_id, company_id, name, active) VALUES ($1, $2, $3, $4) RETURNING id`,
			tenantID, l.CompanyID, l.Name, l.Active)
	}
	return s.save(ctx, tenantID, `UPDATE `+table+` SET name = $4, active = $5
		WHERE tenant_id = $1 AND id = $2 AND company_id = $3 RETURNING id`,
		tenantID, l.ID, l.CompanyID, l.Name, l.Active)
}

// Products implements catalog.Store.
func (s *CatalogStore) Products(ctx context.Context, tenantID uuid.UUID) ([]catalog.Product, error) {
	const none = `'00000000-0000-0000-0000-000000000000'`
	return list[catalog.Product](ctx, s.pool, tenantID, `
		SELECT id, company_id, coalesce(brand_id, `+none+`), coalesce(group_id, `+none+`), code, name, name_bn,
		       pack_name, pack_size, coalesce(trim_scale(weight_grams)::text, ''), active
		FROM products WHERE tenant_id = $1 ORDER BY lower(name), id`)
}

// SaveProduct implements catalog.Store. A product never moves to another company.
func (s *CatalogStore) SaveProduct(ctx context.Context, tenantID uuid.UUID, p catalog.Product) (uuid.UUID, error) {
	args := []any{
		tenantID, p.CompanyID, optional(p.BrandID), optional(p.GroupID), p.Code, p.Name, p.NameBn,
		p.PackName, p.PackSize, p.WeightGrams, p.Active,
	}
	if p.ID == uuid.Nil {
		return s.save(ctx, tenantID, `
			INSERT INTO products (tenant_id, company_id, brand_id, group_id, code, name, name_bn, pack_name, pack_size, weight_grams, active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, nullif($10, '')::numeric, $11) RETURNING id`, args...)
	}
	return s.save(ctx, tenantID, `
		UPDATE products SET brand_id = $3, group_id = $4, code = $5, name = $6, name_bn = $7,
		       pack_name = $8, pack_size = $9, weight_grams = nullif($10, '')::numeric, active = $11
		WHERE tenant_id = $1 AND company_id = $2 AND id = $12 RETURNING id`, append(args, p.ID)...)
}

// optional turns the zero id into NULL.
func optional(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}
