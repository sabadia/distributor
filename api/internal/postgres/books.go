package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabadia/distributor/api/internal/books"
	"github.com/sabadia/distributor/api/internal/catalog"
)

// BookStore implements books.Store.
type BookStore struct{ pool *pgxpool.Pool }

var _ books.Store = (*BookStore)(nil)

// NewBookStore returns a store on the server role's pool.
func NewBookStore(pool *pgxpool.Pool) *BookStore { return &BookStore{pool: pool} }

const noID = `'00000000-0000-0000-0000-000000000000'`

// Post implements books.Store. A lock per tenant keeps stock and reference
// checks true until the entry is saved.
func (s *BookStore) Post(ctx context.Context, tenantID, userID uuid.UUID, build func(books.State) (books.Entry, error)) (uuid.UUID, error) {
	var id uuid.UUID
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "books:"+tenantID.String()); err != nil {
			return err
		}
		e, err := build(bookState{tx: tx, tenantID: tenantID})
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO journal_entries (tenant_id, entry_date, kind, company_id, reference, memo, reverses, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
			tenantID, e.Date, e.Kind, optional(e.CompanyID), e.Reference, e.Memo, optional(e.Reverses), userID).Scan(&id)
		if err != nil {
			return err
		}
		for _, l := range e.Lines {
			if _, err := tx.Exec(ctx, `INSERT INTO journal_lines (tenant_id, entry_id, account, company_id, amount)
				VALUES ($1, $2, $3, $4, $5::numeric)`, tenantID, id, l.Account, optional(l.CompanyID), l.Amount); err != nil {
				return err
			}
		}
		for _, m := range e.Movements {
			if _, err := tx.Exec(ctx, `INSERT INTO stock_movements (tenant_id, entry_id, product_id, godown_id, bucket, quantity, cost)
				VALUES ($1, $2, $3, $4, $5, $6, $7::numeric)`,
				tenantID, id, m.ProductID, m.GodownID, m.Bucket, m.Quantity, m.Cost); err != nil {
				return err
			}
		}
		return nil
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23503" {
		return uuid.Nil, catalog.ErrReference
	}
	if err != nil {
		return uuid.Nil, wrap("post", err)
	}
	return id, nil
}

type bookState struct {
	tx       pgx.Tx
	tenantID uuid.UUID
}

func (b bookState) OnHand(ctx context.Context, productID, godownID uuid.UUID, bucket books.Bucket) (int, error) {
	var n int
	err := b.tx.QueryRow(ctx, `SELECT coalesce(sum(quantity), 0) FROM stock_movements
		WHERE tenant_id = $1 AND product_id = $2 AND godown_id = $3 AND bucket = $4`,
		b.tenantID, productID, godownID, bucket).Scan(&n)
	return n, err
}

func (b bookState) ProductTotal(ctx context.Context, productID uuid.UUID) (int, string, error) {
	var n int
	var cost string
	err := b.tx.QueryRow(ctx, `SELECT coalesce(sum(quantity), 0), coalesce(sum(cost), 0)::text FROM stock_movements
		WHERE tenant_id = $1 AND product_id = $2`, b.tenantID, productID).Scan(&n, &cost)
	return n, cost, err
}

