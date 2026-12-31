package books

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
)

// Calendar says which day it is for a tenant.
type Calendar interface {
	TodayFor(ctx context.Context, tenantID uuid.UUID) (time.Time, error)
}

// Service posts documents.
type Service struct {
	Store
	calendar Calendar
}

// NewService returns a service.
func NewService(store Store, calendar Calendar) *Service {
	return &Service{Store: store, calendar: calendar}
}

// By says who posts, for which tenant.
type By struct{ TenantID, UserID uuid.UUID }

// post dates the entry, builds it and refuses one that would leave stock below zero.
func (s *Service) post(ctx context.Context, by By, date time.Time, build func(State, time.Time) (Entry, error)) (uuid.UUID, error) {
	today, err := s.calendar.TodayFor(ctx, by.TenantID)
	if err != nil {
		return uuid.Nil, err
	}
	if date.IsZero() {
		date = today
	}
	if date.After(today) {
		return uuid.Nil, fmt.Errorf("%w: the date is in the future", ErrInvalid)
	}
	return s.Post(ctx, by.TenantID, by.UserID, func(state State) (Entry, error) {
		entry, err := build(state, date)
		if err != nil {
			return Entry{}, err
		}
		type place struct {
			product, godown uuid.UUID
			bucket          Bucket
		}
		change := map[place]int{}
		for _, m := range entry.Movements {
			change[place{m.ProductID, m.GodownID, m.Bucket}] += m.Quantity
		}
		for p, delta := range change {
			if delta >= 0 {
				continue
			}
			held, err := state.OnHand(ctx, p.product, p.godown, p.bucket)
			if err != nil {
				return Entry{}, err
			}
			if held+delta < 0 {
				return Entry{}, ErrShort
			}
		}
		entry.Date = date
		return entry, nil
	})
}

// averages prices pieces leaving stock at the product's weighted average cost.
type averages struct {
	state State
	left  map[uuid.UUID]*held
}

type held struct {
	quantity int
	cost     *big.Rat
}

// take returns the cost of quantity pieces; taking the last ones takes all the cost.
func (a *averages) take(ctx context.Context, product uuid.UUID, quantity int) (*big.Rat, error) {
	h := a.left[product]
	if h == nil {
		total, cost, err := a.state.ProductTotal(ctx, product)
		if err != nil {
			return nil, err
		}
		n, ok := new(big.Rat).SetString(cost)
		if !ok {
			return nil, fmt.Errorf("stored cost %q", cost)
		}
		h = &held{quantity: total, cost: n}
		a.left[product] = h
	}
	if h.quantity <= 0 {
		return new(big.Rat), nil
	}
	cost := h.cost
	if quantity < h.quantity {
		cost = round(new(big.Rat).Mul(h.cost, big.NewRat(int64(quantity), int64(h.quantity))))
	}
	h.quantity, h.cost = h.quantity-quantity, sub(h.cost, cost)
	return cost, nil
}

func newAverages(state State) *averages { return &averages{state: state, left: map[uuid.UUID]*held{}} }

func ofCompany(ctx context.Context, state State, product, company uuid.UUID) error {
	owner, err := state.ProductCompany(ctx, product)
	if err != nil {
		return err
	}
	if owner != company {
		return fmt.Errorf("%w: a product does not belong to this company", ErrInvalid)
	}
	return nil
}

// PurchaseLine is one product received. Quantity is what is billed, Free comes
// on top, and Damaged of the two arrived unfit to sell.
type PurchaseLine struct {
	ProductID uuid.UUID
	Quantity  int
	Free      int
	Damaged   int
	// UnitCost is per billed piece.
	UnitCost string
}

// PurchaseDoc is goods received against a company invoice.
type PurchaseDoc struct {
	Date      time.Time
	CompanyID uuid.UUID
	GodownID  uuid.UUID
	Reference string
	// InvoiceTotal is what the company billed. Its difference from the lines is recorded as rounding.
	InvoiceTotal string
	Lines        []PurchaseLine
}

