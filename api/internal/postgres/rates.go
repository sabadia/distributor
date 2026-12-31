package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabadia/distributor/api/internal/pricing"
)

// RateStore implements pricing.Store.
type RateStore struct{ pool *pgxpool.Pool }

var _ pricing.Store = (*RateStore)(nil)

// NewRateStore returns a store on the server role's pool.
func NewRateStore(pool *pgxpool.Pool) *RateStore { return &RateStore{pool: pool} }

// Rates implements pricing.Store. Ids are time-ordered, so they give the order entered.
func (s *RateStore) Rates(ctx context.Context, tenantID uuid.UUID) ([]pricing.Dated, error) {
	var rates []pricing.Dated
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT product_id, effective_from, trim_scale(amount)::text, per, trim_scale(cash_off)::text,
			       buy_qty, free_qty, coalesce(trim_scale(shop_price)::text, '')
			FROM product_rates WHERE tenant_id = $1 ORDER BY id`, tenantID)
		if err != nil {
			return err
		}
		rates, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (pricing.Dated, error) {
			var r pricing.Dated
			err := row.Scan(&r.ProductID, &r.EffectiveFrom, &r.Amount, &r.Per, &r.CashOff, &r.Buy, &r.Free, &r.ShopPrice)
			return r, err
		})
		return err
	})
	return rates, wrap("read rates", err)
}

// Append implements pricing.Store.
func (s *RateStore) Append(ctx context.Context, tenantID, userID uuid.UUID, r pricing.Dated) error {
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO product_rates (tenant_id, product_id, effective_from, amount, per, cash_off, buy_qty, free_qty, shop_price, created_by)
			VALUES ($1, $2, $3, $4::numeric, $5, $6::numeric, $7, $8, nullif($9, '')::numeric, $10)`,
			tenantID, r.ProductID, r.EffectiveFrom, r.Amount, r.Per, r.CashOff, r.Buy, r.Free, r.ShopPrice, userID)
		return err
	})
	return wrap("save rate", err)
}

// Schemes implements pricing.Store.
func (s *RateStore) Schemes(ctx context.Context, tenantID uuid.UUID) ([]pricing.Scheme, error) {
	return list[pricing.Scheme](ctx, s.pool, tenantID, `
		SELECT id, product_id, name, min_quantity, coalesce(trim_scale(unit_price)::text, ''),
		       coalesce(trim_scale(cash_off)::text, ''), funded_by, starts_on, ends_on
		FROM schemes WHERE tenant_id = $1 ORDER BY starts_on DESC, id`)
}

// AddScheme implements pricing.Store.
func (s *RateStore) AddScheme(ctx context.Context, tenantID, userID uuid.UUID, v pricing.Scheme) (uuid.UUID, error) {
	var id uuid.UUID
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			INSERT INTO schemes (tenant_id, product_id, name, min_quantity, unit_price, cash_off, funded_by, starts_on, ends_on, created_by)
			VALUES ($1, $2, $3, $4, nullif($5, '')::numeric, nullif($6, '')::numeric, $7, $8, $9, $10) RETURNING id`,
			tenantID, v.ProductID, v.Name, v.MinQuantity, v.UnitPrice, v.CashOff, v.FundedBy, v.From, v.To, userID).Scan(&id)
	})
	return id, wrap("save offer", err)
}

// EndScheme implements pricing.Store. It only ever shortens an offer.
func (s *RateStore) EndScheme(ctx context.Context, tenantID, id uuid.UUID, last time.Time) error {
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE schemes SET ends_on = least(ends_on, $3) WHERE tenant_id = $1 AND id = $2`,
			tenantID, id, last)
		if err == nil && tag.RowsAffected() == 0 {
			return pricing.ErrNoProduct
		}
		return err
	})
	return wrap("end offer", err)
}
