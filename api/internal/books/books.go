// Package books keeps a distributor's money and stock. Both are ledgers: every
// document becomes a balanced journal entry and stock movements, which are never
// edited or deleted, only reversed. Balances and stock on hand are sums.
package books

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Errors a caller can act on.
var (
	ErrInvalid   = errors.New("invalid document")
	ErrShort     = errors.New("there is not enough stock")
	ErrDuplicate = errors.New("this invoice is already entered")
	ErrNotFound  = errors.New("there is no such document")
	ErrReversed  = errors.New("this document cannot be reversed again")
)

// Accounts of the journal. A positive amount is a debit.
const (
	Inventory        = "inventory"
	CompanyPayable   = "company_payable"
	Cash             = "cash"
	Bank             = "bank"
	PurchaseRounding = "purchase_rounding"
	ReturnDifference = "return_difference"
	StockLoss        = "stock_loss"
)

// Bucket is the condition of stock.
type Bucket string

// Buckets.
const (
	Saleable Bucket = "saleable"
	Damaged  Bucket = "damaged"
)

// Kind says what made an entry.
type Kind string

// Kinds of entry.
const (
	Purchase   Kind = "purchase"
	Payment    Kind = "payment"
	Return     Kind = "purchase_return"
	Adjustment Kind = "adjustment"
	Move       Kind = "stock_move"
	Reversal   Kind = "reversal"
)

// Line is one side of a journal entry.
type Line struct {
	Account   string
	CompanyID uuid.UUID
	Amount    string
}

// Movement adds pieces to, or takes them from, a godown, with their cost.
type Movement struct {
	ProductID uuid.UUID
	GodownID  uuid.UUID
	Bucket    Bucket
	Quantity  int
	Cost      string
}

// Entry is one document's effect.
type Entry struct {
	ID        uuid.UUID
	Date      time.Time
	Kind      Kind
	CompanyID uuid.UUID
	Reference string
	Memo      string
	// Reverses is the entry this one undoes.
	Reverses uuid.UUID
	// Reversed is set on reading when a later entry undid this one.
	Reversed  bool
	Lines     []Line
	Movements []Movement
}

// Holding is stock on hand, with its cost.
type Holding struct {
	ProductID uuid.UUID
	GodownID  uuid.UUID
	Bucket    Bucket
	Quantity  int
	Cost      string
}

// State is what a document may read while it is being posted. Nothing else
// posts for the tenant meanwhile.
type State interface {
	OnHand(ctx context.Context, productID, godownID uuid.UUID, bucket Bucket) (int, error)
	// ProductTotal is the pieces and cost of a product across all godowns.
	ProductTotal(ctx context.Context, productID uuid.UUID) (int, string, error)
	// ProductCompany is uuid.Nil when there is no such product.
	ProductCompany(ctx context.Context, productID uuid.UUID) (uuid.UUID, error)
	// ReferenceUsed ignores reversed entries.
	ReferenceUsed(ctx context.Context, kind Kind, companyID uuid.UUID, reference string) (bool, error)
	// Entry returns ErrNotFound when the tenant has none with this id.
	Entry(ctx context.Context, id uuid.UUID) (Entry, error)
}

// Store persists the books.
type Store interface {
	// Post builds an entry and saves it, one at a time per tenant.
	Post(ctx context.Context, tenantID, userID uuid.UUID, build func(State) (Entry, error)) (uuid.UUID, error)
	Stock(ctx context.Context, tenantID uuid.UUID) ([]Holding, error)
	// Entries lists the newest entries first.
	Entries(ctx context.Context, tenantID uuid.UUID, limit int) ([]Entry, error)
	// CompanyChanges lists, oldest first, how each entry changed what is owed to a company.
	CompanyChanges(ctx context.Context, tenantID, companyID uuid.UUID) ([]StatementLine, error)
}

// StatementLine is one entry on a company's account.
type StatementLine struct {
	EntryID   uuid.UUID
	Date      time.Time
	Kind      Kind
	Reference string
	// Change is what the entry added to the amount owed.
	Change string
	// Balance is the amount owed after it; negative means paid ahead.
	Balance string
}

var money = regexp.MustCompile(`^(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?$`)

func amount(field, text string) (*big.Rat, error) {
	if !money.MatchString(text) {
		return nil, fmt.Errorf("%w: %s must be an amount of money", ErrInvalid, field)
	}
	n, _ := new(big.Rat).SetString(text)
	return n, nil
}

func text(n *big.Rat) string { return n.FloatString(4) }

// round keeps four places, so that sums of stored values are exact.
func round(n *big.Rat) *big.Rat {
	r, _ := new(big.Rat).SetString(text(n))
	return r
}

func neg(n *big.Rat) *big.Rat    { return new(big.Rat).Neg(n) }
func add(a, b *big.Rat) *big.Rat { return new(big.Rat).Add(a, b) }
func sub(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }

type side struct {
	account string
	value   *big.Rat
}

// lines drops the empty sides of an entry.
func lines(company uuid.UUID, sides ...side) []Line {
	out := []Line{}
	for _, v := range sides {
		if v.value.Sign() == 0 {
			continue
		}
		l := Line{Account: v.account, Amount: text(v.value)}
		if v.account == CompanyPayable {
			l.CompanyID = company
		}
		out = append(out, l)
	}
	return out
}

func clean(s string) string { return strings.TrimSpace(s) }
