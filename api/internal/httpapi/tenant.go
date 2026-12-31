package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sabadia/distributor/api/internal/access"
	"github.com/sabadia/distributor/api/internal/auth"
)

const tenantHeader = "X-Tenant-ID"

type actorKey struct{}

// TenantInput documents the header every tenant operation needs. It is
// exported so the contract includes it where it is embedded.
type TenantInput struct {
	TenantID string `header:"X-Tenant-ID" required:"true" format:"uuid" doc:"The distributor being worked in"`
}

// guard builds the security every tenant operation shares.
type guard struct {
	api   huma.API
	auth  *auth.Service
	store access.Store
	log   *slog.Logger
}

// operation returns an operation that only members holding permission may call.
// An empty permission admits any member.
func (g guard) operation(id, method, path, summary string, permission access.Permission) huma.Operation {
	return huma.Operation{
		OperationID: id, Method: method, Path: path, Summary: summary, Tags: []string{"tenant"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden},
		Security:    []map[string][]string{{bearer: {}}},
		Middlewares: huma.Middlewares{requireUser(g.api, g.auth), g.requireMember(permission)},
	}
}

func (g guard) requireMember(permission access.Permission) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		deny := func(status int, message string) { _ = huma.WriteErr(g.api, ctx, status, message) }

		tenantID, err := uuid.Parse(ctx.Header(tenantHeader))
		if err != nil {
			deny(http.StatusUnprocessableEntity, tenantHeader+" must be a UUID")
			return
		}
		userID, _ := ctx.Context().Value(userKey{}).(uuid.UUID)
		actor, err := g.store.Actor(ctx.Context(), tenantID, userID)
		switch {
		case errors.Is(err, access.ErrNotMember):
			deny(http.StatusForbidden, access.ErrNotMember.Error())
		case err != nil:
			g.log.ErrorContext(ctx.Context(), "access", "error", err.Error())
			deny(http.StatusInternalServerError, "something went wrong")
		case permission != "" && !actor.Can(permission):
			deny(http.StatusForbidden, "your role does not allow this")
		default:
			next(huma.WithValue(ctx, actorKey{}, actor))
		}
	}
}

func actorFrom(ctx context.Context) access.Actor {
	actor, _ := ctx.Value(actorKey{}).(access.Actor)
	return actor
}

type tenantOutput struct {
	Body struct {
		ID          uuid.UUID `json:"id"`
		Name        string    `json:"name"`
		Roles       []string  `json:"roles" nullable:"false"`
		Permissions []string  `json:"permissions" nullable:"false" doc:"What the signed-in user may do here"`
	}
}

type memberBody struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	Phone  string    `json:"phone"`
	Roles  []string  `json:"roles" nullable:"false"`
}

type membersOutput struct {
	Body struct {
		Members []memberBody `json:"members" nullable:"false"`
	}
}

func registerTenant(g guard) {
	huma.Register(g.api, g.operation("get-tenant", http.MethodGet, "/tenant", "The selected distributor and your rights in it", ""),
		func(ctx context.Context, _ *TenantInput) (*tenantOutput, error) {
			actor := actorFrom(ctx)
			out := &tenantOutput{}
			out.Body.ID, out.Body.Name, out.Body.Roles = actor.TenantID, actor.TenantName, actor.Roles
			out.Body.Permissions = make([]string, 0, len(actor.Permissions))
			for _, p := range actor.Permissions {
				out.Body.Permissions = append(out.Body.Permissions, string(p))
			}
			return out, nil
		})

	huma.Register(g.api, g.operation("list-members", http.MethodGet, "/members", "People who work here", access.MembersRead),
		func(ctx context.Context, _ *TenantInput) (*membersOutput, error) {
			members, err := g.store.Members(ctx, actorFrom(ctx).TenantID)
			if err != nil {
				g.log.ErrorContext(ctx, "members", "error", err.Error())
				return nil, huma.Error500InternalServerError("something went wrong")
			}
			out := &membersOutput{}
			out.Body.Members = make([]memberBody, 0, len(members))
			for _, m := range members {
				out.Body.Members = append(out.Body.Members, memberBody(m))
			}
			return out, nil
		})
}
