// Package catalog holds what a distributor sells: companies, their brands and
// product groups, and products. Nothing is deleted; it is made inactive.
package catalog

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

// Errors a caller can act on.
var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("that name or code is already used")
	ErrReference = errors.New("the company, brand or group does not exist or belongs to another company")
	ErrInvalid   = errors.New("invalid value")
)

// Company is a principal the distributor buys from.
type Company struct {
	ID     uuid.UUID
	Name   string
	Active bool
}

// Label names a brand or a product group of one company.
type Label struct {
	ID        uuid.UUID
	CompanyID uuid.UUID
	Name      string
	Active    bool
}

// LabelKind says which list a Label belongs to.
type LabelKind int

// Kinds of label.
const (
	Brand LabelKind = iota
	ProductGroup
)

// Product is one thing sold, counted in pieces and bought in packs.
type Product struct {
	ID        uuid.UUID
	CompanyID uuid.UUID
	// BrandID and GroupID are uuid.Nil when not set.
	BrandID uuid.UUID
	GroupID uuid.UUID
	Code    string
	Name    string
	NameBn  string
	// PackName is what the company ships, such as carton or bag.
	PackName string
	PackSize int
	// WeightGrams per piece, as decimal text; empty when unknown.
	WeightGrams string
	Active      bool
}

var weight = regexp.MustCompile(`^(0|[1-9][0-9]{0,8})(\.[0-9]{1,3})?$`)

// Store persists the catalogue of one tenant at a time. A zero ID creates.
type Store interface {
	Companies(ctx context.Context, tenantID uuid.UUID) ([]Company, error)
	SaveCompany(ctx context.Context, tenantID uuid.UUID, c Company) (uuid.UUID, error)
	Labels(ctx context.Context, tenantID uuid.UUID, kind LabelKind) ([]Label, error)
	SaveLabel(ctx context.Context, tenantID uuid.UUID, kind LabelKind, l Label) (uuid.UUID, error)
	Products(ctx context.Context, tenantID uuid.UUID) ([]Product, error)
	SaveProduct(ctx context.Context, tenantID uuid.UUID, p Product) (uuid.UUID, error)
}

// Service validates what goes into the store.
type Service struct{ Store }

// NewService wraps a store.
func NewService(store Store) *Service { return &Service{Store: store} }

func required(field, value string) (string, error) {
	value = strings.Join(strings.Fields(value), " ")
	if value == "" {
		return "", fmt.Errorf("%w: %s is required", ErrInvalid, field)
	}
	return value, nil
}

// SaveCompany tidies and saves a company.
func (s *Service) SaveCompany(ctx context.Context, tenantID uuid.UUID, c Company) (uuid.UUID, error) {
	var err error
	if c.Name, err = required("name", c.Name); err != nil {
		return uuid.Nil, err
	}
	return s.Store.SaveCompany(ctx, tenantID, c)
}

// SaveLabel tidies and saves a brand or group.
func (s *Service) SaveLabel(ctx context.Context, tenantID uuid.UUID, kind LabelKind, l Label) (uuid.UUID, error) {
	var err error
	if l.Name, err = required("name", l.Name); err != nil {
		return uuid.Nil, err
	}
	return s.Store.SaveLabel(ctx, tenantID, kind, l)
}

// SaveProduct tidies and saves a product.
func (s *Service) SaveProduct(ctx context.Context, tenantID uuid.UUID, p Product) (uuid.UUID, error) {
	var err error
	if p.Name, err = required("name", p.Name); err != nil {
		return uuid.Nil, err
	}
	if p.PackName, err = required("pack name", p.PackName); err != nil {
		return uuid.Nil, err
	}
	p.Code, p.NameBn = strings.TrimSpace(p.Code), strings.TrimSpace(p.NameBn)
	if p.PackSize < 1 {
		return uuid.Nil, fmt.Errorf("%w: pack size must be at least 1", ErrInvalid)
	}
	if p.WeightGrams != "" && !weight.MatchString(p.WeightGrams) {
		return uuid.Nil, fmt.Errorf("%w: weight must be a number of grams", ErrInvalid)
	}
	return s.Store.SaveProduct(ctx, tenantID, p)
}
