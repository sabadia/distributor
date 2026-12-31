package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/sabadia/distributor/api/internal/access"
	"github.com/sabadia/distributor/api/internal/settings"
)

type settingBody struct {
	Key     string   `json:"key"`
	Kind    string   `json:"kind" enum:"bool,int,decimal,choice,time_zone" doc:"How to read the value"`
	Value   string   `json:"value"`
	Default string   `json:"default"`
	Options []string `json:"options" nullable:"false" doc:"Values a choice accepts"`
	Changed bool     `json:"changed" doc:"False while the platform default applies"`
}

type settingsOutput struct {
	Body struct {
		Settings []settingBody `json:"settings" nullable:"false"`
	}
}

type setSettingInput struct {
	tenantInput
	Key  string `path:"key"`
	Body struct {
		Value         string `json:"value" maxLength:"100" doc:"Empty returns to the platform default"`
		EffectiveFrom string `json:"effective_from,omitempty" format:"date" doc:"Today or later; today when left out"`
	}
}

type historyInput struct {
	tenantInput
	Key string `path:"key"`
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

func registerSettings(g guard, svc *settings.Service) {
	fail := func(ctx context.Context, err error) error {
		switch {
		case errors.Is(err, settings.ErrUnknownKey):
			return huma.Error404NotFound(err.Error())
		case errors.Is(err, settings.ErrInvalid), errors.Is(err, settings.ErrPastDate):
			return huma.Error422UnprocessableEntity(err.Error())
		default:
			g.log.ErrorContext(ctx, "settings", "error", err.Error())
			return huma.Error500InternalServerError("something went wrong")
		}
	}

	huma.Register(g.api, g.operation("list-settings", http.MethodGet, "/settings", "Business rules in force today", access.SettingsRead),
		func(ctx context.Context, _ *tenantInput) (*settingsOutput, error) {
			all, err := svc.All(ctx, actorFrom(ctx).TenantID)
			if err != nil {
				return nil, fail(ctx, err)
			}
			out := &settingsOutput{}
			out.Body.Settings = make([]settingBody, len(all))
			for i, c := range all {
				out.Body.Settings[i] = settingBody{
					Key: c.Key, Kind: string(c.Kind), Value: c.Value, Default: c.Default,
					Options: append([]string{}, c.Options...), Changed: c.Source != "",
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
		if err := svc.Set(ctx, actor.TenantID, actor.UserID, in.Key, in.Body.Value, from); err != nil {
			return nil, fail(ctx, err)
		}
		return nil, nil //nolint:nilnil // 204 has no body
	})

	huma.Register(g.api, g.operation("list-setting-changes", http.MethodGet, "/settings/{key}/changes",
		"Past and scheduled changes to one rule", access.SettingsRead),
		func(ctx context.Context, in *historyInput) (*historyOutput, error) {
			changes, err := svc.History(ctx, actorFrom(ctx).TenantID, in.Key)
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