func (b bookState) ProductCompany(ctx context.Context, productID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := b.tx.QueryRow(ctx, `SELECT company_id FROM products WHERE tenant_id = $1 AND id = $2`, b.tenantID, productID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	return id, err
}

func (b bookState) ReferenceUsed(ctx context.Context, kind books.Kind, companyID uuid.UUID, reference string) (bool, error) {
	var used bool
	err := b.tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM journal_entries e
		WHERE e.tenant_id = $1 AND e.kind = $2 AND e.company_id = $3 AND lower(e.reference) = lower($4)
		  AND NOT EXISTS (SELECT 1 FROM journal_entries r WHERE r.tenant_id = $1 AND r.reverses = e.id))`,
		b.tenantID, kind, companyID, reference).Scan(&used)
	return used, err
}

const entryColumns = `e.id, e.entry_date, e.kind, coalesce(e.company_id, ` + noID + `), e.reference, e.memo,
	coalesce(e.reverses, ` + noID + `), EXISTS (SELECT 1 FROM journal_entries r WHERE r.reverses = e.id)`

func scanEntry(row pgx.CollectableRow) (books.Entry, error) {
	var e books.Entry
	err := row.Scan(&e.ID, &e.Date, &e.Kind, &e.CompanyID, &e.Reference, &e.Memo, &e.Reverses, &e.Reversed)
	return e, err
}

func (b bookState) Entry(ctx context.Context, id uuid.UUID) (books.Entry, error) {
	rows, err := b.tx.Query(ctx, `SELECT `+entryColumns+` FROM journal_entries e WHERE e.tenant_id = $1 AND e.id = $2`, b.tenantID, id)
	if err != nil {
		return books.Entry{}, err
	}
	e, err := pgx.CollectExactlyOneRow(rows, scanEntry)
	if errors.Is(err, pgx.ErrNoRows) {
		return books.Entry{}, books.ErrNotFound
	}
	if err != nil {
		return books.Entry{}, err
	}
	rows, err = b.tx.Query(ctx, `SELECT account, coalesce(company_id, `+noID+`), amount::text
		FROM journal_lines WHERE tenant_id = $1 AND entry_id = $2 ORDER BY id`, b.tenantID, id)
	if err != nil {
		return e, err
	}
	if e.Lines, err = pgx.CollectRows(rows, pgx.RowToStructByPos[books.Line]); err != nil {
		return e, err
	}
	rows, err = b.tx.Query(ctx, `SELECT product_id, godown_id, bucket, quantity, cost::text
		FROM stock_movements WHERE tenant_id = $1 AND entry_id = $2 ORDER BY id`, b.tenantID, id)
	if err != nil {
		return e, err
	}
	e.Movements, err = pgx.CollectRows(rows, pgx.RowToStructByPos[books.Movement])
	return e, err
}

// Stock implements books.Store.
func (s *BookStore) Stock(ctx context.Context, tenantID uuid.UUID) ([]books.Holding, error) {
	return list[books.Holding](ctx, s.pool, tenantID, `
		SELECT product_id, godown_id, bucket, sum(quantity)::int, sum(cost)::text
		FROM stock_movements WHERE tenant_id = $1
		GROUP BY product_id, godown_id, bucket HAVING sum(quantity) <> 0
		ORDER BY product_id, godown_id, bucket`)
}

// Entries implements books.Store. Lines and movements are left out.
func (s *BookStore) Entries(ctx context.Context, tenantID uuid.UUID, limit int) ([]books.Entry, error) {
	var out []books.Entry
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+entryColumns+` FROM journal_entries e
			WHERE e.tenant_id = $1 ORDER BY e.entry_date DESC, e.id DESC LIMIT $2`, tenantID, limit)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, scanEntry)
		return err
	})
	return out, wrap("list entries", err)
}

// CompanyChanges implements books.Store.
func (s *BookStore) CompanyChanges(ctx context.Context, tenantID, companyID uuid.UUID) ([]books.StatementLine, error) {
	var out []books.StatementLine
	err := InScope(ctx, s.pool, Scope{TenantID: tenantID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT e.id, e.entry_date, e.kind, e.reference, (-sum(l.amount))::text, ''
			FROM journal_entries e JOIN journal_lines l ON l.entry_id = e.id AND l.tenant_id = e.tenant_id
			WHERE e.tenant_id = $1 AND l.company_id = $2 AND l.account = 'company_payable'
			GROUP BY e.id ORDER BY e.entry_date, e.id`, tenantID, companyID)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[books.StatementLine])
		return err
	})
	return out, wrap("statement", err)
}