// Receive posts a purchase.
func (s *Service) Receive(ctx context.Context, by By, d PurchaseDoc) (uuid.UUID, error) {
	total, err := amount("invoice total", d.InvoiceTotal)
	if err != nil {
		return uuid.Nil, err
	}
	if d.Reference = clean(d.Reference); d.Reference == "" || len(d.Lines) == 0 {
		return uuid.Nil, fmt.Errorf("%w: an invoice number and at least one line are needed", ErrInvalid)
	}
	return s.post(ctx, by, d.Date, func(state State, _ time.Time) (Entry, error) {
		used, err := state.ReferenceUsed(ctx, Purchase, d.CompanyID, d.Reference)
		if err != nil {
			return Entry{}, err
		}
		if used {
			return Entry{}, ErrDuplicate
		}
		entry := Entry{Kind: Purchase, CompanyID: d.CompanyID, Reference: d.Reference}
		goods := new(big.Rat)
		for _, l := range d.Lines {
			pieces := l.Quantity + l.Free
			if l.Quantity < 0 || l.Free < 0 || l.Damaged < 0 || pieces < 1 || l.Damaged > pieces {
				return Entry{}, fmt.Errorf("%w: check the quantities of each line", ErrInvalid)
			}
			unit, err := amount("unit cost", l.UnitCost)
			if err != nil {
				return Entry{}, err
			}
			if err := ofCompany(ctx, state, l.ProductID, d.CompanyID); err != nil {
				return Entry{}, err
			}
			value := round(new(big.Rat).Mul(unit, big.NewRat(int64(l.Quantity), 1)))
			goods = add(goods, value)
			spoiled := round(new(big.Rat).Mul(value, big.NewRat(int64(l.Damaged), int64(pieces))))
			for _, part := range []struct {
				bucket   Bucket
				quantity int
				cost     *big.Rat
			}{{Saleable, pieces - l.Damaged, sub(value, spoiled)}, {Damaged, l.Damaged, spoiled}} {
				if part.quantity > 0 {
					entry.Movements = append(entry.Movements,
						Movement{l.ProductID, d.GodownID, part.bucket, part.quantity, text(part.cost)})
				}
			}
		}
		entry.Lines = lines(d.CompanyID, side{Inventory, goods}, side{CompanyPayable, neg(total)}, side{PurchaseRounding, sub(total, goods)})
		return entry, nil
	})
}

// PaymentDoc is money sent to a company.
type PaymentDoc struct {
	Date      time.Time
	CompanyID uuid.UUID
	// From is the cash or bank account.
	From      string
	Amount    string
	Reference string
}

// Pay posts a payment.
func (s *Service) Pay(ctx context.Context, by By, d PaymentDoc) (uuid.UUID, error) {
	paid, err := amount("amount", d.Amount)
	if err != nil {
		return uuid.Nil, err
	}
	if paid.Sign() == 0 || (d.From != Cash && d.From != Bank) {
		return uuid.Nil, fmt.Errorf("%w: give an amount above zero, from cash or bank", ErrInvalid)
	}
	return s.post(ctx, by, d.Date, func(State, time.Time) (Entry, error) {
		return Entry{
			Kind: Payment, CompanyID: d.CompanyID, Reference: clean(d.Reference),
			Lines: lines(d.CompanyID, side{CompanyPayable, paid}, side{d.From, neg(paid)}),
		}, nil
	})
}

// ReturnLine is pieces sent back.
type ReturnLine struct {
	ProductID uuid.UUID
	Bucket    Bucket
	Quantity  int
}

// ReturnDoc is goods sent back to a company for a credit.
type ReturnDoc struct {
	Date      time.Time
	CompanyID uuid.UUID
	GodownID  uuid.UUID
	Reference string
	// Credit is what the company takes off the account.
	Credit string
	Lines  []ReturnLine
}

// SendBack posts a purchase return.
func (s *Service) SendBack(ctx context.Context, by By, d ReturnDoc) (uuid.UUID, error) {
	credit, err := amount("credit", d.Credit)
	if err != nil {
		return uuid.Nil, err
	}
	if len(d.Lines) == 0 {
		return uuid.Nil, fmt.Errorf("%w: at least one line is needed", ErrInvalid)
	}
	return s.post(ctx, by, d.Date, func(state State, _ time.Time) (Entry, error) {
		entry := Entry{Kind: Return, CompanyID: d.CompanyID, Reference: clean(d.Reference)}
		avg, goods := newAverages(state), new(big.Rat)
		for _, l := range d.Lines {
			if l.Quantity < 1 || (l.Bucket != Saleable && l.Bucket != Damaged) {
				return Entry{}, fmt.Errorf("%w: check the quantities of each line", ErrInvalid)
			}
			if err := ofCompany(ctx, state, l.ProductID, d.CompanyID); err != nil {
				return Entry{}, err
			}
			cost, err := avg.take(ctx, l.ProductID, l.Quantity)
			if err != nil {
				return Entry{}, err
			}
			goods = add(goods, cost)
			entry.Movements = append(entry.Movements, Movement{l.ProductID, d.GodownID, l.Bucket, -l.Quantity, text(neg(cost))})
		}
		entry.Lines = lines(d.CompanyID, side{Inventory, neg(goods)}, side{CompanyPayable, credit}, side{ReturnDifference, sub(goods, credit)})
		return entry, nil
	})
}

// AdjustDoc corrects a count, or writes stock off.
type AdjustDoc struct {
	Date      time.Time
	ProductID uuid.UUID
	GodownID  uuid.UUID
	Bucket    Bucket
	// Change is positive for pieces found and negative for pieces lost.
	Change int
	Reason string
}

