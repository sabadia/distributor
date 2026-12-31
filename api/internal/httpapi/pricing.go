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

// RateFields is exported so the schema includes it where it is embedded.
type RateFields struct {
	Amount    string `json:"amount" maxLength:"20" doc:"The company's rate"`
	Per       string `json:"per" enum:"piece,pack"`
	CashOff   string `json:"cash_off,omitempty" maxLength:"20" doc:"Taken off each piece"`
	BuyQty    int    `json:"buy_qty,omitempty" minimum:"0" maximum:"100000"`
	FreeQty   int    `json:"free_qty,omitempty" minimum:"0" maximum:"100000"`
	ShopPrice string `json:"shop_price,omitempty" maxLength:"20" doc:"Fixed price to shops, instead of the calculated one"`
}

type setRateInput struct {
	tenantInput
	ID   string `path:"id" format:"uuid"`
	Body newRate
}

type newRate struct {
	RateFields
	EffectiveFrom string `json:"effective_from,omitempty" format:"date" doc:"Today or later; today when left out"`
}

type rateHistoryInput struct {
	tenantInput
	ID string `path:"id" format:"uuid"`
}

type datedRate struct {
	RateFields
	EffectiveFrom string `json:"effective_from" format:"date"`
}

type rateHistoryOutput struct {
	Body struct {
		Rates []datedRate `json:"rates" nullable:"false"`
	}
}

type pricesInput struct {
	tenantInput
	Date string `query:"date" format:"date" doc:"Today when left out"`
}

type costBody struct {
	Cost    string `json:"cost" doc:"Paid by the distributor, per piece"`
	CostVAT string `json:"cost_vat" doc:"VAT contained in the cost"`
	Margin  string `json:"margin"`
}

type priceBody struct {
	ProductID     uuid.UUID `json:"product_id"`
	Name          string    `json:"name"`
	PackName      string    `json:"pack_name"`
	PackSize      int       `json:"pack_size"`
	ShopPrice     string    `json:"shop_price" doc:"Paid by shops, per piece"`
	BuyQty        int       `json:"buy_qty"`
	FreeQty       int       `json:"free_qty"`
	EffectiveFrom string    `json:"effective_from" format:"date"`
	Costs         *costBody `json:"costs,omitempty" doc:"Only for those allowed to see costs"`
}

type pricesOutput struct {
	Body struct {
		Prices []priceBody `json:"prices" nullable:"false"`
	}
}

func parseDate(text string) (time.Time, error) {
	if text == "" {
		return time.Time{}, nil
	}
	date, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return time.Time{}, huma.Error422UnprocessableEntity("not a date: " + text)
	}
	return date, nil
}

func registerPricing(g guard, svc *pricing.Service) {
	fail := func(ctx context.Context, err error) error {
		switch {
		case errors.Is(err, pricing.ErrNoProduct):
			return huma.Error404NotFound(err.Error())
		case errors.Is(err, pricing.ErrInvalid), errors.Is(err, settings.ErrPastDate):
			return huma.Error422UnprocessableEntity(err.Error())
		default:
			g.log.ErrorContext(ctx, "pricing", "error", err.Error())
			return huma.Error500InternalServerError("something went wrong")
		}
	}

	huma.Register(g.api, g.operation("list-prices", http.MethodGet, "/prices", "What each product costs on a day", access.PricesRead),
		func(ctx context.Context, in *pricesInput) (*pricesOutput, error) {
			day, err := parseDate(in.Date)
			if err != nil {
				return nil, err
			}
			actor := actorFrom(ctx)
			lines, err := svc.On(ctx, actor.TenantID, day)
			if err != nil {
				return nil, fail(ctx, err)
			}
			out := &pricesOutput{}
			out.Body.Prices = make([]priceBody, len(lines))
			for i, l := range lines {
				body := priceBody{
					ProductID: l.Product.ID, Name: l.Product.Name, PackName: l.Product.PackName, PackSize: l.Product.PackSize,
					ShopPrice: l.Price.Sale, BuyQty: l.Rate.Buy, FreeQty: l.Rate.Free,
					EffectiveFrom: l.Rate.EffectiveFrom.Format(time.DateOnly),
				}
				if actor.Can(access.CostsRead) {
					body.Costs = &costBody{Cost: l.Price.Cost, CostVAT: l.Price.CostVAT, Margin: l.Price.Margin}
				}
				out.Body.Prices[i] = body
			}
			return out, nil
		})

	set := g.operation("set-product-rate", http.MethodPost, "/products/{id}/rates", "Record a company rate", access.PricesWrite)
	set.DefaultStatus = http.StatusNoContent
	huma.Register(g.api, set, func(ctx context.Context, in *setRateInput) (*struct{}, error) {
		from, err := parseDate(in.Body.EffectiveFrom)
		if err != nil {
			return nil, err
		}
		cashOff := in.Body.CashOff
		if cashOff == "" {
			cashOff = "0"
		}
		actor := actorFrom(ctx)
		err = svc.Set(ctx, actor.TenantID, actor.UserID, pricing.Dated{
			ProductID: optionalID(in.ID), EffectiveFrom: from,
			Rate: pricing.Rate{
				Amount: in.Body.Amount, Per: pricing.Unit(in.Body.Per), CashOff: cashOff,
				Buy: in.Body.BuyQty, Free: in.Body.FreeQty, ShopPrice: in.Body.ShopPrice,
			},
		})
		if err != nil {
			return nil, fail(ctx, err)
		}
		return nil, nil //nolint:nilnil // 204 has no body
	})

	// A company's rate reveals the cost, so history needs that right.
	huma.Register(g.api, g.operation("list-product-rates", http.MethodGet, "/products/{id}/rates",
		"Past and scheduled rates of a product", access.CostsRead),
		func(ctx context.Context, in *rateHistoryInput) (*rateHistoryOutput, error) {
			rates, err := svc.History(ctx, actorFrom(ctx).TenantID, optionalID(in.ID))
			if err != nil {
				return nil, fail(ctx, err)
			}
			out := &rateHistoryOutput{}
			out.Body.Rates = make([]datedRate, len(rates))
			for i, r := range rates {
				out.Body.Rates[i] = datedRate{
					EffectiveFrom: r.EffectiveFrom.Format(time.DateOnly),
					RateFields: RateFields{
						Amount: r.Amount, Per: string(r.Per), CashOff: r.CashOff,
						BuyQty: r.Buy, FreeQty: r.Free, ShopPrice: r.ShopPrice,
					},
				}
			}
			return out, nil
		})
}
