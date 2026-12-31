package httpapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/sabadia/distributor/api/internal/access"
	"github.com/sabadia/distributor/api/internal/catalog"
	"github.com/sabadia/distributor/api/internal/settings"
)

type settingBody struct {
	Key     string   `json:"key"`
	Kind    string   `json:"kind" enum:"bool,int,decimal,choice,time_zone" doc:"How to read the value"`
	Value   string   `json:"value"`
	Default string   `json:"default"`
	Options []string `json:"options" nullable:"false" doc:"Values a choice accepts"`
	Changed bool     `json:"changed" doc:"False while the platform default applies"`
	Levels  []string `json:"levels" nullable:"false" doc:"Where it can be set: tenant, company, product, route, staff"`
}

type settingsOutput struct {
	Body struct {
		Settings []settingBody `json:"settings" nullable:"false"`
	}
}

type setSettingInput struct {
	TenantInput
	Key  string `path:"key"`
	Body struct {
		Value         string `json:"value" maxLength:"100" doc:"Empty returns to the platform default"`
		EffectiveFrom string `json:"effective_from,omitempty" format:"date" doc:"Today or later; today when left out"`
		CompanyID     string `json:"company_id,omitempty" format:"uuid" doc:"Set for one company only"`
		ProductID     string `json:"product_id,omitempty" format:"uuid" doc:"Set for one product only"`
		RouteID       string `json:"route_id,omitempty" format:"uuid" doc:"Set for one route only"`
		StaffID       string `json:"staff_id,omitempty" format:"uuid" doc:"Set for one staff member only"`
	}
}

type historyInput struct {
	TenantInput
	Key       string `path:"key"`
	CompanyID string `query:"company_id" format:"uuid"`
	ProductID string `query:"product_id" format:"uuid"`
	RouteID   string `query:"route_id" format:"uuid"`
	StaffID   string `query:"staff_id" format:"uuid"`
}

type changeBody struct {
	Value         string `json:"value"`
	EffectiveFrom string `json:"effective_from" format:"date"`
}

type historyOutput struct {
	Body struct {
		Changes []changeBody `json:"changes" nullable:"false"`
	}
}

// placeIDs name at most one record a value is set for.
type placeIDs struct{ company, product, route, staff string }

// find reports whether items holds id.
func find[T any](items []T, err error, id uuid.UUID, idOf func(T) uuid.UUID) (bool, error) {
	return slices.ContainsFunc(items, func(v T) bool { return idOf(v) == id }), err
}

// place turns the ids of a request into where a value is set, checking that it exists.
func place(ctx context.Context, masters *catalog.Service, ids placeIDs) (settings.Scope, error) {
	tenantID := actorFrom(ctx).TenantID
	given := []settings.Scope{}
	for _, s := range []settings.Scope{
		{Level: settings.Company, ID: optionalID(ids.company)},
		{Level: settings.Product, ID: optionalID(ids.product)},
		{Level: settings.Route, ID: optionalID(ids.route)},
		{Level: settings.Staff, ID: optionalID(ids.staff)},
	} {
		if s.ID != uuid.Nil {
			given = append(given, s)
		}
	}
	if len(given) == 0 {
		return settings.Scope{Level: settings.Tenant}, nil
	}
	if len(given) > 1 {
		return settings.Scope{}, huma.Error422UnprocessableEntity("give only one of company, product, route or staff")
	}
	at, found, err := given[0], false, error(nil)
	switch at.Level {
	case settings.Company:
		items, e := masters.Companies(ctx, tenantID)
		found, err = find(items, e, at.ID, func(v catalog.Company) uuid.UUID { return v.ID })
	case settings.Product:
		items, e := masters.Products(ctx, tenantID)
		found, err = find(items, e, at.ID, func(v catalog.Product) uuid.UUID { return v.ID })
	case settings.Route:
		items, e := masters.Routes(ctx, tenantID)
		found, err = find(items, e, at.ID, func(v catalog.Route) uuid.UUID { return v.ID })
	case settings.Staff:
		items, e := masters.Staff(ctx, tenantID)
		found, err = find(items, e, at.ID, func(v catalog.Staff) uuid.UUID { return v.ID })
	case settings.Tenant:
	}
	if err != nil {
		return settings.Scope{}, err
	}
	if !found {
		return settings.Scope{}, huma.Error404NotFound("there is no such company, product, route or staff member")
	}
	return at, nil
}

