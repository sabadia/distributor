package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sabadia/distributor/api/internal/access"
	"github.com/sabadia/distributor/api/internal/pricing"
	"github.com/sabadia/distributor/api/internal/settings"
)

// SchemeFields describes an offer.
type SchemeFields struct {
	ProductID   uuid.UUID `json:"product_id"`
	Name        string    `json:"name" minLength:"1" maxLength:"100"`
	MinQuantity int       `json:"min_quantity" minimum:"1" maximum:"1000000" doc:"Pieces that must be ordered"`
	UnitPrice   string    `json:"unit_price,omitempty" maxLength:"20" doc:"Price per piece instead of the shop price"`
	CashOff     string    `json:"cash_off,omitempty" maxLength:"20" doc:"Off the line for every min_quantity pieces"`
	FundedBy    string    `json:"funded_by" enum:"company,distributor"`
	From        string    `json:"from,omitempty" format:"date" doc:"Today when left out"`
	To          string    `json:"to" format:"date"`
}

type schemeBody struct {
	ID uuid.UUID `json:"id"`
	SchemeFields
}

type schemeInput struct {
	TenantInput
	Body SchemeFields
}

type endSchemeInput struct {
	TenantInput
	ID   string `path:"id" format:"uuid"`
	Body struct {
		LastDay string `json:"last_day,omitempty" format:"date" doc:"Today when left out; yesterday stops it now"`
	}
}

type quoteInput struct {
	TenantInput
	ProductID string `query:"product_id" format:"uuid" required:"true"`
	Quantity  int    `query:"quantity" minimum:"1" maximum:"1000000" required:"true"`
}

type appliedBody struct {
	Name     string `json:"name"`
	Amount   string `json:"amount"`
	FundedBy string `json:"funded_by"`
}

type quoteOutput struct {
	Body struct {
		Quantity int           `json:"quantity"`
		Gross    string        `json:"gross"`
		Net      string        `json:"net"`
		Offers   []appliedBody `json:"offers" nullable:"false"`
	}
}

func registerSchemes(g guard, svc *pricing.Service) {
	fail := func(ctx context.Context, err error) error {
		switch {
		case errors.Is(err, pricing.ErrNoProduct), errors.Is(err, pricing.ErrNoPrice):
			return huma.Error404NotFound(err.Error())
		case errors.Is(err, pricing.ErrInvalid), errors.Is(err, settings.ErrPastDate):
			return huma.Error422UnprocessableEntity(err.Error())
		default:
			g.log.ErrorContext(ctx, "offers", "error", err.Error())
			return huma.Error500InternalServerError("something went wrong")
		}
	}

	huma.Register(g.api, g.operation("list-schemes", http.MethodGet, "/schemes", "Offers, newest first", access.PricesRead),
		func(ctx context.Context, _ *TenantInput) (*listOutput[schemeBody], error) {
			items, err := svc.Schemes(ctx, actorFrom(ctx).TenantID)
			if err != nil {
				return nil, fail(ctx, err)
			}
			out := &listOutput[schemeBody]{}
			out.Body.Items, _ = convert(items, nil, func(v pricing.Scheme) schemeBody {
				return schemeBody{ID: v.ID, SchemeFields: SchemeFields{
					ProductID: v.ProductID, Name: v.Name, MinQuantity: v.MinQuantity, UnitPrice: v.UnitPrice,
					CashOff: v.CashOff, FundedBy: string(v.FundedBy),
					From: v.From.Format(time.DateOnly), To: v.To.Format(time.DateOnly),
				}}
			})
			return out, nil
		})

	create := g.operation("create-scheme", http.MethodPost, "/schemes", "Start an offer", access.PricesWrite)
	create.DefaultStatus = http.StatusCreated
	huma.Register(g.api, create, func(ctx context.Context, in *schemeInput) (*idOutput, error) {
		from, err := parseDate(in.Body.From)
		if err != nil {
			return nil, err
		}
		to, err := parseDate(in.Body.To)
		if err != nil {
			return nil, err
		}
		actor := actorFrom(ctx)
		id, err := svc.AddScheme(ctx, actor.TenantID, actor.UserID, pricing.Scheme{
			ProductID: in.Body.ProductID, Name: in.Body.Name, MinQuantity: in.Body.MinQuantity,
			UnitPrice: in.Body.UnitPrice, CashOff: in.Body.CashOff, FundedBy: pricing.Funder(in.Body.FundedBy),
			From: from, To: to,
		})
		if err != nil {
			return nil, fail(ctx, err)
		}
		out := &idOutput{}
		out.Body.ID = id
		return out, nil
	})

	end := g.operation("end-scheme", http.MethodPost, "/schemes/{id}/end", "Stop an offer", access.PricesWrite)
	end.DefaultStatus = http.StatusNoContent
	huma.Register(g.api, end, func(ctx context.Context, in *endSchemeInput) (*struct{}, error) {
		last, err := parseDate(in.Body.LastDay)
		if err != nil {
			return nil, err
		}
		if err := svc.EndScheme(ctx, actorFrom(ctx).TenantID, optionalID(in.ID), last); err != nil {
			return nil, fail(ctx, err)
		}
		return nil, nil //nolint:nilnil // 204 has no body
	})

	huma.Register(g.api, g.operation("quote-line", http.MethodGet, "/quote", "What a shop pays for a quantity today", access.PricesRead),
		func(ctx context.Context, in *quoteInput) (*quoteOutput, error) {
			q, err := svc.Quote(ctx, actorFrom(ctx).TenantID, optionalID(in.ProductID), in.Quantity)
			if err != nil {
				return nil, fail(ctx, err)
			}
			out := &quoteOutput{}
			out.Body.Quantity, out.Body.Gross, out.Body.Net = q.Quantity, q.Gross, q.Net
			out.Body.Offers, _ = convert(q.Offers, nil, func(a pricing.Applied) appliedBody {
				return appliedBody{Name: a.Name, Amount: a.Amount, FundedBy: string(a.FundedBy)}
			})
			return out, nil
		})
}
