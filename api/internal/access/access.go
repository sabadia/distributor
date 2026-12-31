// Package access decides what a signed-in user may do inside a tenant.
package access

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
)

// ErrNotMember means the user has no role in the tenant, or the tenant is not active.
var ErrNotMember = errors.New("you do not have access to this distributor")

// Permission is one thing a role may do.
type Permission string

// Permissions. Each module adds its own as it is built.
const (
	MembersRead   Permission = "members.read"
	SettingsRead  Permission = "settings.read"
	SettingsWrite Permission = "settings.write"
	MastersRead   Permission = "masters.read"
	MastersWrite  Permission = "masters.write"
	ShopsWrite    Permission = "shops.write"
	PricesRead    Permission = "prices.read"
	PricesWrite   Permission = "prices.write"
	// CostsRead shows what the distributor pays and earns.
	CostsRead Permission = "costs.read"
	// DiscountExtra allows a discount beyond the running offers.
	DiscountExtra  Permission = "discount.extra"
	PurchasesWrite Permission = "purchases.write"
	PaymentsWrite  Permission = "payments.write"
	// StockRead shows quantities; values also need CostsRead.
	StockRead     Permission = "stock.read"
	StockMove     Permission = "stock.move"
	StockAdjust   Permission = "stock.adjust"
	LedgerRead    Permission = "ledger.read"
	LedgerReverse Permission = "ledger.reverse"
)

// All returns every permission.
func All() []Permission {
	return []Permission{
		MembersRead, SettingsRead, SettingsWrite, MastersRead, MastersWrite, ShopsWrite, PricesRead, PricesWrite, CostsRead, DiscountExtra,
		PurchasesWrite, PaymentsWrite, StockRead, StockMove, StockAdjust, LedgerRead, LedgerReverse,
	}
}

// Owner holds every permission, and a tenant cannot take any away, so a
// distributor can never lock itself out.
const Owner = "owner"

var field = []Permission{MastersRead, PricesRead}

// defaults are the platform's role permissions. A tenant may override them.
var defaults = map[string][]Permission{
	"manager": {
		MembersRead, SettingsRead, MastersRead, MastersWrite, ShopsWrite, PricesRead, PricesWrite, CostsRead, DiscountExtra,
		PurchasesWrite, PaymentsWrite, StockRead, StockMove, StockAdjust, LedgerRead, LedgerReverse,
	},
	"accountant": {MembersRead, SettingsRead, MastersRead, PricesRead, CostsRead, PaymentsWrite, StockRead, LedgerRead},
	"auditor":    {MembersRead, SettingsRead, MastersRead, PricesRead, CostsRead, StockRead, LedgerRead},
	"cashier":    field,
	"godown":     {MastersRead, PricesRead, StockRead, StockMove},
	"supervisor": {MastersRead, ShopsWrite, PricesRead, StockRead},
	"sr":         {MastersRead, ShopsWrite, PricesRead, StockRead},
	"delivery":   field,
	"driver":     nil,
}

// Override is a tenant's change to one role.
type Override struct {
	Role       string
	Permission Permission
	Allowed    bool
}

// Resolve returns what someone holding roles may do, in the order of All.
func Resolve(roles []string, overrides []Override) []Permission {
	granted := map[Permission]bool{}
	for _, role := range roles {
		if role == Owner {
			return All()
		}
		mine := map[Permission]bool{}
		for _, p := range defaults[role] {
			mine[p] = true
		}
		for _, o := range overrides {
			if o.Role == role {
				mine[o.Permission] = o.Allowed
			}
		}
		// Several roles add up: one role's removal does not cancel another's grant.
		for p, ok := range mine {
			granted[p] = granted[p] || ok
		}
	}
	return slices.DeleteFunc(All(), func(p Permission) bool { return !granted[p] })
}

// Actor is a user acting inside one tenant.
type Actor struct {
	UserID      uuid.UUID
	TenantID    uuid.UUID
	TenantName  string
	Roles       []string
	Permissions []Permission
}

// Can reports whether the actor holds p.
func (a Actor) Can(p Permission) bool { return slices.Contains(a.Permissions, p) }

// Member is a person who works for a tenant.
type Member struct {
	UserID uuid.UUID
	Name   string
	Phone  string
	Roles  []string
}

// Store is the persistence access needs.
type Store interface {
	// Actor returns ErrNotMember when the user has no usable role in the tenant.
	Actor(ctx context.Context, tenantID, userID uuid.UUID) (Actor, error)
	Members(ctx context.Context, tenantID uuid.UUID) ([]Member, error)
}
