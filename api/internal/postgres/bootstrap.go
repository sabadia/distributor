package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// NewTenant describes a tenant and its first owner.
type NewTenant struct {
	Name, OwnerName, Phone, PasswordHash string
}

// CreateTenant adds a tenant with its owner, using the schema owner's url.
// A person who already has a login keeps their password.
func CreateTenant(ctx context.Context, url string, t NewTenant) (err error) {
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return wrap("connect", err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

	return wrap("create tenant", pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			WITH tenant AS (INSERT INTO tenants (name) VALUES ($1) RETURNING id),
			owner AS (
				INSERT INTO users (name, phone, password_hash) VALUES ($2, $3, $4)
				ON CONFLICT (phone) DO UPDATE SET phone = excluded.phone
				RETURNING id)
			INSERT INTO memberships (tenant_id, user_id, role)
			SELECT tenant.id, owner.id, 'owner' FROM tenant, owner`,
			t.Name, t.OwnerName, t.Phone, t.PasswordHash)
		return err
	}))
}