// Adjust posts a stock adjustment.
func (s *Service) Adjust(ctx context.Context, by By, d AdjustDoc) (uuid.UUID, error) {
	if d.Change == 0 || clean(d.Reason) == "" || (d.Bucket != Saleable && d.Bucket != Damaged) {
		return uuid.Nil, fmt.Errorf("%w: give a change and a reason", ErrInvalid)
	}
	return s.post(ctx, by, d.Date, func(state State, _ time.Time) (Entry, error) {
		var value *big.Rat
		if d.Change < 0 {
			cost, err := newAverages(state).take(ctx, d.ProductID, -d.Change)
			if err != nil {
				return Entry{}, err
			}
			value = neg(cost)
		} else {
			total, cost, err := state.ProductTotal(ctx, d.ProductID)
			if err != nil {
				return Entry{}, err
			}
			value = new(big.Rat)
			if n, ok := new(big.Rat).SetString(cost); ok && total > 0 {
				value = round(n.Mul(n, big.NewRat(int64(d.Change), int64(total))))
			}
		}
		return Entry{
			Kind: Adjustment, Memo: clean(d.Reason),
			Movements: []Movement{{d.ProductID, d.GodownID, d.Bucket, d.Change, text(value)}},
			Lines:     lines(uuid.Nil, side{Inventory, value}, side{StockLoss, neg(value)}),
		}, nil
	})
}

// MoveDoc moves pieces between godowns or conditions.
type MoveDoc struct {
	Date       time.Time
	ProductID  uuid.UUID
	FromGodown uuid.UUID
	FromBucket Bucket
	ToGodown   uuid.UUID
	ToBucket   Bucket
	Quantity   int
	Reason     string
}

// Shift posts a stock move. It changes no account.
func (s *Service) Shift(ctx context.Context, by By, d MoveDoc) (uuid.UUID, error) {
	valid := func(b Bucket) bool { return b == Saleable || b == Damaged }
	if d.Quantity < 1 || !valid(d.FromBucket) || !valid(d.ToBucket) ||
		(d.FromGodown == d.ToGodown && d.FromBucket == d.ToBucket) {
		return uuid.Nil, fmt.Errorf("%w: give a quantity and two different places", ErrInvalid)
	}
	return s.post(ctx, by, d.Date, func(state State, _ time.Time) (Entry, error) {
		cost, err := newAverages(state).take(ctx, d.ProductID, d.Quantity)
		if err != nil {
			return Entry{}, err
		}
		return Entry{Kind: Move, Memo: clean(d.Reason), Movements: []Movement{
			{d.ProductID, d.FromGodown, d.FromBucket, -d.Quantity, text(neg(cost))},
			{d.ProductID, d.ToGodown, d.ToBucket, d.Quantity, text(cost)},
		}}, nil
	})
}

// Reverse undoes a document with an opposite entry.
func (s *Service) Reverse(ctx context.Context, by By, id uuid.UUID, date time.Time, reason string) (uuid.UUID, error) {
	if clean(reason) == "" {
		return uuid.Nil, fmt.Errorf("%w: give a reason", ErrInvalid)
	}
	return s.post(ctx, by, date, func(state State, date time.Time) (Entry, error) {
		old, err := state.Entry(ctx, id)
		if err != nil {
			return Entry{}, err
		}
		if old.Reversed || old.Kind == Reversal {
			return Entry{}, ErrReversed
		}
		if date.Before(old.Date) {
			return Entry{}, fmt.Errorf("%w: a reversal cannot be dated before the document", ErrInvalid)
		}
		entry := Entry{Kind: Reversal, CompanyID: old.CompanyID, Reference: old.Reference, Memo: clean(reason), Reverses: id}
		for _, l := range old.Lines {
			n, _ := new(big.Rat).SetString(l.Amount)
			l.Amount = text(neg(n))
			entry.Lines = append(entry.Lines, l)
		}
		for _, m := range old.Movements {
			n, _ := new(big.Rat).SetString(m.Cost)
			m.Quantity, m.Cost = -m.Quantity, text(neg(n))
			entry.Movements = append(entry.Movements, m)
		}
		return entry, nil
	})
}

// Statement is a company's account with the balance after each entry.
func (s *Service) Statement(ctx context.Context, tenantID, companyID uuid.UUID) ([]StatementLine, error) {
	items, err := s.CompanyChanges(ctx, tenantID, companyID)
	if err != nil {
		return nil, err
	}
	balance := new(big.Rat)
	for i := range items {
		n, ok := new(big.Rat).SetString(items[i].Change)
		if !ok {
			return nil, fmt.Errorf("stored amount %q", items[i].Change)
		}
		balance = add(balance, n)
		items[i].Change, items[i].Balance = text(n), text(balance)
	}
	return items, nil
}
