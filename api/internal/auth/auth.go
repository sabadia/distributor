// Package auth signs people in and keeps them signed in.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Errors a caller can act on.
var (
	ErrInvalidCredentials = errors.New("invalid phone number or password")
	ErrLocked             = errors.New("too many attempts, try again later")
	ErrInvalidToken       = errors.New("invalid or expired token")
)

const issuer = "distributor"

// Credentials is what the store knows about a phone number.
type Credentials struct {
	UserID       uuid.UUID
	PasswordHash string
	Disabled     bool
	Locked       bool
}

// Membership is one tenant a user belongs to, with their roles there.
type Membership struct {
	TenantID   uuid.UUID
	TenantName string
	Roles      []string
}

// Profile is the signed-in user.
type Profile struct {
	UserID      uuid.UUID
	Name        string
	Phone       string
	Memberships []Membership
}

// Store is the persistence the service needs.
type Store interface {
	// FindCredentials returns ErrInvalidCredentials for an unknown phone number.
	FindCredentials(ctx context.Context, phone string) (Credentials, error)
	RecordLogin(ctx context.Context, userID uuid.UUID, ok bool, maxFailures int, lockFor time.Duration) error
	CreateSession(ctx context.Context, userID uuid.UUID, tokenHash []byte, device string, ttl time.Duration) error
	// RotateSession returns ErrInvalidToken when the old token is unusable.
	RotateSession(ctx context.Context, oldHash, newHash []byte, ttl, grace time.Duration) (uuid.UUID, error)
	RevokeSession(ctx context.Context, tokenHash []byte) error
	// Profile returns ErrInvalidToken when the user no longer exists or is disabled.
	Profile(ctx context.Context, userID uuid.UUID) (Profile, error)
}

// Options are the service's limits. Zero values mean the defaults.
type Options struct {
	Secret     []byte
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	// MaxFailures locks the account, against guessing spread over many clients.
	MaxFailures int
	LockFor     time.Duration
	// PhoneAttempts and ClientAttempts limit sign-ins from one client address
	// within AttemptWindow: for one phone number, and in total.
	PhoneAttempts  int
	ClientAttempts int
	AttemptWindow  time.Duration
	// ParallelHashes bounds the memory that password checks use at once (64 MB each).
	ParallelHashes int
	// ReuseGrace tolerates a client that lost the answer to a refresh and retries.
	ReuseGrace time.Duration
	// CountryCode replaces the leading zero of a local phone number.
	CountryCode string
}

// DefaultOptions returns the platform defaults around secret.
func DefaultOptions(secret []byte) Options {
	return Options{
		Secret:      secret,
		AccessTTL:   15 * time.Minute,
		RefreshTTL:  30 * 24 * time.Hour,
		MaxFailures: 20,
		LockFor:     15 * time.Minute,

		PhoneAttempts:  5,
		ClientAttempts: 60,
		AttemptWindow:  10 * time.Minute,
		ParallelHashes: 4,

		ReuseGrace:  30 * time.Second,
		CountryCode: "+880",
	}
}

// Tokens is a signed-in session.
type Tokens struct {
	Access    string
	Refresh   string
	ExpiresIn time.Duration
}

// Service implements the sign-in flows.
type Service struct {
	store Store
	opts  Options
	decoy string

	phones, clients *limiter
	hashing         chan struct{}
}

// NewService returns a Service. The secret must have at least 32 bytes.
func NewService(store Store, opts Options) (*Service, error) {
	if len(opts.Secret) < 32 {
		return nil, errors.New("token secret must have at least 32 bytes")
	}
	// Checked when the phone number is unknown, so both failures take the same time.
	decoy, err := HashPassword(rand.Text())
	if err != nil {
		return nil, err
	}
	return &Service{
		store: store, opts: opts, decoy: decoy,
		phones:  newLimiter(opts.PhoneAttempts, opts.AttemptWindow),
		clients: newLimiter(opts.ClientAttempts, opts.AttemptWindow),
		hashing: make(chan struct{}, opts.ParallelHashes),
	}, nil
}