func registerSettings(g guard, svc *settings.Service, masters *catalog.Service) {
	fail := func(ctx context.Context, err error) error {
		switch {
		case errors.Is(err, settings.ErrUnknownKey):
			return huma.Error404NotFound(err.Error())
		case errors.Is(err, settings.ErrInvalid), errors.Is(err, settings.ErrPastDate):
			return huma.Error422UnprocessableEntity(err.Error())
		case errors.As(err, new(huma.StatusError)):
			return err
		default:
			g.log.ErrorContext(ctx, "settings", "error", err.Error())
			return huma.Error500InternalServerError("something went wrong")
		}
	}

	huma.Register(g.api, g.operation("list-settings", http.MethodGet, "/settings", "Business rules in force today", access.SettingsRead),
		func(ctx context.Context, _ *TenantInput) (*settingsOutput, error) {
			all, err := svc.All(ctx, actorFrom(ctx).TenantID)
			if err != nil {
				return nil, fail(ctx, err)
			}
			out := &settingsOutput{}
			out.Body.Settings = make([]settingBody, len(all))
			for i, c := range all {
				out.Body.Settings[i] = settingBody{
					Key: c.Key, Kind: string(c.Kind), Value: c.Value, Default: c.Default,
					Options: append([]string{}, c.Options...), Changed: c.Source != "", Levels: levelNames(c.Levels),
				}
			}
			return out, nil
		})

	set := g.operation("set-setting", http.MethodPut, "/settings/{key}", "Change a business rule", access.SettingsWrite)
	set.DefaultStatus = http.StatusNoContent
	huma.Register(g.api, set, func(ctx context.Context, in *setSettingInput) (*struct{}, error) {
		var from time.Time
		if in.Body.EffectiveFrom != "" {
			var err error
			if from, err = time.Parse(time.DateOnly, in.Body.EffectiveFrom); err != nil {
				return nil, huma.Error422UnprocessableEntity("effective_from must be a date")
			}
		}
		actor := actorFrom(ctx)
		at, err := place(ctx, masters, placeIDs{in.Body.CompanyID, in.Body.ProductID, in.Body.RouteID, in.Body.StaffID})
		if err != nil {
			return nil, fail(ctx, err)
		}
		if err := svc.Set(ctx, actor.TenantID, actor.UserID, in.Key, in.Body.Value, from, at); err != nil {
			return nil, fail(ctx, err)
		}
		return nil, nil //nolint:nilnil // 204 has no body
	})

	huma.Register(g.api, g.operation("list-setting-changes", http.MethodGet, "/settings/{key}/changes",
		"Past and scheduled changes to one rule", access.SettingsRead),
		func(ctx context.Context, in *historyInput) (*historyOutput, error) {
			at, err := place(ctx, masters, placeIDs{in.CompanyID, in.ProductID, in.RouteID, in.StaffID})
			if err != nil {
				return nil, fail(ctx, err)
			}
			changes, err := svc.History(ctx, actorFrom(ctx).TenantID, in.Key, at)
			if err != nil {
				return nil, fail(ctx, err)
			}
			out := &historyOutput{}
			out.Body.Changes = make([]changeBody, len(changes))
			for i, c := range changes {
				out.Body.Changes[i] = changeBody{Value: c.Value, EffectiveFrom: c.EffectiveFrom.Format(time.DateOnly)}
			}
			return out, nil
		})
}

func levelNames(levels []settings.Level) []string {
	out := make([]string, len(levels))
	for i, l := range levels {
		out[i] = string(l)
	}
	return out
}
