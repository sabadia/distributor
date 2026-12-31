package pricing

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/sabadia/distributor/api/internal/catalog"
	"github.com/sabadia/distributor/api/internal/settings"
)

// ErrNoProduct means the tenant has no such product.
var ErrNoProduct = errors.New("there is no such product")

// Dated is a rate and the day it starts.
type Dated struct {
	ProductID     uuid.UUID
	EffectiveFrom time.Time
	Rate
}

// Store keeps rates. It never updates or removes one.
type Store interface {
	// Rates returns a tenant's rates in the order they were entered.
	Rates(ctx context.Context, tenantID uuid.UUID) ([]Dated, error)
	Append(ctx context.Context, tenantID, userID uuid.UUID, rate Dated) error
}

// Products lists what can be priced.
type Products interface {
	Products(ctx context.Context, tenantID uuid.UUID) ([]catalog.Product, error)
}

// Line is one product's price on a day.
type Line struct {
	Product catalog.Product
	Rate    Dated
	Price   Price
}

// Service prices a tenant's products.
type Service struct {
	store    Store
	products Products
	settings *settings.Service
}

// NewService returns a service.
func NewService(store Store, products Products, rules *settings.Service) *Service {
	return &Service{store: store, products: products, settings: rules}
}

// inForce picks the rate for a product on a day: the latest date, then the latest entry.
func inForce(rates []Dated, productID uuid.UUID, day time.Time) (Dated, bool) {
	var found Dated
	ok := false
	for _, r := range rates {
		if r.ProductID == productID && !r.EffectiveFrom.After(day) && (!ok || !r.EffectiveFrom.Before(found.EffectiveFrom)) {
			found, ok = r, true
		}
	}
	return found, ok
}

func termsFor(book settings.Book, p catalog.Product, day time.Time) Terms {
	value := func(key string) string {
		return book.Value(key, day,
			settings.Scope{Level: settings.Product, ID: p.ID},
			settings.Scope{Level: settings.Company, ID: p.CompanyID},
			settings.Scope{Level: settings.Tenant})
	}
	decimals, _ := strconv.Atoi(value("pricing.shop_price_decimals"))
	return Terms{
		Method: Method(value("pricing.method")), PackSize: p.PackSize,
		CompanyDiscount: value("pricing.company_discount_percent"), Markup: value("pricing.markup_percent"),
		Commission: value("pricing.commission_percent"), VAT: value("pricing.vat_percent"),
		CollectedTax: value("pricing.collected_tax_percent"), SalePriceDecimals: decimals,
	}
}

// On prices every active product on day; a zero day means today. Products with
// no rate yet, or whose rate cannot be priced under the day's rules, are left out.
func (s *Service) On(ctx context.Context, tenantID uuid.UUID, day time.Time) ([]Line, error) {
	book, err := s.settings.Book(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if day.IsZero() {
		day = book.Today
	}
	products, err := s.products.Products(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	rates, err := s.store.Rates(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	lines := []Line{}
	for _, p := range products {
		rate, ok := inForce(rates, p.ID, day)
		if !ok || !p.Active {
			continue
		}
		price, err := Calculate(rate.Rate, termsFor(book, p, day))
		if errors.Is(err, ErrInvalid) {
			continue
		}
		if err != nil {
			return nil, err
		}
		lines = append(lines, Line{Product: p, Rate: rate, Price: price})
	}
	return lines, nil
}

func (s *Service) product(ctx context.Context, tenantID, id uuid.UUID) (catalog.Product, error) {
	products, err := s.products.Products(ctx, tenantID)
	if err != nil {
		return catalog.Product{}, err
	}
	i := slices.IndexFunc(products, func(p catalog.Product) bool { return p.ID == id })
	if i < 0 {
		return catalog.Product{}, ErrNoProduct
	}
	return products[i], nil
}

// History returns every rate entered for a product, oldest first.
func (s *Service) History(ctx context.Context, tenantID, productID uuid.UUID) ([]Dated, error) {
	if _, err := s.product(ctx, tenantID, productID); err != nil {
		return nil, err
	}
	rates, err := s.store.Rates(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(rates, func(r Dated) bool { return r.ProductID != productID }), nil
}

// Set records a product's rate from a day, today or later.
func (s *Service) Set(ctx context.Context, tenantID, userID uuid.UUID, rate Dated) error {
	p, err := s.product(ctx, tenantID, rate.ProductID)
	if err != nil {
		return err
	}
	book, err := s.settings.Book(ctx, tenantID)
	if err != nil {
		return err
	}
	if rate.EffectiveFrom.IsZero() {
		rate.EffectiveFrom = book.Today
	}
	if rate.EffectiveFrom.Before(book.Today) {
		return settings.ErrPastDate
	}
	// Refuse now what could not be priced under the rules of that day.
	if _, err := Calculate(rate.Rate, termsFor(book, p, rate.EffectiveFrom)); err != nil {
		return err
	}
	return s.store.Append(ctx, tenantID, userID, rate)
}
