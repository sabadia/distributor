package httpapi

import (
	"context"

	"github.com/google/uuid"

	"github.com/sabadia/distributor/api/internal/access"
	"github.com/sabadia/distributor/api/internal/catalog"
)

// AreaFields and the types like it are exported so schemas include them where embedded.
type AreaFields struct {
	ParentID string `json:"parent_id,omitempty" format:"uuid" doc:"Fixed when the area is made"`
	Name     string `json:"name" minLength:"1" maxLength:"100"`
	Active   bool   `json:"active"`
}

type areaBody struct {
	ID uuid.UUID `json:"id"`
	AreaFields
}

// RouteFields describes a route.
type RouteFields struct {
	AreaID   uuid.UUID `json:"area_id"`
	Name     string    `json:"name" minLength:"1" maxLength:"100"`
	Weekdays []string  `json:"weekdays" nullable:"false" maxItems:"14" enum:"sunday,monday,tuesday,wednesday,thursday,friday,saturday"`
	Active   bool      `json:"active"`
}

type routeBody struct {
	ID uuid.UUID `json:"id"`
	RouteFields
}

// ShopFields describes a shop.
type ShopFields struct {
	RouteID   uuid.UUID `json:"route_id"`
	Name      string    `json:"name" minLength:"1" maxLength:"150"`
	NameBn    string    `json:"name_bn,omitempty" maxLength:"150"`
	OwnerName string    `json:"owner_name,omitempty" maxLength:"100"`
	Phone     string    `json:"phone,omitempty" maxLength:"20"`
	Address   string    `json:"address,omitempty" maxLength:"300"`
	Active    bool      `json:"active"`
}

type shopBody struct {
	ID uuid.UUID `json:"id"`
	ShopFields
}

// StaffFields describes a staff member.
type StaffFields struct {
	Name        string `json:"name" minLength:"1" maxLength:"100"`
	Phone       string `json:"phone,omitempty" maxLength:"20"`
	Designation string `json:"designation" minLength:"1" maxLength:"40" doc:"Such as SR, delivery man, driver"`
	Active      bool   `json:"active"`
}

type staffBody struct {
	ID uuid.UUID `json:"id"`
	StaffFields
}

// AssetFields describes a vehicle or godown.
type AssetFields struct {
	Name   string `json:"name" minLength:"1" maxLength:"100"`
	Active bool   `json:"active"`
}

type assetBody struct {
	ID uuid.UUID `json:"id"`
	AssetFields
}

func registerPlaces(g guard, svc *catalog.Service) {
	register(g, resource[areaBody, AreaFields]{
		one: "area", many: "areas", path: "/areas",
		list: func(ctx context.Context, tenantID uuid.UUID) ([]areaBody, error) {
			items, err := svc.Areas(ctx, tenantID)
			return convert(items, err, func(a catalog.Area) areaBody {
				return areaBody{ID: a.ID, AreaFields: AreaFields{ParentID: idText(a.ParentID), Name: a.Name, Active: a.Active}}
			})
		},
		save: func(ctx context.Context, tenantID, id uuid.UUID, f AreaFields) (uuid.UUID, error) {
			return svc.SaveArea(ctx, tenantID, catalog.Area{ID: id, ParentID: optionalID(f.ParentID), Name: f.Name, Active: f.Active})
		},
	})

	register(g, resource[routeBody, RouteFields]{
		one: "route", many: "routes", path: "/routes",
		list: func(ctx context.Context, tenantID uuid.UUID) ([]routeBody, error) {
			items, err := svc.Routes(ctx, tenantID)
			return convert(items, err, func(r catalog.Route) routeBody {
				return routeBody{ID: r.ID, RouteFields: RouteFields{AreaID: r.AreaID, Name: r.Name, Weekdays: r.Weekdays, Active: r.Active}}
			})
		},
		save: func(ctx context.Context, tenantID, id uuid.UUID, f RouteFields) (uuid.UUID, error) {
			return svc.SaveRoute(ctx, tenantID, catalog.Route{ID: id, AreaID: f.AreaID, Name: f.Name, Weekdays: f.Weekdays, Active: f.Active})
		},
	})

	register(g, resource[shopBody, ShopFields]{
		one: "shop", many: "shops", path: "/shops", write: access.ShopsWrite,
		list: func(ctx context.Context, tenantID uuid.UUID) ([]shopBody, error) {
			items, err := svc.Shops(ctx, tenantID)
			return convert(items, err, func(s catalog.Shop) shopBody {
				return shopBody{ID: s.ID, ShopFields: ShopFields{
					RouteID: s.RouteID, Name: s.Name, NameBn: s.NameBn, OwnerName: s.OwnerName,
					Phone: s.Phone, Address: s.Address, Active: s.Active,
				}}
			})
		},
		save: func(ctx context.Context, tenantID, id uuid.UUID, f ShopFields) (uuid.UUID, error) {
			return svc.SaveShop(ctx, tenantID, catalog.Shop{
				ID: id, RouteID: f.RouteID, Name: f.Name, NameBn: f.NameBn, OwnerName: f.OwnerName,
				Phone: f.Phone, Address: f.Address, Active: f.Active,
			})
		},
	})

	register(g, resource[staffBody, StaffFields]{
		one: "staff-member", many: "staff", path: "/staff",
		list: func(ctx context.Context, tenantID uuid.UUID) ([]staffBody, error) {
			items, err := svc.Staff(ctx, tenantID)
			return convert(items, err, func(s catalog.Staff) staffBody {
				return staffBody{ID: s.ID, StaffFields: StaffFields{Name: s.Name, Phone: s.Phone, Designation: s.Designation, Active: s.Active}}
			})
		},
		save: func(ctx context.Context, tenantID, id uuid.UUID, f StaffFields) (uuid.UUID, error) {
			return svc.SaveStaff(ctx, tenantID, catalog.Staff{ID: id, Name: f.Name, Phone: f.Phone, Designation: f.Designation, Active: f.Active})
		},
	})

	for _, a := range []struct {
		kind            catalog.AssetKind
		one, many, path string
	}{
		{catalog.Vehicle, "vehicle", "vehicles", "/vehicles"},
		{catalog.Godown, "godown", "godowns", "/godowns"},
	} {
		register(g, resource[assetBody, AssetFields]{
			one: a.one, many: a.many, path: a.path,
			list: func(ctx context.Context, tenantID uuid.UUID) ([]assetBody, error) {
				items, err := svc.Assets(ctx, tenantID, a.kind)
				return convert(items, err, func(v catalog.Asset) assetBody {
					return assetBody{ID: v.ID, AssetFields: AssetFields{Name: v.Name, Active: v.Active}}
				})
			},
			save: func(ctx context.Context, tenantID, id uuid.UUID, f AssetFields) (uuid.UUID, error) {
				return svc.SaveAsset(ctx, tenantID, a.kind, catalog.Asset{ID: id, Name: f.Name, Active: f.Active})
			},
		})
	}
}
