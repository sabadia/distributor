package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sabadia/distributor/api/internal/access"
	"github.com/sabadia/distributor/api/internal/books"
	"github.com/sabadia/distributor/api/internal/catalog"
)

// PurchaseLineFields is one product received.
type PurchaseLineFields struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int       `json:"quantity" minimum:"0" maximum:"10000000" doc:"Pieces billed"`
	Free      int       `json:"free,omitempty" minimum:"0" maximum:"10000000" doc:"Pieces on top, not billed"`
	Damaged   int       `json:"damaged,omitempty" minimum:"0" maximum:"10000000" doc:"Of those received, unfit to sell"`
	UnitCost  string    `json:"unit_cost" maxLength:"20" doc:"Per billed piece"`
}

type purchaseFields struct {
	Date         string               `json:"date,omitempty" format:"date" doc:"Today when left out"`
	CompanyID    uuid.UUID            `json:"company_id"`
	GodownID     uuid.UUID            `json:"godown_id"`
	Reference    string               `json:"reference" minLength:"1" maxLength:"60" doc:"Invoice number"`
	InvoiceTotal string               `json:"invoice_total" maxLength:"20"`
	Lines        []PurchaseLineFields `json:"lines" minItems:"1" maxItems:"500" nullable:"false"`
}

type paymentFields struct {
	Date      string    `json:"date,omitempty" format:"date"`
	CompanyID uuid.UUID `json:"company_id"`
	From      string    `json:"from" enum:"cash,bank"`
	Amount    string    `json:"amount" maxLength:"20"`
	Reference string    `json:"reference,omitempty" maxLength:"60"`
}

// ReturnLineFields is pieces sent back.
type ReturnLineFields struct {
	ProductID uuid.UUID `json:"product_id"`
	Bucket    string    `json:"bucket" enum:"saleable,damaged"`
	Quantity  int       `json:"quantity" minimum:"1" maximum:"10000000"`
}

type returnFields struct {
	Date      string             `json:"date,omitempty" format:"date"`
	CompanyID uuid.UUID          `json:"company_id"`
	GodownID  uuid.UUID          `json:"godown_id"`
	Reference string             `json:"reference,omitempty" maxLength:"60"`
	Credit    string             `json:"credit" maxLength:"20" doc:"Taken off the company account"`
	Lines     []ReturnLineFields `json:"lines" minItems:"1" maxItems:"500" nullable:"false"`
}

type adjustFields struct {
	Date      string    `json:"date,omitempty" format:"date"`
	ProductID uuid.UUID `json:"product_id"`
	GodownID  uuid.UUID `json:"godown_id"`
	Bucket    string    `json:"bucket" enum:"saleable,damaged"`
	Change    int       `json:"change" minimum:"-10000000" maximum:"10000000" doc:"Negative for pieces lost"`
	Reason    string    `json:"reason" minLength:"1" maxLength:"200"`
}

type moveFields struct {
	Date       string    `json:"date,omitempty" format:"date"`
	ProductID  uuid.UUID `json:"product_id"`
	FromGodown uuid.UUID `json:"from_godown_id"`
	FromBucket string    `json:"from_bucket" enum:"saleable,damaged"`
	ToGodown   uuid.UUID `json:"to_godown_id"`
	ToBucket   string    `json:"to_bucket" enum:"saleable,damaged"`
	Quantity   int       `json:"quantity" minimum:"1" maximum:"10000000"`
	Reason     string    `json:"reason,omitempty" maxLength:"200"`
}

type purchaseInput struct {
	TenantInput
	Body purchaseFields
}

type paymentInput struct {
	TenantInput
	Body paymentFields
}

type returnInput struct {
	TenantInput
	Body returnFields
}

type adjustInput struct {
	TenantInput
	Body adjustFields
}

type moveInput struct {
	TenantInput
	Body moveFields
}

type reverseInput struct {
	TenantInput
	ID   string `path:"id" format:"uuid"`
	Body struct {
		Date   string `json:"date,omitempty" format:"date"`
		Reason string `json:"reason" minLength:"1" maxLength:"200"`
	}
}

type holdingBody struct {
	ProductID uuid.UUID `json:"product_id"`
	GodownID  uuid.UUID `json:"godown_id"`
	Bucket    string    `json:"bucket"`
	Quantity  int       `json:"quantity"`
	Value     string    `json:"value,omitempty" doc:"Only for those allowed to see costs"`
}

