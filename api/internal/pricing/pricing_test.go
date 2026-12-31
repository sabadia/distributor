package pricing

import (
	"encoding/csv"
	"errors"
	"math/big"
	"os"
	"strconv"
	"testing"
)

func terms(change func(*Terms)) Terms {
	t := Terms{
		Method: TradePrice, PackSize: 1, CompanyDiscount: "0", Markup: "0", Commission: "0",
		VAT: "0", CollectedTax: "0", SalePriceDecimals: 2,
	}
	change(&t)
	return t
}

// The numbers are invented; only the shape of each method is real.
func TestCalculate(t *testing.T) {
	t.Parallel()
	markup := terms(func(v *Terms) {
		v.Method, v.PackSize, v.CompanyDiscount, v.Markup, v.VAT, v.CollectedTax = Markup, 12, "7", "5.75", "15", "0.25"
	})
	commission := terms(func(v *Terms) { v.Method, v.Commission = CommissionOff, "5" })
	for _, tt := range []struct {
		name  string
		rate  Rate
		terms Terms
		want  Price
	}{
		{
			name: "markup on a pack", rate: Rate{Amount: "1200", Per: Pack, CashOff: "0"}, terms: markup,
			// 100 a piece: shop 105.75; cost 100 x 0.93 x 1.0025; VAT 93 x 15/115.
			want: Price{Sale: "105.75", Cost: "93.2325", CostVAT: "12.1304", Margin: "12.5175"},
		},
		{
			name: "one free in thirteen, then cash off", terms: commission,
			rate: Rate{Amount: "130", Per: Piece, CashOff: "5", Buy: 12, Free: 1},
			want: Price{Sale: "115.00", Cost: "109.2500", CostVAT: "0.0000", Margin: "5.7500"},
		},
		{
			name: "a fixed shop price leaves the cost alone", terms: markup,
			rate: Rate{Amount: "1200", Per: Pack, CashOff: "0", ShopPrice: "106"},
			want: Price{Sale: "106.00", Cost: "93.2325", CostVAT: "12.1304", Margin: "12.7675"},
		},
		{
			name: "half rounds up", rate: Rate{Amount: "0.125", Per: Piece, CashOff: "0"}, terms: terms(func(*Terms) {}),
			want: Price{Sale: "0.13", Cost: "0.1250", CostVAT: "0.0000", Margin: "0.0050"},
		},
	} {
		got, err := Calculate(tt.rate, tt.terms)
		if err != nil || got != tt.want {
			t.Errorf("%s: got %+v %v, want %+v", tt.name, got, err, tt.want)
		}
	}
}

func TestBadRates(t *testing.T) {
	t.Parallel()
	for _, r := range []Rate{
		{Amount: "0", Per: Piece, CashOff: "0"},
		{Amount: "-1", Per: Piece, CashOff: "0"},
		{Amount: "1/3", Per: Piece, CashOff: "0"},
		{Amount: "10", Per: "dozen", CashOff: "0"},
		{Amount: "10", Per: Piece, CashOff: "0", Free: 1},
		{Amount: "10", Per: Piece, CashOff: "11"},
	} {
		if _, err := Calculate(r, terms(func(*Terms) {})); !errors.Is(err, ErrInvalid) {
			t.Errorf("%+v accepted: %v", r, err)
		}
	}
}

// Checks the engine against a real price sheet that is never committed.
// PRICE_CASES names a CSV of: id, method, pack size, rate, per, cash off, buy,
// free, discount, markup, commission, VAT, tax, shop price, cost (may be empty).
func TestLocalPriceSheet(t *testing.T) {
	path := os.Getenv("PRICE_CASES")
	if path == "" {
		t.Skip("PRICE_CASES is not set")
	}
	file, err := os.Open(path) //nolint:gosec // a file the developer names
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	near := func(a, b string) bool {
		x, _ := new(big.Rat).SetString(a)
		y, ok := new(big.Rat).SetString(b)
		return ok && new(big.Rat).Abs(new(big.Rat).Sub(x, y)).Cmp(big.NewRat(1, 100)) <= 0
	}
	sales, costs := map[Method][2]int{}, map[Method][2]int{}
	count := func(m map[Method][2]int, method Method, ok bool) {
		c := m[method]
		if ok {
			c[0]++
		}
		c[1]++
		m[method] = c
	}
	for _, row := range rows {
		whole := func(i int) int { n, _ := strconv.Atoi(row[i]); return n }
		method := Method(row[1])
		got, err := Calculate(
			Rate{Amount: row[3], Per: Unit(row[4]), CashOff: row[5], Buy: whole(6), Free: whole(7)},
			Terms{
				Method: method, PackSize: whole(2), CompanyDiscount: row[8], Markup: row[9], Commission: row[10],
				VAT: row[11], CollectedTax: row[12], SalePriceDecimals: 2,
			})
		if err != nil {
			t.Errorf("%s: %v", row[0], err)
			continue
		}
		ok := near(got.Sale, row[13])
		count(sales, method, ok)
		if !ok {
			t.Logf("%s shop price: sheet %s, engine %s", row[0], row[13], got.Sale)
		}
		if row[14] != "" {
			ok = near(got.Cost, row[14])
			count(costs, method, ok)
			if !ok {
				t.Logf("%s cost: sheet %s, engine %s", row[0], row[14], got.Cost)
			}
		}
	}
	t.Logf("matched/total shop prices %v, costs %v", sales, costs)
}
