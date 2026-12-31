package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabadia/distributor/api/internal/auth"
)

// AuthStore implements auth.Store.
type AuthStore struct{ pool *pgxpool.Pool }

var _ auth.Store = (*AuthStore)(nil)

// NewAuthStore returns a store on the server role's pool.
func NewAuthStore(pool *pgxpool.Pool) *AuthStore { return &AuthStore{pool: pool} }

// FindCredentials implements auth.Store.
func (s *AuthStore) FindCredentials(ctx context.Context, phone string) (auth.Credentials, error) {
	var c auth.Credentials
	err := s.pool.QueryRow(ctx, `SELECT id, password_hash, disabled, locked FROM auth_find_user($1)`, phone).
		Scan(&c.UserID, &c.PasswordHash, &c.Disabled, &c.Locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, auth.ErrInvalidCredentials
	}
	return c, wrap("find user", err)
}

// RecordLogin implements auth.Store.
func (s *AuthStore) RecordLogin(ctx context.Context, userID uuid.UUID, ok bool, maxFailures int, lockFor time.Duration) error {
	_, err := s.pool.Exec(ctx, `SELECT auth_record_login($1, $2, $3, $4)`, userID, ok, maxFailures, lockFor)
	return wrap("record login", err)
}

// CreateSession implements auth.Store.
func (s *AuthStore) CreateSession(ctx context.Context, userID uuid.UUID, hash []byte, device string, ttl time.Duration) error {
	_, err := s.pool.Exec(ctx, `SELECT auth_create_session($1, $2, $3, $4)`, userID, hash, device, ttl)
	return wrap("create session", err)
}

// RotateSession implements auth.Store.
func (s *AuthStore) RotateSession(ctx context.Context, oldHash, newHash []byte, ttl, grace time.Duration) (uuid.UUID, error) {
	var userID *uuid.UUID
	err := s.pool.QueryRow(ctx, `SELECT auth_rotate_session($1, $2, $3, $4)`, oldHash, newHash, ttl, grace).Scan(&userID)
	if err != nil {
		return uuid.Nil, wrap("rotate session", err)
	}
	if userID == nil {
		return uuid.Nil, auth.ErrInvalidToken
	}
	return *userID, nil
}

// RevokeSession implements auth.Store.
func (s *AuthStore) RevokeSession(ctx context.Context, hash []byte) error {
	_, err := s.pool.Exec(ctx, `SELECT auth_revoke_session($1)`, hash)
	return wrap("revoke session", err)
}

// Profile implements auth.Store.
func (s *AuthStore) Profile(ctx context.Context, userID uuid.UUID) (auth.Profile, error) {
	p := auth.Profile{UserID: userID}
	err := InScope(ctx, s.pool, Scope{UserID: userID}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT name, phone FROM users WHERE id = $1 AND disabled_at IS NULL`, userID).
			Scan(&p.Name, &p.Phone)
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.ErrInvalidToken
		}
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT t.id, t.name, array_agg(m.role ORDER BY m.role)
			FROM memberships m JOIN tenants t ON t.id = m.tenant_id
			WHERE m.user_id = $1 AND t.status = 'active'
			GROUP BY t.id, t.name ORDER BY t.name`, userID)
		if err != nil {
			return err
		}
		p.Memberships, err = pgx.CollectRows(rows, pgx.RowToStructByPos[auth.Membership])
		return err
	})
	return p, wrap("read profile", err)
}

func wrap(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", what, err)
}