type documentBody struct {
	ID        uuid.UUID `json:"id"`
	Date      string    `json:"date" format:"date"`
	Kind      string    `json:"kind"`
	CompanyID string    `json:"company_id,omitempty"`
	Reference string    `json:"reference"`
	Memo      string    `json:"memo"`
	Reversed  bool      `json:"reversed"`
}

type statementBody struct {
	DocumentID uuid.UUID `json:"document_id"`
	Date       string    `json:"date" format:"date"`
	Kind       string    `json:"kind"`
	Reference  string    `json:"reference"`
	Change     string    `json:"change" doc:"Added to what is owed"`
	Balance    string    `json:"balance" doc:"Owed afterwards; negative is paid ahead"`
}

type statementInput struct {
	TenantInput
	ID string `path:"id" format:"uuid"`
}

func registerBooks(g guard, svc *books.Service) {
	fail := func(ctx context.Context, err error) error {
		switch {
		case errors.Is(err, books.ErrNotFound):
			return huma.Error404NotFound(err.Error())
		case errors.Is(err, books.ErrShort), errors.Is(err, books.ErrDuplicate), errors.Is(err, books.ErrReversed):
			return huma.Error409Conflict(err.Error())
		case errors.Is(err, books.ErrInvalid), errors.Is(err, catalog.ErrReference):
			return huma.Error422UnprocessableEntity(err.Error())
		default:
			g.log.ErrorContext(ctx, "books", "error", err.Error())
			return huma.Error500InternalServerError("something went wrong")
		}
	}
	by := func(ctx context.Context) books.By {
		a := actorFrom(ctx)
		return books.By{TenantID: a.TenantID, UserID: a.UserID}
	}
	posted := func(ctx context.Context, id uuid.UUID, err error) (*idOutput, error) {
		if err != nil {
			return nil, fail(ctx, err)
		}
		out := &idOutput{}
		out.Body.ID = id
		return out, nil
	}
	create := func(id, path, summary string, p access.Permission) huma.Operation {
		op := g.operation(id, http.MethodPost, path, summary, p)
		op.DefaultStatus = http.StatusCreated
		op.Errors = append(op.Errors, http.StatusConflict)
		return op
	}

	huma.Register(g.api, create("create-purchase", "/purchases", "Receive goods against an invoice", access.PurchasesWrite),
		func(ctx context.Context, in *purchaseInput) (*idOutput, error) {
			date, err := parseDate(in.Body.Date)
			if err != nil {
				return nil, err
			}
			lines, _ := convert(in.Body.Lines, nil, func(l PurchaseLineFields) books.PurchaseLine { return books.PurchaseLine(l) })
			id, err := svc.Receive(ctx, by(ctx), books.PurchaseDoc{
				Date: date, CompanyID: in.Body.CompanyID, GodownID: in.Body.GodownID,
				Reference: in.Body.Reference, InvoiceTotal: in.Body.InvoiceTotal, Lines: lines,
			})
			return posted(ctx, id, err)
		})

	huma.Register(g.api, create("create-payment", "/payments", "Send money to a company", access.PaymentsWrite),
		func(ctx context.Context, in *paymentInput) (*idOutput, error) {
			date, err := parseDate(in.Body.Date)
			if err != nil {
				return nil, err
			}
			id, err := svc.Pay(ctx, by(ctx), books.PaymentDoc{
				Date: date, CompanyID: in.Body.CompanyID, From: in.Body.From, Amount: in.Body.Amount, Reference: in.Body.Reference,
			})
			return posted(ctx, id, err)
		})

	huma.Register(g.api, create("create-purchase-return", "/purchase-returns", "Send goods back for a credit", access.PurchasesWrite),
		func(ctx context.Context, in *returnInput) (*idOutput, error) {
			date, err := parseDate(in.Body.Date)
			if err != nil {
				return nil, err
			}
			lines, _ := convert(in.Body.Lines, nil, func(l ReturnLineFields) books.ReturnLine {
				return books.ReturnLine{ProductID: l.ProductID, Bucket: books.Bucket(l.Bucket), Quantity: l.Quantity}
			})
			id, err := svc.SendBack(ctx, by(ctx), books.ReturnDoc{
				Date: date, CompanyID: in.Body.CompanyID, GodownID: in.Body.GodownID,
				Reference: in.Body.Reference, Credit: in.Body.Credit, Lines: lines,
			})
			return posted(ctx, id, err)
		})

	huma.Register(g.api, create("create-stock-adjustment", "/stock-adjustments", "Correct a count or write stock off", access.StockAdjust),
		func(ctx context.Context, in *adjustInput) (*idOutput, error) {
			date, err := parseDate(in.Body.Date)
			if err != nil {
				return nil, err
			}
			b := in.Body
			id, err := svc.Adjust(ctx, by(ctx), books.AdjustDoc{
				Date: date, ProductID: b.ProductID, GodownID: b.GodownID, Bucket: books.Bucket(b.Bucket), Change: b.Change, Reason: b.Reason,
			})
			return posted(ctx, id, err)
		})

	huma.Register(g.api, create("create-stock-move", "/stock-moves", "Move stock between godowns or conditions", access.StockMove),
		func(ctx context.Context, in *moveInput) (*idOutput, error) {
			date, err := parseDate(in.Body.Date)
			if err != nil {
				return nil, err
			}
			b := in.Body
			id, err := svc.Shift(ctx, by(ctx), books.MoveDoc{
				Date: date, ProductID: b.ProductID, FromGodown: b.FromGodown, FromBucket: books.Bucket(b.FromBucket),
				ToGodown: b.ToGodown, ToBucket: books.Bucket(b.ToBucket), Quantity: b.Quantity, Reason: b.Reason,
			})
			return posted(ctx, id, err)
		})

	huma.Register(g.api, create("reverse-document", "/documents/{id}/reverse", "Undo a document", access.LedgerReverse),
		func(ctx context.Context, in *reverseInput) (*idOutput, error) {
			date, err := parseDate(in.Body.Date)
			if err != nil {
				return nil, err
			}
			id, err := svc.Reverse(ctx, by(ctx), optionalID(in.ID), date, in.Body.Reason)
			return posted(ctx, id, err)
		})

	huma.Register(g.api, g.operation("list-documents", http.MethodGet, "/documents", "The newest 200 documents", access.LedgerRead),
		func(ctx context.Context, _ *TenantInput) (*listOutput[documentBody], error) {
			items, err := svc.Entries(ctx, actorFrom(ctx).TenantID, 200)
			if err != nil {
				return nil, fail(ctx, err)
			}
			out := &listOutput[documentBody]{}
			out.Body.Items, _ = convert(items, nil, func(e books.Entry) documentBody {
				return documentBody{
					ID: e.ID, Date: e.Date.Format(time.DateOnly), Kind: string(e.Kind), CompanyID: idText(e.CompanyID),
					Reference: e.Reference, Memo: e.Memo, Reversed: e.Reversed,
				}
			})
			return out, nil
		})

	huma.Register(g.api, g.operation("list-stock", http.MethodGet, "/stock", "Stock on hand", access.StockRead),
		func(ctx context.Context, _ *TenantInput) (*listOutput[holdingBody], error) {
			actor := actorFrom(ctx)
			items, err := svc.Stock(ctx, actor.TenantID)
			if err != nil {
				return nil, fail(ctx, err)
			}
			out := &listOutput[holdingBody]{}
			out.Body.Items, _ = convert(items, nil, func(h books.Holding) holdingBody {
				body := holdingBody{ProductID: h.ProductID, GodownID: h.GodownID, Bucket: string(h.Bucket), Quantity: h.Quantity}
				if actor.Can(access.CostsRead) {
					body.Value = h.Cost
				}
				return body
			})
			return out, nil
		})

	huma.Register(g.api, g.operation("company-statement", http.MethodGet, "/companies/{id}/statement", "A company's account", access.LedgerRead),
		func(ctx context.Context, in *statementInput) (*listOutput[statementBody], error) {
			items, err := svc.Statement(ctx, actorFrom(ctx).TenantID, optionalID(in.ID))
			if err != nil {
				return nil, fail(ctx, err)
			}
			out := &listOutput[statementBody]{}
			out.Body.Items, _ = convert(items, nil, func(l books.StatementLine) statementBody {
				return statementBody{
					DocumentID: l.EntryID, Date: l.Date.Format(time.DateOnly), Kind: string(l.Kind),
					Reference: l.Reference, Change: l.Change, Balance: l.Balance,
				}
			})
			return out, nil
		})
}
