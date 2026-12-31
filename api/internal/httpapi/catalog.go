package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sabadia/distributor/api/internal/access"
	"github.com/sabadia/distributor/api/internal/catalog"
)

// CompanyFields is exported so the schema includes it where embedded.
type CompanyFields struct {
	Name   string `json:"name" minLength:"1" maxLength:"100"`
	Active bool   `json:"active"`
}

type companyBody struct {
	ID uuid.UUID `json:"id"`
	CompanyFields
}

// LabelFields is exported so the schema includes it where embedded.
type LabelFields struct {
	CompanyID uuid.UUID `json:"company_id"`
	Name      string    `json:"name" minLength:"1" maxLength:"100"`
	Active    bool      `json:"active"`
}

type labelBody struct {
	ID uuid.UUID `json:"id"`
	LabelFields
}

// ProductFields is exported so the schema includes it where embedded.
type ProductFields struct {
	CompanyID   uuid.UUID `json:"company_id" doc:"Cannot change once saved"`
	BrandID     string    `json:"brand_id,omitempty" format:"uuid"`
	GroupID     string    `json:"group_id,omitempty" format:"uuid"`
	Code        string    `json:"code,omitempty" maxLength:"40"`
	Name        string    `json:"name" minLength:"1" maxLength:"150"`
	NameBn      string    `json:"name_bn,omitempty" maxLength:"150"`
	PackName    string    `json:"pack_name" minLength:"1" maxLength:"20" doc:"Such as carton or bag"`
	PackSize    int       `json:"pack_size" minimum:"1" maximum:"100000" doc:"Pieces in a pack"`
	WeightGrams string    `json:"weight_grams,omitempty" maxLength:"13" doc:"Per piece"`
	Active      bool      `json:"active"`
}

type productBody struct {
	ID uuid.UUID `json:"id"`
	ProductFields
}

type listOutput[T any] struct {
	Body struct {
		Items []T `json:"items" nullable:"false"`
	}
}

type idOutput struct {
	Body struct {
		ID uuid.UUID `json:"id"`
	}
}

type createInput[F any] struct {
	TenantInput
	Body F
}

type updateInput[F any] struct {
	TenantInput
	ID   string `path:"id" format:"uuid"`
	Body F
}

// resource is one kind of master record.
type resource[T, F any] struct {
	// one and many name the operations; path is the collection.
	one, many, path string
	// write is the permission to change it; masters.write when empty.
	write access.Permission
	list  func(ctx context.Context, tenantID uuid.UUID) ([]T, error)
	save  func(ctx context.Context, tenantID, id uuid.UUID, fields F) (uuid.UUID, error)
}

// register adds list, create and update operations.
func register[T, F any](g guard, r resource[T, F]) {
	if r.write == "" {
		r.write = access.MastersWrite
	}
	fail := func(ctx context.Context, err error) error {
		switch {
		case errors.Is(err, catalog.ErrNotFound):
			return huma.Error404NotFound(err.Error())
		case errors.Is(err, catalog.ErrDuplicate):
			return huma.Error409Conflict(err.Error())
		case errors.Is(err, catalog.ErrReference), errors.Is(err, catalog.ErrInvalid):
			return huma.Error422UnprocessableEntity(err.Error())
		default:
			g.log.ErrorContext(ctx, r.path, "error", err.Error())
			return huma.Error500InternalServerError("something went wrong")
		}
	}
	save := func(ctx context.Context, id uuid.UUID, fields F) (*idOutput, error) {
		saved, err := r.save(ctx, actorFrom(ctx).TenantID, id, fields)
		if err != nil {
			return nil, fail(ctx, err)
		}
		out := &idOutput{}
		out.Body.ID = saved
		return out, nil
	}

	huma.Register(g.api, g.operation("list-"+r.many, http.MethodGet, r.path, "List "+r.many, access.MastersRead),
		func(ctx context.Context, _ *TenantInput) (*listOutput[T], error) {
			items, err := r.list(ctx, actorFrom(ctx).TenantID)
			if err != nil {
				return nil, fail(ctx, err)
			}
			out := &listOutput[T]{}
			out.Body.Items = items
			return out, nil
		})

	create := g.operation("create-"+r.one, http.MethodPost, r.path, "Create a "+r.one, r.write)
	create.DefaultStatus = http.StatusCreated
	huma.Register(g.api, create, func(ctx context.Context, in *createInput[F]) (*idOutput, error) {
		return save(ctx, uuid.Nil, in.Body)
	})

	huma.Register(g.api, g.operation("update-"+r.one, http.MethodPut, r.path+"/{id}", "Update a "+r.one, r.write),
		func(ctx context.Context, in *updateInput[F]) (*idOutput, error) {
			id, err := uuid.Parse(in.ID)
			if err != nil || id == uuid.Nil {
				return nil, huma.Error404NotFound(catalog.ErrNotFound.Error())
			}
			return save(ctx, id, in.Body)
		})
}

