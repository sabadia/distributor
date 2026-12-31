// Package pricing turns a company's rate for a product into what a shop pays
// and what the distributor pays, both per piece. Arithmetic is exact; only the
// results are rounded, half away from zero.
package pricing

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
)

// ErrInvalid is returned for a rate that cannot be priced.
var ErrInvalid = errors.New("invalid rate")

// Method is how a company's prices work.
type Method string

// Methods.
const (
	// TradePrice and CommissionOff: the rate is the shop's price before free
	// goods and cash off; the distributor pays it less a commission.
	TradePrice    Method = "trade_price"
	CommissionOff Method = "commission_off"
	// Markup: the rate is the company's list price with VAT; shops pay it plus a
	// markup, the distributor pays it less a discount, plus collected tax.
	Markup Method = "markup"
)

// Unit is what a rate is quoted for.
type Unit string

// Units.
const (
	Piece Unit = "piece"
	Pack  Unit = "pack"
)

// Rate is a company's price for one product, as decimal text.
type Rate struct {
	Amount string
	Per    Unit
	// CashOff is taken off each piece.
	CashOff string
	// Buy pieces and get Free more; Free is zero for no scheme.
	Buy, Free int
	// ShopPrice, when set, is what shops pay, whatever the method would give.
	ShopPrice string
}

// Terms are the settings that apply to the product on the day.
type Terms struct {
	Method            Method
	PackSize          int
	CompanyDiscount   string
	Markup            string
	Commission        string
	VAT               string
	CollectedTax      string
	SalePriceDecimals int
}

// Price is the result, per piece, as decimal text.
type Price struct {
	Sale string
	Cost string
	// CostVAT is the VAT contained in Cost.
	CostVAT string
	Margin  string
}

// CostDecimals is the precision of costs.
const CostDecimals = 4

var amount = regexp.MustCompile(`^(0|[1-9][0-9]{0,9})(\.[0-9]{1,6})?$`)

func number(field, text string) (*big.Rat, error) {
	if !amount.MatchString(text) {
		return nil, fmt.Errorf("%w: %s must be a number", ErrInvalid, field)
	}
	n, _ := new(big.Rat).SetString(text)
	return n, nil
}

// Check reports whether a rate is well formed.
func (r Rate) Check() error {
	rate, err := number("rate", r.Amount)
	if err != nil {
		return err
	}
	if _, err := number("cash off", r.CashOff); err != nil {
		return err
	}
	if r.ShopPrice != "" {
		if _, err := number("shop price", r.ShopPrice); err != nil {
			return err
		}
	}
	switch {
	case rate.Sign() == 0:
		return fmt.Errorf("%w: rate must be above zero", ErrInvalid)
	case r.Per != Piece && r.Per != Pack:
		return fmt.Errorf("%w: a rate is per piece or per pack", ErrInvalid)
	case r.Free < 0 || r.Buy < 0 || (r.Free > 0 && r.Buy == 0):
		return fmt.Errorf("%w: free goods need a quantity to buy", ErrInvalid)
	}
	return nil
}

func mul(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }
func add(a, b *big.Rat) *big.Rat { return new(big.Rat).Add(a, b) }
func sub(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }
func div(a, b *big.Rat) *big.Rat { return new(big.Rat).Quo(a, b) }

// Calculate prices one piece.
func Calculate(r Rate, t Terms) (Price, error) {
	if err := r.Check(); err != nil {
		return Price{}, err
	}
	if t.PackSize < 1 {
		return Price{}, fmt.Errorf("%w: pack size must be at least 1", ErrInvalid)
	}
	percents := map[string]string{
		"company discount": t.CompanyDiscount, "markup": t.Markup, "commission": t.Commission,
		"VAT": t.VAT, "collected tax": t.CollectedTax,
	}
	share := map[string]*big.Rat{}
	for name, text := range percents {
		n, err := number(name, text)
		if err != nil {
			return Price{}, err
		}
		share[name] = div(n, big.NewRat(100, 1))
	}
	one := big.NewRat(1, 1)
	piece, _ := number("rate", r.Amount)
	if r.Per == Pack {
		piece = div(piece, big.NewRat(int64(t.PackSize), 1))
	}
	cashOff, _ := number("cash off", r.CashOff)
	if r.Free > 0 {
		piece = mul(piece, big.NewRat(int64(r.Buy), int64(r.Buy+r.Free)))
	}

	var sale, cost, beforeTax *big.Rat
	fixed := func(calculated *big.Rat) *big.Rat {
		if r.ShopPrice == "" {
			return calculated
		}
		n, _ := new(big.Rat).SetString(r.ShopPrice)
		return n
	}
	switch t.Method {
	case Markup:
		sale = fixed(sub(mul(piece, add(one, share["markup"])), cashOff))
		beforeTax = mul(piece, sub(one, share["company discount"]))
		cost = mul(beforeTax, add(one, share["collected tax"]))
	case TradePrice, CommissionOff:
		trade := sub(piece, cashOff)
		sale = fixed(trade)
		// The distributor's price follows the company's, not the shop price.
		beforeTax = mul(trade, sub(one, share["commission"]))
		cost = beforeTax
	default:
		return Price{}, fmt.Errorf("%w: unknown pricing method %q", ErrInvalid, t.Method)
	}
	if sale.Sign() < 0 || beforeTax.Sign() < 0 {
		return Price{}, fmt.Errorf("%w: cash off is more than the price", ErrInvalid)
	}
	// The margin is worked from the price the shop is actually charged.
	saleText := sale.FloatString(t.SalePriceDecimals)
	charged, _ := new(big.Rat).SetString(saleText)
	vat := div(mul(beforeTax, share["VAT"]), add(one, share["VAT"]))
	return Price{
		Sale:    saleText,
		Cost:    cost.FloatString(CostDecimals),
		CostVAT: vat.FloatString(CostDecimals),
		Margin:  sub(charged, cost).FloatString(CostDecimals),
	}, nil
}
