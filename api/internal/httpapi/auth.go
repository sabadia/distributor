package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sabadia/distributor/api/internal/auth"
)

const bearer = "bearer"

type userKey struct{}

type tokenBody struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in" doc:"Seconds until the access token expires"`
}

type tokenOutput struct{ Body tokenBody }

type loginInput struct {
	Body struct {
		Phone    string `json:"phone" minLength:"6" maxLength:"20"`
		Password string `json:"password" minLength:"1" maxLength:"128"`
		Device   string `json:"device" minLength:"1" maxLength:"100" doc:"Name shown in the list of signed-in devices"`
	}
}

type refreshInput struct {
	Body struct {
		RefreshToken string `json:"refresh_token" minLength:"1" maxLength:"200"`
	}
}

type membershipBody struct {
	TenantID   uuid.UUID `json:"tenant_id"`
	TenantName string    `json:"tenant_name"`
	Roles      []string  `json:"roles" nullable:"false"`
}

type meOutput struct {
	Body struct {
		ID          uuid.UUID        `json:"id"`
		Name        string           `json:"name"`
		Phone       string           `json:"phone"`
		Memberships []membershipBody `json:"memberships" nullable:"false"`
	}
}

type clientKey struct{}

// clientAddress records who is calling. Behind a trusted proxy that is the last
// X-Forwarded-For entry, the one the proxy wrote; earlier ones are the caller's claim.
func clientAddress(trustProxy bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			addr, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				addr = r.RemoteAddr
			}
			if forwarded := r.Header.Values("X-Forwarded-For"); trustProxy && len(forwarded) > 0 {
				parts := strings.Split(forwarded[len(forwarded)-1], ",")
				addr = strings.TrimSpace(parts[len(parts)-1])
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientKey{}, addr)))
		})
	}
}

func clientAddr(ctx context.Context) string {
	addr, _ := ctx.Value(clientKey{}).(string)
	return addr
}

func registerAuth(api huma.API, svc *auth.Service, log *slog.Logger) {
	// The real cause is logged; the client learns nothing about the server.
	fail := func(ctx context.Context, err error) error {
		switch {
		case errors.Is(err, auth.ErrInvalidCredentials), errors.Is(err, auth.ErrInvalidToken):
			return huma.Error401Unauthorized(err.Error())
		case errors.Is(err, auth.ErrLocked):
			return huma.Error429TooManyRequests(err.Error())
		default:
			log.ErrorContext(ctx, "auth", "error", err.Error())
			return huma.Error500InternalServerError("something went wrong")
		}
	}
	tokens := func(t auth.Tokens) *tokenOutput {
		return &tokenOutput{Body: tokenBody{AccessToken: t.Access, RefreshToken: t.Refresh, ExpiresIn: int(t.ExpiresIn.Seconds())}}
	}
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: path, Summary: summary, Tags: []string{"auth"}}
	}

	login := op("login", http.MethodPost, "/auth/login", "Sign in with phone and password")
	login.Errors = []int{http.StatusUnauthorized, http.StatusTooManyRequests}
	huma.Register(api, login, func(ctx context.Context, in *loginInput) (*tokenOutput, error) {
		t, err := svc.Login(ctx, in.Body.Phone, in.Body.Password, in.Body.Device, clientAddr(ctx))
		if err != nil {
			return nil, fail(ctx, err)
		}
		return tokens(t), nil
	})

	refresh := op("refresh-token", http.MethodPost, "/auth/refresh", "Exchange a refresh token for a new pair")
	refresh.Errors = []int{http.StatusUnauthorized}
	huma.Register(api, refresh, func(ctx context.Context, in *refreshInput) (*tokenOutput, error) {
		t, err := svc.Refresh(ctx, in.Body.RefreshToken)
		if err != nil {
			return nil, fail(ctx, err)
		}
		return tokens(t), nil
	})

	logout := op("logout", http.MethodPost, "/auth/logout", "End a session")
	logout.DefaultStatus = http.StatusNoContent
	huma.Register(api, logout, func(ctx context.Context, in *refreshInput) (*struct{}, error) {
		if err := svc.Logout(ctx, in.Body.RefreshToken); err != nil {
			return nil, fail(ctx, err)
		}
		return nil, nil
	})

	me := op("get-me", http.MethodGet, "/me", "The signed-in user and their tenants")
	me.Errors = []int{http.StatusUnauthorized}
	me.Security = []map[string][]string{{bearer: {}}}
	me.Middlewares = huma.Middlewares{requireUser(api, svc)}
	huma.Register(api, me, func(ctx context.Context, _ *struct{}) (*meOutput, error) {
		userID, _ := ctx.Value(userKey{}).(uuid.UUID)
		p, err := svc.Profile(ctx, userID)
		if err != nil {
			return nil, fail(ctx, err)
		}
		out := &meOutput{}
		out.Body.ID, out.Body.Name, out.Body.Phone = p.UserID, p.Name, p.Phone
		out.Body.Memberships = make([]membershipBody, 0, len(p.Memberships))
		for _, m := range p.Memberships {
			out.Body.Memberships = append(out.Body.Memberships, membershipBody(m))
		}
		return out, nil
	})
}

func requireUser(api huma.API, svc *auth.Service) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		token, ok := strings.CutPrefix(ctx.Header("Authorization"), "Bearer ")
		if ok {
			if userID, err := svc.Authenticate(token); err == nil {
				next(huma.WithValue(ctx, userKey{}, userID))
				return
			}
		}
		_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, auth.ErrInvalidToken.Error())
	}
}
