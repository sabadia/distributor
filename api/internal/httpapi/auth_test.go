package httpapi_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/sabadia/distributor/api/internal/auth"
	"github.com/sabadia/distributor/api/internal/books"
	"github.com/sabadia/distributor/api/internal/catalog"
	"github.com/sabadia/distributor/api/internal/httpapi"
	"github.com/sabadia/distributor/api/internal/postgres"
	"github.com/sabadia/distributor/api/internal/postgres/pgtest"
	"github.com/sabadia/distributor/api/internal/pricing"
	"github.com/sabadia/distributor/api/internal/settings"
)

const (
	phone    = "01700000001"
	password = "correct horse"
)

type server struct {
	t        *testing.T
	handler  http.Handler
	ownerURL string
	logs     *bytes.Buffer
	// forwarded is sent as X-Forwarded-For when set.
	forwarded string
	// tenant is sent as X-Tenant-ID when set.
	tenant string
}

func newServer(t *testing.T, change func(*auth.Options), options ...httpapi.Option) server {
	t.Helper()
	ownerURL, appURL := pgtest.New(t)
	hash, err := auth.HashPassword(password)
	must(t, err)
	must(t, postgres.CreateTenant(t.Context(), ownerURL, postgres.NewTenant{
		Name: "Alpha", OwnerName: "Test Owner", Phone: "+8801700000001", PasswordHash: hash,
	}))
	pool, err := postgres.Open(t.Context(), appURL)
	must(t, err)
	t.Cleanup(pool.Close)

	opts := auth.DefaultOptions([]byte("0123456789abcdef0123456789abcdef"))
	if change != nil {
		change(&opts)
	}
	svc, err := auth.NewService(postgres.NewAuthStore(pool), opts)
	must(t, err)
	logs := &bytes.Buffer{}
	options = append(options, httpapi.WithAccess(postgres.NewAccessStore(pool)),
		httpapi.WithCatalog(catalog.NewService(postgres.NewCatalogStore(pool))),
		httpapi.WithSettings(settings.NewService(postgres.NewSettingsStore(pool), time.Now)),
		httpapi.WithBooks(books.NewService(postgres.NewBookStore(pool), settings.NewService(postgres.NewSettingsStore(pool), time.Now))),
		httpapi.WithPricing(pricing.NewService(postgres.NewRateStore(pool), postgres.NewCatalogStore(pool),
			settings.NewService(postgres.NewSettingsStore(pool), time.Now))))
	h, _ := httpapi.New(slog.New(slog.NewJSONHandler(logs, nil)), svc, options...)
	return server{t: t, handler: h, ownerURL: ownerURL, logs: logs}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type response struct {
	code int
	body map[string]any
}

func (s server) call(method, path, token string, body any) response {
	s.t.Helper()
	var payload bytes.Buffer
	if body != nil {
		must(s.t, json.NewEncoder(&payload).Encode(body))
	}
	req := httptest.NewRequestWithContext(s.t.Context(), method, path, &payload)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if s.forwarded != "" {
		req.Header.Set("X-Forwarded-For", s.forwarded)
	}
	if s.tenant != "" {
		req.Header.Set("X-Tenant-ID", s.tenant)
	}
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	res := response{code: rec.Code}
	if rec.Body.Len() > 0 {
		must(s.t, json.Unmarshal(rec.Body.Bytes(), &res.body))
	}
	return res
}

func (s server) login(phone, password string) response {
	s.t.Helper()
	return s.call(http.MethodPost, "/auth/login", "", map[string]string{"phone": phone, "password": password, "device": "test"})
}

func (s server) refresh(token any) response {
	s.t.Helper()
	return s.call(http.MethodPost, "/auth/refresh", "", map[string]any{"refresh_token": token})
}

func (s server) sql(query string) {
	s.t.Helper()
	conn, err := pgx.Connect(s.t.Context(), s.ownerURL)
	must(s.t, err)
	defer func() { _ = conn.Close(s.t.Context()) }()
	_, err = conn.Exec(s.t.Context(), query)
	must(s.t, err)
}

// value runs a statement as the schema owner and returns its single value.
func (s server) value(query string, args ...any) string {
	s.t.Helper()
	conn, err := pgx.Connect(s.t.Context(), s.ownerURL)
	must(s.t, err)
	defer func() { _ = conn.Close(s.t.Context()) }()
	var out string
	must(s.t, conn.QueryRow(s.t.Context(), query, args...).Scan(&out))
	return out
}

// in calls a tenant operation.
func (s server) in(tenantID, path, token string) response {
	s.t.Helper()
	s.tenant = tenantID
	return s.call(http.MethodGet, path, token, nil)
}

func want(t *testing.T, got response, code int) response {
	t.Helper()
	if got.code != code {
		t.Fatalf("status = %d %v, want %d", got.code, got.body, code)
	}
	return got
}

func TestSignInAndReadProfile(t *testing.T) {
	s := newServer(t, nil)
	tokens := want(t, s.login(phone, password), http.StatusOK)

	me := want(t, s.call(http.MethodGet, "/me", tokens.body["access_token"].(string), nil), http.StatusOK)
	memberships := me.body["memberships"].([]any)
	if me.body["name"] != "Test Owner" || len(memberships) != 1 {
		t.Fatalf("me = %v", me.body)
	}
	if m := memberships[0].(map[string]any); m["tenant_name"] != "Alpha" || m["roles"].([]any)[0] != "owner" {
		t.Fatalf("membership = %v", m)
	}
	want(t, s.call(http.MethodGet, "/me", "", nil), http.StatusUnauthorized)
	want(t, s.call(http.MethodGet, "/me", tokens.body["refresh_token"].(string), nil), http.StatusUnauthorized)

	s.sql(`UPDATE users SET disabled_at = now()`)
	want(t, s.call(http.MethodGet, "/me", tokens.body["access_token"].(string), nil), http.StatusUnauthorized)
	want(t, s.refresh(tokens.body["refresh_token"]), http.StatusUnauthorized)
	want(t, s.login(phone, password), http.StatusUnauthorized)
}

func TestWrongPasswordAndUnknownPhoneLookTheSame(t *testing.T) {
	s := newServer(t, nil)
	wrong := want(t, s.login(phone, "nope nope"), http.StatusUnauthorized)
	unknown := want(t, s.login("01999999999", password), http.StatusUnauthorized)
	if wrong.body["detail"] != unknown.body["detail"] {
		t.Fatalf("answers differ: %v / %v", wrong.body, unknown.body)
	}
}

func TestClientLimitIsTheSameForAnyNumber(t *testing.T) {
	s := newServer(t, nil)
	for _, number := range []string{phone, "01999999999"} {
		for range 5 {
			want(t, s.login(number, "nope nope"), http.StatusUnauthorized)
		}
		want(t, s.login(number, password), http.StatusTooManyRequests)
	}
}

func TestAccountLockIsNotRevealed(t *testing.T) {
	s := newServer(t, func(o *auth.Options) { o.MaxFailures = 3 })
	for range 3 {
		want(t, s.login(phone, "nope nope"), http.StatusUnauthorized)
	}
	locked := want(t, s.login(phone, password), http.StatusUnauthorized)
	unknown := want(t, s.login("01999999999", password), http.StatusUnauthorized)
	if locked.body["detail"] != unknown.body["detail"] {
		t.Fatalf("a locked account answers differently: %v / %v", locked.body, unknown.body)
	}
	s.sql(`UPDATE users SET locked_until = now() - interval '1 second'`)
	want(t, s.login(phone, password), http.StatusOK)
}

func TestForwardedAddressNeedsATrustedProxy(t *testing.T) {
	for _, trust := range []bool{false, true} {
		s := newServer(t, func(o *auth.Options) { o.ClientAttempts = 1 }, httpapi.TrustProxy(trust))
		code := func(forwarded string) int {
			s.forwarded = forwarded
			return s.login(phone, password).code
		}
		first, second := code("10.0.0.1"), code("10.0.0.2")
		want := http.StatusTooManyRequests // a made-up header changes nothing
		if trust {
			want = http.StatusOK
		}
		if first != http.StatusOK || second != want {
			t.Errorf("trust=%v: %d then %d, want 200 then %d", trust, first, second, want)
		}
	}
}

func TestReusedRefreshTokenRevokesTheSession(t *testing.T) {
	s := newServer(t, func(o *auth.Options) { o.ReuseGrace = 0 })
	first := want(t, s.login(phone, password), http.StatusOK).body["refresh_token"]
	second := want(t, s.refresh(first), http.StatusOK).body["refresh_token"]
	want(t, s.refresh(first), http.StatusUnauthorized)
	want(t, s.refresh(second), http.StatusUnauthorized)
}

func TestRefreshRetryWithinGraceSucceeds(t *testing.T) {
	s := newServer(t, nil)
	first := want(t, s.login(phone, password), http.StatusOK).body["refresh_token"]
	want(t, s.refresh(first), http.StatusOK)
	want(t, s.refresh(first), http.StatusOK)
}

func TestLogoutEndsTheSession(t *testing.T) {
	s := newServer(t, nil)
	token := want(t, s.login(phone, password), http.StatusOK).body["refresh_token"]
	want(t, s.call(http.MethodPost, "/auth/logout", "", map[string]any{"refresh_token": token}), http.StatusNoContent)
	want(t, s.refresh(token), http.StatusUnauthorized)
}

func TestSignInLogsNoCredentials(t *testing.T) {
	s := newServer(t, nil)
	tokens := want(t, s.login(phone, password), http.StatusOK)
	want(t, s.login(phone, "SECRETWRONG"), http.StatusUnauthorized)
	for _, secret := range []string{password, "SECRETWRONG", "1700000001", tokens.body["refresh_token"].(string), tokens.body["access_token"].(string)} {
		if strings.Contains(s.logs.String(), secret) {
			t.Errorf("logs contain %q", secret)
		}
	}
}
