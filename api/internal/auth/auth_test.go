package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var secret = []byte("0123456789abcdef0123456789abcdef")

func TestPassword(t *testing.T) {
	t.Parallel()
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	for password, want := range map[string]bool{"correct horse": true, "wrong horse": false} {
		got, err := VerifyPassword(hash, password)
		if err != nil || got != want {
			t.Errorf("VerifyPassword(%q) = %v, %v; want %v", password, got, err, want)
		}
	}
	if _, err := HashPassword("short"); !errors.Is(err, ErrWeakPassword) {
		t.Errorf("err = %v, want ErrWeakPassword", err)
	}
	if _, err := VerifyPassword("plaintext", "plaintext"); err == nil {
		t.Error("an unreadable hash must be an error")
	}
}

func TestNormalizePhone(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"01712-345 678":  "+8801712345678",
		"+8801712345678": "+8801712345678",
	} {
		if got := NormalizePhone(in, "+880"); got != want {
			t.Errorf("NormalizePhone(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAuthenticateRejectsForgedTokens(t *testing.T) {
	t.Parallel()
	s, err := NewService(nil, DefaultOptions(secret))
	if err != nil {
		t.Fatal(err)
	}
	sign := func(method jwt.SigningMethod, key any, claims jwt.RegisteredClaims) string {
		token, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	id := uuid.New()
	valid := jwt.RegisteredClaims{Issuer: issuer, Subject: id.String(), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute))}
	expired, otherIssuer, forever := valid, valid, valid
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	otherIssuer.Issuer = "someone-else"
	forever.ExpiresAt = nil

	if got, err := s.Authenticate(sign(jwt.SigningMethodHS256, secret, valid)); err != nil || got != id {
		t.Fatalf("valid token: %v, %v", got, err)
	}
	for name, token := range map[string]string{
		"unsigned":     sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"other secret": sign(jwt.SigningMethodHS256, []byte("ffffffffffffffffffffffffffffffff"), valid),
		"other alg":    sign(jwt.SigningMethodHS512, secret, valid),
		"expired":      sign(jwt.SigningMethodHS256, secret, expired),
		"other issuer": sign(jwt.SigningMethodHS256, secret, otherIssuer),
		"no expiry":    sign(jwt.SigningMethodHS256, secret, forever),
		"garbage":      "garbage",
	} {
		if _, err := s.Authenticate(token); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: err = %v, want ErrInvalidToken", name, err)
		}
	}
}

func TestShortSecretRefused(t *testing.T) {
	t.Parallel()
	if _, err := NewService(nil, DefaultOptions([]byte("short"))); err == nil {
		t.Fatal("a short secret must be refused")
	}
}