func convert[S, T any](in []S, err error, f func(S) T) ([]T, error) {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out, err
}

// optionalID reads an id that may be left out; the schema has checked its format.
func optionalID(s string) uuid.UUID {
	id, _ := uuid.Parse(s)
	return id
}

func idText(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

func registerCatalog(g guard, svc *catalog.Service) {
	register(g, resource[companyBody, CompanyFields]{
		one: "company", many: "companies", path: "/companies",
		list: func(ctx context.Context, tenantID uuid.UUID) ([]companyBody, error) {
			items, err := svc.Companies(ctx, tenantID)
			return convert(items, err, func(c catalog.Company) companyBody {
				return companyBody{ID: c.ID, CompanyFields: CompanyFields{Name: c.Name, Active: c.Active}}
			})
		},
		save: func(ctx context.Context, tenantID, id uuid.UUID, f CompanyFields) (uuid.UUID, error) {
			return svc.SaveCompany(ctx, tenantID, catalog.Company{ID: id, Name: f.Name, Active: f.Active})
		},
	})

	for _, l := range []struct {
		kind            catalog.LabelKind
		one, many, path string
	}{
		{catalog.Brand, "brand", "brands", "/brands"},
		{catalog.ProductGroup, "product-group", "product-groups", "/product-groups"},
	} {
		register(g, resource[labelBody, LabelFields]{
			one: l.one, many: l.many, path: l.path,
			list: func(ctx context.Context, tenantID uuid.UUID) ([]labelBody, error) {
				items, err := svc.Labels(ctx, tenantID, l.kind)
				return convert(items, err, func(v catalog.Label) labelBody {
					return labelBody{ID: v.ID, LabelFields: LabelFields{CompanyID: v.CompanyID, Name: v.Name, Active: v.Active}}
				})
			},
			save: func(ctx context.Context, tenantID, id uuid.UUID, f LabelFields) (uuid.UUID, error) {
				return svc.SaveLabel(ctx, tenantID, l.kind, catalog.Label{ID: id, CompanyID: f.CompanyID, Name: f.Name, Active: f.Active})
			},
		})
	}

	register(g, resource[productBody, ProductFields]{
		one: "product", many: "products", path: "/products",
		list: func(ctx context.Context, tenantID uuid.UUID) ([]productBody, error) {
			items, err := svc.Products(ctx, tenantID)
			return convert(items, err, func(p catalog.Product) productBody {
				return productBody{ID: p.ID, ProductFields: ProductFields{
					CompanyID: p.CompanyID, BrandID: idText(p.BrandID), GroupID: idText(p.GroupID), Code: p.Code,
					Name: p.Name, NameBn: p.NameBn, PackName: p.PackName, PackSize: p.PackSize,
					WeightGrams: p.WeightGrams, Active: p.Active,
				}}
			})
		},
		save: func(ctx context.Context, tenantID, id uuid.UUID, f ProductFields) (uuid.UUID, error) {
			return svc.SaveProduct(ctx, tenantID, catalog.Product{
				ID: id, CompanyID: f.CompanyID, BrandID: optionalID(f.BrandID), GroupID: optionalID(f.GroupID),
				Code: f.Code, Name: f.Name, NameBn: f.NameBn, PackName: f.PackName, PackSize: f.PackSize,
				WeightGrams: f.WeightGrams, Active: f.Active,
			})
		},
	})
}
