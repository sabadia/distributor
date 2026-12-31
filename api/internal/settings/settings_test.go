package settings

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func date(d int) time.Time { return time.Date(2027, 1, d, 0, 0, 0, 0, time.UTC) }

func TestDefaultsAreValid(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, d := range Definitions() {
		if err := d.Check(d.Default); err != nil {
			t.Errorf("default of %s: %v", d.Key, err)
		}
		if seen[d.Key] {
			t.Errorf("%s is defined twice", d.Key)
		}
		seen[d.Key] = true
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()
	for key, values := range map[string]struct{ good, bad []string }{
		"delivery.same_day":                {good: []string{"true", "false"}, bad: []string{"yes", "1", ""}},
		"calendar.fiscal_year_start_month": {good: []string{"1", "12"}, bad: []string{"0", "13", "07", "+7", "1.5"}},
		"pricing.markup_percent":           {good: []string{"0", "5.75", "100", "0.25"}, bad: []string{"101", "-1", "1e2", "0.00001", "1/2", "05", ".5"}},
		"pricing.method":                   {good: []string{"markup"}, bad: []string{"Markup", "other"}},
		TimeZoneKey:                        {good: []string{"Asia/Kolkata", "UTC"}, bad: []string{"", "Local", "Dhaka"}},
	} {
		d, ok := Lookup(key)
		if !ok {
			t.Fatalf("no %s", key)
		}
		for _, v := range values.good {
			if err := d.Check(v); err != nil {
				t.Errorf("%s=%q refused: %v", key, v, err)
			}
		}
		for _, v := range values.bad {
			if !errors.Is(d.Check(v), ErrInvalid) {
				t.Errorf("%s=%q accepted", key, v)
			}
		}
	}
}

func TestResolve(t *testing.T) {
	t.Parallel()
	d, _ := Lookup("pricing.markup_percent")
	company, product := uuid.New(), uuid.New()
	changes := []Change{
		{Key: d.Key, Level: Tenant, Value: "1", EffectiveFrom: date(1)},
		{Key: d.Key, Level: Company, ScopeID: company, Value: "2", EffectiveFrom: date(10)},
		{Key: d.Key, Level: Product, ScopeID: product, Value: "3", EffectiveFrom: date(5)},
		{Key: d.Key, Level: Product, ScopeID: product, Value: "", EffectiveFrom: date(20)},
		{Key: d.Key, Level: Tenant, Value: "4", EffectiveFrom: date(25)},
		{Key: d.Key, Level: Tenant, Value: "5", EffectiveFrom: date(25)},
		{Key: "pricing.vat_percent", Level: Tenant, Value: "15", EffectiveFrom: date(1)},
	}
	chain := []Scope{{Product, product}, {Company, company}, {Level: Tenant}}
	for _, tt := range []struct {
		day    int
		value  string
		source Level
	}{
		{day: 4, value: "1", source: Tenant},
		{day: 5, value: "3", source: Product},
		{day: 20, value: "2", source: Company}, // the override was removed
		{day: 25, value: "2", source: Company},
	} {
		value, source := Resolve(d, changes, date(tt.day), chain...)
		if value != tt.value || source != tt.source {
			t.Errorf("day %d: got %q from %q, want %q from %q", tt.day, value, source, tt.value, tt.source)
		}
	}
	if value, _ := Resolve(d, changes, date(26), Scope{Level: Tenant}); value != "5" {
		t.Errorf("on one date the later change wins, got %q", value)
	}
	if value, source := Resolve(d, nil, date(1), chain...); value != "0" || source != "" {
		t.Errorf("default: got %q from %q", value, source)
	}
}

type memory struct{ changes []Change }

func (m *memory) Changes(context.Context, uuid.UUID) ([]Change, error) { return m.changes, nil }

func (m *memory) Append(_ context.Context, _, _ uuid.UUID, c Change) error {
	m.changes = append(m.changes, c)
	return nil
}

// 20:00 UTC on the 1st is already the 2nd in Dhaka.
func TestTodayIsTheTenantsDay(t *testing.T) {
	t.Parallel()
	store := &memory{}
	s := NewService(store, func() time.Time { return time.Date(2027, 1, 1, 20, 0, 0, 0, time.UTC) })
	set := func(from time.Time) error {
		return s.Set(t.Context(), uuid.Nil, uuid.Nil, "invoice.paper", "a5", from, Scope{Level: Tenant})
	}
	if err := set(date(1)); !errors.Is(err, ErrPastDate) {
		t.Fatalf("yesterday in Dhaka: %v", err)
	}
	if err := set(time.Time{}); err != nil || !store.changes[0].EffectiveFrom.Equal(date(2)) {
		t.Fatalf("today in Dhaka: %v %v", err, store.changes)
	}
}
