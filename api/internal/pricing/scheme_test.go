package pricing

import (
	"reflect"
	"testing"
	"time"
)

func TestMakeQuote(t *testing.T) {
	t.Parallel()
	day := func(d int) time.Time { return time.Date(2027, 1, d, 0, 0, 0, 0, time.UTC) }
	offers := []Scheme{
		{Name: "carton price", MinQuantity: 12, UnitPrice: "9", FundedBy: ByCompany, From: day(1), To: day(31)},
		{Name: "worse price", MinQuantity: 12, UnitPrice: "9.5", FundedBy: ByCompany, From: day(1), To: day(31)},
		{Name: "scratch card", MinQuantity: 10, CashOff: "5", FundedBy: ByDistributor, From: day(5), To: day(10)},
		{Name: "too generous", MinQuantity: 100, CashOff: "5000", FundedBy: ByDistributor, From: day(1), To: day(31)},
	}
	for _, tt := range []struct {
		name     string
		quantity int
		day      int
		want     Quote
	}{
		{name: "below every offer", quantity: 9, day: 6, want: Quote{9, "90.00", "90.00", []Applied{}}},
		{name: "cash off each ten", quantity: 20, day: 10, want: Quote{20, "200.00", "170.00", []Applied{
			{"carton price", "20.00", ByCompany}, {"scratch card", "10.00", ByDistributor},
		}}},
		{name: "cash offer over", quantity: 12, day: 11, want: Quote{12, "120.00", "108.00", []Applied{
			{"carton price", "12.00", ByCompany},
		}}},
		{name: "never below zero", quantity: 100, day: 2, want: Quote{100, "1000.00", "0.00", []Applied{
			{"carton price", "100.00", ByCompany}, {"too generous", "900.00", ByDistributor},
		}}},
	} {
		got, err := MakeQuote("10", tt.quantity, offers, day(tt.day))
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: got %+v %v, want %+v", tt.name, got, err, tt.want)
		}
	}
}
