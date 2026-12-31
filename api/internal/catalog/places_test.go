package catalog

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

type routeStore struct {
	Store
	saved Route
}

func (s *routeStore) SaveRoute(_ context.Context, _ uuid.UUID, r Route) (uuid.UUID, error) {
	s.saved = r
	return uuid.Nil, nil
}

func TestRouteDays(t *testing.T) {
	t.Parallel()
	store := &routeStore{}
	save := func(days ...string) error {
		_, err := NewService(store).SaveRoute(t.Context(), uuid.Nil, Route{Name: "North", Weekdays: days})
		return err
	}
	if err := save("thursday", "saturday", "monday", "thursday"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"monday", "thursday", "saturday"}; !slices.Equal(store.saved.Weekdays, want) {
		t.Fatalf("days = %v", store.saved.Weekdays)
	}
	if err := save("Monday"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad day: %v", err)
	}
}
