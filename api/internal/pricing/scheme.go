package pricing

import (
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
)

// Funder is who bears the cost of an offer.
type Funder string

// Funders.
const (
	// ByCompany offers are claimed back from the company.
	ByCompany     Funder = "company"
	ByDistributor Funder = "distributor"
)

// Scheme is an offer on a product over a period: once an order reaches
// MinQuantity pieces, a lower price per piece or money off the line.
type Scheme struct {
	ID          uuid.UUID
	ProductID   uuid.UUID
	Name        string
	MinQuantity int
	// UnitPrice replaces the shop price per piece; empty to keep it.
	UnitPrice string
	// CashOff comes off the line once for every MinQuantity pieces, as with
	// scratch cards; empty for none.
	CashOff  string
	FundedBy Funder
	From, To time.Time
}

// Check reports whether a scheme is well formed.
func (s Scheme) Check() error {
	switch {
	case s.Name == "":
		return fmt.Errorf("%w: an offer needs a name", ErrInvalid)
	case s.MinQuantity < 1:
		return fmt.Errorf("%w: the quantity must be at least 1", ErrInvalid)
	case (s.UnitPrice == "") == (s.CashOff == ""):
		return fmt.Errorf("%w: an offer gives either a price or cash off", ErrInvalid)
	case s.FundedBy != ByCompany && s.FundedBy != ByDistributor:
		return fmt.Errorf("%w: say who pays for the offer", ErrInvalid)
	case s.To.Before(s.From):
		return fmt.Errorf("%w: the offer ends before it starts", ErrInvalid)
	}
	_, err := number("offer value", s.UnitPrice+s.CashOff)
	return err
}

// Applied is what one offer took off a line.
type Applied struct {
	Name     string
	Amount   string
	FundedBy Funder
}

// Quote prices a line of an order.
type Quote struct {
	Quantity int
	// Gross is quantity at the shop price; Net is what the shop pays.
	Gross, Net string
	Offers     []Applied
}

// ErrNoPrice means the product has no price on that day.
var ErrNoPrice = errors.New("this product has no price yet")

// MakeQuote applies the offers running on day. The cheapest price offer wins;
// of the cash offers, the one worth most. An offer never takes a line below zero.
func MakeQuote(shopPrice string, quantity int, offers []Scheme, day time.Time) (Quote, error) {
	if quantity < 1 {
		return Quote{}, fmt.Errorf("%w: the quantity must be at least 1", ErrInvalid)
	}
	price, err := number("shop price", shopPrice)
	if err != nil {
		return Quote{}, err
	}
	count := big.NewRat(int64(quantity), 1)
	gross := mul(price, count)

	best, off := price, new(big.Rat)
	var priced, cash Scheme
	for _, s := range offers {
		if quantity < s.MinQuantity || day.Before(s.From) || day.After(s.To) {
			continue
		}
		if s.UnitPrice != "" {
			if p, err := number("offer price", s.UnitPrice); err == nil && p.Cmp(best) < 0 {
				best, priced = p, s
			}
			continue
		}
		each, err := number("cash off", s.CashOff)
		if err != nil {
			continue
		}
		if total := mul(each, big.NewRat(int64(quantity/s.MinQuantity), 1)); total.Cmp(off) > 0 {
			off, cash = total, s
		}
	}

	q := Quote{Quantity: quantity, Gross: gross.FloatString(2), Offers: []Applied{}}
	net := mul(best, count)
	if saved := sub(gross, net); saved.Sign() > 0 {
		q.Offers = append(q.Offers, Applied{Name: priced.Name, Amount: saved.FloatString(2), FundedBy: priced.FundedBy})
	}
	if off.Cmp(net) > 0 {
		off = net
	}
	if off.Sign() > 0 {
		q.Offers = append(q.Offers, Applied{Name: cash.Name, Amount: off.FloatString(2), FundedBy: cash.FundedBy})
	}
	q.Net = sub(net, off).FloatString(2)
	return q, nil
}
