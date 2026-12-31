package catalog

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Area is a territory, area or sub-area; they nest to any depth.
type Area struct {
	ID uuid.UUID
	// ParentID is uuid.Nil at the top. It is fixed when the area is made, so
	// areas cannot form a loop.
	ParentID uuid.UUID
	Name     string
	Active   bool
}

// Route is a round of shops visited on set weekdays.
type Route struct {
	ID       uuid.UUID
	AreaID   uuid.UUID
	Name     string
	Weekdays []string
	Active   bool
}

// Shop is a retailer on a route.
type Shop struct {
	ID        uuid.UUID
	RouteID   uuid.UUID
	Name      string
	NameBn    string
	OwnerName string
	Phone     string
	Address   string
	Active    bool
}

// Staff is a person on the payroll, with or without a sign-in.
type Staff struct {
	ID          uuid.UUID
	Name        string
	Phone       string
	Designation string
	Active      bool
}

// AssetKind says which list an Asset belongs to.
type AssetKind int

// Kinds of asset.
const (
	Vehicle AssetKind = iota
	Godown
)

// Asset is a named vehicle or godown.
type Asset struct {
	ID     uuid.UUID
	Name   string
	Active bool
}

// Places persists where and with what a distributor works. A zero ID creates.
type Places interface {
	Areas(ctx context.Context, tenantID uuid.UUID) ([]Area, error)
	SaveArea(ctx context.Context, tenantID uuid.UUID, a Area) (uuid.UUID, error)
	Routes(ctx context.Context, tenantID uuid.UUID) ([]Route, error)
	SaveRoute(ctx context.Context, tenantID uuid.UUID, r Route) (uuid.UUID, error)
	Shops(ctx context.Context, tenantID uuid.UUID) ([]Shop, error)
	SaveShop(ctx context.Context, tenantID uuid.UUID, s Shop) (uuid.UUID, error)
	Staff(ctx context.Context, tenantID uuid.UUID) ([]Staff, error)
	SaveStaff(ctx context.Context, tenantID uuid.UUID, s Staff) (uuid.UUID, error)
	Assets(ctx context.Context, tenantID uuid.UUID, kind AssetKind) ([]Asset, error)
	SaveAsset(ctx context.Context, tenantID uuid.UUID, kind AssetKind, a Asset) (uuid.UUID, error)
}

// Weekdays in calendar order, as routes name them.
func weekdayIndex(name string) int {
	for d := time.Sunday; d <= time.Saturday; d++ {
		if strings.ToLower(d.String()) == name {
			return int(d)
		}
	}
	return -1
}

// SaveArea tidies and saves an area.
func (s *Service) SaveArea(ctx context.Context, tenantID uuid.UUID, a Area) (uuid.UUID, error) {
	var err error
	if a.Name, err = required("name", a.Name); err != nil {
		return uuid.Nil, err
	}
	return s.Store.SaveArea(ctx, tenantID, a)
}

// SaveRoute tidies and saves a route, its days in calendar order without repeats.
func (s *Service) SaveRoute(ctx context.Context, tenantID uuid.UUID, r Route) (uuid.UUID, error) {
	var err error
	if r.Name, err = required("name", r.Name); err != nil {
		return uuid.Nil, err
	}
	days := slices.Clone(r.Weekdays)
	for _, d := range days {
		if weekdayIndex(d) < 0 {
			return uuid.Nil, fmt.Errorf("%w: %q is not a weekday", ErrInvalid, d)
		}
	}
	slices.SortFunc(days, func(a, b string) int { return weekdayIndex(a) - weekdayIndex(b) })
	r.Weekdays = append([]string{}, slices.Compact(days)...)
	return s.Store.SaveRoute(ctx, tenantID, r)
}

// SaveShop tidies and saves a shop.
func (s *Service) SaveShop(ctx context.Context, tenantID uuid.UUID, v Shop) (uuid.UUID, error) {
	var err error
	if v.Name, err = required("name", v.Name); err != nil {
		return uuid.Nil, err
	}
	v.NameBn, v.OwnerName = strings.TrimSpace(v.NameBn), strings.TrimSpace(v.OwnerName)
	v.Phone, v.Address = strings.TrimSpace(v.Phone), strings.TrimSpace(v.Address)
	return s.Store.SaveShop(ctx, tenantID, v)
}

// SaveStaff tidies and saves a staff member.
func (s *Service) SaveStaff(ctx context.Context, tenantID uuid.UUID, v Staff) (uuid.UUID, error) {
	var err error
	if v.Name, err = required("name", v.Name); err != nil {
		return uuid.Nil, err
	}
	if v.Designation, err = required("designation", v.Designation); err != nil {
		return uuid.Nil, err
	}
	v.Phone = strings.TrimSpace(v.Phone)
	return s.Store.SaveStaff(ctx, tenantID, v)
}

// SaveAsset tidies and saves a vehicle or godown.
func (s *Service) SaveAsset(ctx context.Context, tenantID uuid.UUID, kind AssetKind, a Asset) (uuid.UUID, error) {
	var err error
	if a.Name, err = required("name", a.Name); err != nil {
		return uuid.Nil, err
	}
	return s.Store.SaveAsset(ctx, tenantID, kind, a)
}