// NormalizePhone turns a phone number as typed into international form.
func NormalizePhone(phone, countryCode string) string {
	phone = strings.NewReplacer(" ", "", "-", "").Replace(phone)
	if rest, local := strings.CutPrefix(phone, "0"); local {
		return countryCode + rest
	}
	return phone
}

// Login checks a password and starts a session on device. client is the caller's address.
//
// A locked account and a wrong password answer the same way, so an answer never
// reveals whether a number is registered. ErrLocked is the client's own limit,
// which applies to any number.
func (s *Service) Login(ctx context.Context, phone, password, device, client string) (Tokens, error) {
	phone = NormalizePhone(phone, s.opts.CountryCode)
	key := client + " " + phone
	if !s.clients.take(client) || !s.phones.take(key) {
		return Tokens{}, ErrLocked
	}
	cred, err := s.store.FindCredentials(ctx, phone)
	if errors.Is(err, ErrInvalidCredentials) {
		_, _ = s.verify(ctx, s.decoy, password)
		return Tokens{}, ErrInvalidCredentials
	}
	if err != nil {
		return Tokens{}, err
	}
	ok, err := s.verify(ctx, cred.PasswordHash, password)
	if err != nil {
		return Tokens{}, err
	}
	if cred.Locked {
		return Tokens{}, ErrInvalidCredentials
	}
	ok = ok && !cred.Disabled
	if err := s.store.RecordLogin(ctx, cred.UserID, ok, s.opts.MaxFailures, s.opts.LockFor); err != nil {
		return Tokens{}, err
	}
	if !ok {
		return Tokens{}, ErrInvalidCredentials
	}
	s.phones.forget(key)
	refresh := rand.Text() + rand.Text()
	if err := s.store.CreateSession(ctx, cred.UserID, hashToken(refresh), device, s.opts.RefreshTTL); err != nil {
		return Tokens{}, err
	}
	return s.tokens(cred.UserID, refresh)
}

// verify checks a password, waiting while too many checks are already running.
func (s *Service) verify(ctx context.Context, hash, password string) (bool, error) {
	select {
	case s.hashing <- struct{}{}:
		defer func() { <-s.hashing }()
	case <-ctx.Done():
		return false, ctx.Err()
	}
	return VerifyPassword(hash, password)
}

// Refresh exchanges a refresh token for a new pair.
func (s *Service) Refresh(ctx context.Context, refresh string) (Tokens, error) {
	next := rand.Text() + rand.Text()
	userID, err := s.store.RotateSession(ctx, hashToken(refresh), hashToken(next), s.opts.RefreshTTL, s.opts.ReuseGrace)
	if err != nil {
		return Tokens{}, err
	}
	return s.tokens(userID, next)
}

// Logout ends the session that refresh belongs to.
func (s *Service) Logout(ctx context.Context, refresh string) error {
	return s.store.RevokeSession(ctx, hashToken(refresh))
}

// Authenticate returns the user an access token was issued to.
func (s *Service) Authenticate(access string) (uuid.UUID, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(access, &claims, func(*jwt.Token) (any, error) { return s.opts.Secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(issuer))
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}
	return id, nil
}

// Profile returns the signed-in user and their tenants.
func (s *Service) Profile(ctx context.Context, userID uuid.UUID) (Profile, error) {
	return s.store.Profile(ctx, userID)
}

func (s *Service) tokens(userID uuid.UUID, refresh string) (Tokens, error) {
	now := time.Now()
	access, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   userID.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.opts.AccessTTL)),
	}).SignedString(s.opts.Secret)
	if err != nil {
		return Tokens{}, fmt.Errorf("sign token: %w", err)
	}
	return Tokens{Access: access, Refresh: refresh, ExpiresIn: s.opts.AccessTTL}, nil
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
