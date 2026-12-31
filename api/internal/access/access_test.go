package access

import (
	"slices"
	"testing"
)

func TestResolve(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		roles     []string
		overrides []Override
		want      []Permission
	}{
		{name: "owner has everything", roles: []string{Owner}, want: All()},
		{
			name: "owner cannot be reduced", roles: []string{Owner},
			overrides: []Override{{Owner, SettingsWrite, false}}, want: All(),
		},
		{name: "sales rep cannot change prices", roles: []string{"sr"}, want: []Permission{MastersRead, ShopsWrite, PricesRead, StockRead}},
		{
			name: "tenant grants and removes", roles: []string{"sr"},
			overrides: []Override{{"sr", MastersWrite, true}, {"sr", PricesRead, false}, {"cashier", MembersRead, true}},
			want:      []Permission{MastersRead, MastersWrite, ShopsWrite, StockRead},
		},
		{
			name: "roles add up", roles: []string{"driver", "cashier"},
			overrides: []Override{{"driver", MastersRead, false}}, want: []Permission{MastersRead, PricesRead},
		},
		{name: "unknown role grants nothing", roles: []string{"wizard"}},
		{name: "no roles"},
	}
	for _, tt := range tests {
		if got := Resolve(tt.roles, tt.overrides); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
