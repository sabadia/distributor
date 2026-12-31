// Package settings holds the business rules a distributor may change. Each rule
// has a platform default; changes are dated and never edited, so the value that
// applied on any past day can still be read.
//
// Values are text, read according to their Kind. An empty value means "use the
// level above".
package settings

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// Errors a caller can act on.
var (
	ErrUnknownKey = errors.New("there is no such setting")
	ErrInvalid    = errors.New("invalid value")
	ErrPastDate   = errors.New("a change cannot take effect in the past")
)

// Kind says how a value is read.
type Kind string

// Kinds of value.
const (
	Bool     Kind = "bool"
	Int      Kind = "int"
	Decimal  Kind = "decimal"
	Choice   Kind = "choice"
	TimeZone Kind = "time_zone"
)

// Level is where a value is set. Lower levels override higher ones.
type Level string

// Levels, from the most general.
const (
	Tenant  Level = "tenant"
	Company Level = "company"
	Product Level = "product"
	Route   Level = "route"
	Staff   Level = "staff"
)

// Definition describes one setting.
type Definition struct {
	Key     string
	Kind    Kind
	Default string
	// Options lists the values of a Choice.
	Options []string
	// Min and Max bound an Int or a Decimal.
	Min, Max int64
	// Levels where it may be set.
	Levels []Level
}

var decimalText = regexp.MustCompile(`^(0|[1-9][0-9]{0,13})(\.[0-9]{1,4})?$`)

// Check reports whether value is acceptable for the definition.
func (d Definition) Check(value string) error {
	ok := false
	switch d.Kind {
	case Bool:
		ok = value == "true" || value == "false"
	case Int:
		n, err := strconv.ParseInt(value, 10, 64)
		ok = err == nil && strconv.FormatInt(n, 10) == value && n >= d.Min && n <= d.Max
	case Decimal:
		if decimalText.MatchString(value) {
			n, _ := new(big.Rat).SetString(value)
			ok = n.Cmp(big.NewRat(d.Min, 1)) >= 0 && n.Cmp(big.NewRat(d.Max, 1)) <= 0
		}
	case Choice:
		ok = slices.Contains(d.Options, value)
	case TimeZone:
		_, err := time.LoadLocation(value)
		ok = err == nil && value != "" && value != "Local"
	}
	if !ok {
		return fmt.Errorf("%w for %s", ErrInvalid, d.Key)
	}
	return nil
}

// Change is one dated value at one place. ScopeID is nil at tenant level.
type Change struct {
	Key           string
	Level         Level
	ScopeID       uuid.UUID
	Value         string
	EffectiveFrom time.Time
}

// Scope is one place to look for a value.
type Scope struct {
	Level Level
	ID    uuid.UUID
}

// Resolve returns the value of d on day, looking through chain from the most
// specific scope to the most general. Changes must be in the order they were made.
// The second result is the level the value came from, empty for the default.
func Resolve(d Definition, changes []Change, day time.Time, chain ...Scope) (string, Level) {
	for _, scope := range chain {
		var found Change
		ok := false
		for _, c := range changes {
			if c.Key != d.Key || c.Level != scope.Level || c.ScopeID != scope.ID || c.EffectiveFrom.After(day) {
				continue
			}
			// The latest date wins; on one date, the change made last.
			if !ok || !c.EffectiveFrom.Before(found.EffectiveFrom) {
				found, ok = c, true
			}
		}
		if ok && found.Value != "" {
			return found.Value, scope.Level
		}
	}
	return d.Default, ""
}

// Store keeps changes. It never updates or removes one.
type Store interface {
	// Changes returns a tenant's changes in the order they were made.
	Changes(ctx context.Context, tenantID uuid.UUID) ([]Change, error)
	Append(ctx context.Context, tenantID, userID uuid.UUID, change Change) error
}

// Current is a setting and the value in force.
type Current struct {
	Definition
	Value string
	// Source is empty when the value is the platform default.
	Source Level
}

// Service reads and changes tenant-level settings.
type Service struct {
	store Store
	now   func() time.Time
}

// NewService returns a service. now is the clock.
func NewService(store Store, now func() time.Time) *Service { return &Service{store: store, now: now} }

// Book is a tenant's rules, read once.
type Book struct {
	changes []Change
	// Today is the current day in the tenant's time zone.
	Today time.Time
}

// Value is the value of key on day, looking through chain from the most specific.
func (b Book) Value(key string, day time.Time, chain ...Scope) string {
	d, _ := Lookup(key)
	value, _ := Resolve(d, b.changes, day, chain...)
	return value
}

// Book reads a tenant's rules.
func (s *Service) Book(ctx context.Context, tenantID uuid.UUID) (Book, error) {
	changes, err := s.store.Changes(ctx, tenantID)
	if err != nil {
		return Book{}, err
	}
	today, err := s.today(changes)
	return Book{changes: changes, Today: today}, err
}

// TodayFor is the tenant's calendar day.
func (s *Service) TodayFor(ctx context.Context, tenantID uuid.UUID) (time.Time, error) {
	book, err := s.Book(ctx, tenantID)
	return book.Today, err
}

// Today is the calendar day in the tenant's time zone, as midnight UTC.
func (s *Service) today(changes []Change) (time.Time, error) {
	zone, _ := Lookup(TimeZoneKey)
	now := s.now()
	name, _ := Resolve(zone, changes, day(now.UTC()), Scope{Level: Tenant})
	location, err := time.LoadLocation(name)
	if err != nil {
		return time.Time{}, fmt.Errorf("time zone %q: %w", name, err)
	}
	return day(now.In(location)), nil
}

func day(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }

// All returns every setting as it applies to the tenant today.
func (s *Service) All(ctx context.Context, tenantID uuid.UUID) ([]Current, error) {
	changes, err := s.store.Changes(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	today, err := s.today(changes)
	if err != nil {
		return nil, err
	}
	all := Definitions()
	out := make([]Current, len(all))
	for i, d := range all {
		value, source := Resolve(d, changes, today, Scope{Level: Tenant})
		out[i] = Current{Definition: d, Value: value, Source: source}
	}
	return out, nil
}

// History returns every change to key at one place, oldest first, including ones still to come.
func (s *Service) History(ctx context.Context, tenantID uuid.UUID, key string, at Scope) ([]Change, error) {
	if _, ok := Lookup(key); !ok {
		return nil, ErrUnknownKey
	}
	changes, err := s.store.Changes(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(changes, func(c Change) bool { return c.Key != key || c.Level != at.Level || c.ScopeID != at.ID }), nil
}

// Set changes a value at one place from the given day; a zero day means today.
// An empty value returns to the level above. The caller checks that the place exists.
func (s *Service) Set(ctx context.Context, tenantID, userID uuid.UUID, key, value string, from time.Time, at Scope) error {
	d, ok := Lookup(key)
	if !ok {
		return ErrUnknownKey
	}
	if !slices.Contains(d.Levels, at.Level) {
		return fmt.Errorf("%w: %s cannot be set for a %s", ErrInvalid, key, at.Level)
	}
	if value != "" {
		if err := d.Check(value); err != nil {
			return err
		}
	}
	changes, err := s.store.Changes(ctx, tenantID)
	if err != nil {
		return err
	}
	today, err := s.today(changes)
	if err != nil {
		return err
	}
	if from.IsZero() {
		from = today
	}
	if from.Before(today) {
		return ErrPastDate
	}
	return s.store.Append(ctx, tenantID, userID, Change{Key: key, Level: at.Level, ScopeID: at.ID, Value: value, EffectiveFrom: from})
}
