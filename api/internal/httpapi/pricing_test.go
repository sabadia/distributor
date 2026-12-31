package httpapi_test

import (
	"net/http"
	"testing"
)

func (s server) prices(tenantID, token string) []any {
	s.t.Helper()
	return want(s.t, s.in(tenantID, "/prices", token), http.StatusOK).body["prices"].([]any)
}

func TestPricing(t *testing.T) {
	s := newServer(t, nil)
	alpha := s.value(`SELECT id::text FROM tenants`)
	beta := s.addTenant("Beta")
	s.join(beta, "+8801700000001", "owner")
	s.addUser("Field Rep", "+8801700000002")
	s.join(alpha, "+8801700000002", "sr")
	owner, rep := s.token(phone), s.token("01700000002")

	company := s.create(alpha, owner, "/companies", map[string]any{"name": "One", "active": true})
	product := s.create(alpha, owner, "/products", map[string]any{
		"company_id": company, "name": "Soap", "pack_name": "carton", "pack_size": 12, "active": true,
	})
	rates := "/products/" + product + "/rates"
	rule := func(key, value string, place map[string]any) response {
		body := map[string]any{"value": value}
		for k, v := range place {
			body[k] = v
		}
		return s.send(alpha, owner, http.MethodPut, "/settings/"+key, body)
	}
	forCompany := map[string]any{"company_id": company}
	want(t, rule("pricing.method", "markup", forCompany), http.StatusNoContent)
	want(t, rule("pricing.markup_percent", "5", forCompany), http.StatusNoContent)
	want(t, rule("pricing.company_discount_percent", "10", forCompany), http.StatusNoContent)

	rate := map[string]any{"amount": "1200", "per": "pack"}
	want(t, s.send(alpha, owner, http.MethodPost, rates, rate), http.StatusNoContent)
	line := s.prices(alpha, owner)[0].(map[string]any)
	costs := line["costs"].(map[string]any)
	if line["shop_price"] != "105.00" || costs["cost"] != "90.0000" || costs["margin"] != "15.0000" {
		t.Fatalf("price = %v", line)
	}

	// A product's own rule wins over its company's.
	want(t, rule("pricing.markup_percent", "8", map[string]any{"product_id": product}), http.StatusNoContent)
	if line := s.prices(alpha, owner)[0].(map[string]any); line["shop_price"] != "108.00" {
		t.Fatalf("product override ignored: %v", line)
	}

	// A rate for later does not change today.
	want(t, s.send(alpha, owner, http.MethodPost, rates,
		map[string]any{"amount": "2400", "per": "pack", "effective_from": "2999-01-01"}), http.StatusNoContent)
	if line := s.prices(alpha, owner)[0].(map[string]any); line["shop_price"] != "108.00" {
		t.Fatalf("future rate applied early: %v", line)
	}
	if later := want(t, s.in(alpha, "/prices?date=2999-01-02", owner), http.StatusOK).body["prices"].([]any); //
	later[0].(map[string]any)["shop_price"] != "216.00" {
		t.Fatalf("on the later day: %v", later)
	}

	// Field staff see the shop price and nothing about cost.
	seen := s.prices(alpha, rep)[0].(map[string]any)
	if _, leaked := seen["costs"]; leaked || seen["shop_price"] != "108.00" {
		t.Fatalf("rep sees %v", seen)
	}
	want(t, s.in(alpha, rates, rep), http.StatusForbidden)
	want(t, s.send(alpha, rep, http.MethodPost, rates, rate), http.StatusForbidden)

	// Another tenant cannot price, read or configure this product.
	if n := len(s.prices(beta, owner)); n != 0 {
		t.Fatalf("Beta sees %d prices", n)
	}
	want(t, s.send(beta, owner, http.MethodPost, rates, rate), http.StatusNotFound)
	want(t, s.in(beta, rates, owner), http.StatusNotFound)
	want(t, s.send(beta, owner, http.MethodPut, "/settings/pricing.method",
		map[string]any{"value": "markup", "company_id": company}), http.StatusNotFound)

	want(t, rule("delivery.same_day", "false", forCompany), http.StatusUnprocessableEntity)
	want(t, s.send(alpha, owner, http.MethodPost, rates,
		map[string]any{"amount": "10", "per": "piece", "effective_from": "2000-01-01"}), http.StatusUnprocessableEntity)
}

func TestSchemes(t *testing.T) {
	s := newServer(t, nil)
	alpha := s.value(`SELECT id::text FROM tenants`)
	beta := s.addTenant("Beta")
	s.join(beta, "+8801700000001", "owner")
	owner := s.token(phone)
	company := s.create(alpha, owner, "/companies", map[string]any{"name": "One", "active": true})
	product := s.create(alpha, owner, "/products", map[string]any{
		"company_id": company, "name": "Soap", "pack_name": "carton", "pack_size": 12, "active": true,
	})
	quote := "/quote?quantity=24&product_id=" + product
	want(t, s.in(alpha, quote, owner), http.StatusNotFound)
	want(t, s.send(alpha, owner, http.MethodPost, "/products/"+product+"/rates",
		map[string]any{"amount": "10", "per": "piece"}), http.StatusNoContent)

	offer := map[string]any{
		"product_id": product, "name": "Bulk", "min_quantity": 24, "unit_price": "9",
		"funded_by": "company", "to": "2999-01-01",
	}
	id := s.create(alpha, owner, "/schemes", offer)
	if got := want(t, s.in(alpha, quote, owner), http.StatusOK).body; got["gross"] != "240.00" || got["net"] != "216.00" {
		t.Fatalf("quote = %v", got)
	}
	if len(s.items(alpha, owner, "/schemes")) != 1 || len(s.items(beta, owner, "/schemes")) != 0 {
		t.Fatal("offers must stay with their distributor")
	}
	want(t, s.send(beta, owner, http.MethodPost, "/schemes", offer), http.StatusNotFound)
	want(t, s.send(beta, owner, http.MethodPost, "/schemes/"+id+"/end", map[string]any{}), http.StatusNotFound)

	yesterday := s.value(`SELECT ((now() AT TIME ZONE 'Asia/Dhaka')::date - 1)::text`)
	want(t, s.send(alpha, owner, http.MethodPost, "/schemes/"+id+"/end",
		map[string]any{"last_day": "2000-01-01"}), http.StatusUnprocessableEntity)
	want(t, s.send(alpha, owner, http.MethodPost, "/schemes/"+id+"/end",
		map[string]any{"last_day": yesterday}), http.StatusNoContent)
	if got := want(t, s.in(alpha, quote, owner), http.StatusOK).body; got["net"] != "240.00" {
		t.Fatalf("a stopped offer still applies: %v", got)
	}
}
