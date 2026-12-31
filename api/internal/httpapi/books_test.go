package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
)

type shopFloor struct {
	server
	tenant, token, company, godown, spare, product string
}

func newFloor(t *testing.T) shopFloor {
	t.Helper()
	s := newServer(t, nil)
	tenant := s.value(`SELECT id::text FROM tenants`)
	owner := s.token(phone)
	company := s.create(tenant, owner, "/companies", map[string]any{"name": "One", "active": true})
	return shopFloor{
		server: s, tenant: tenant, token: owner, company: company,
		godown: s.create(tenant, owner, "/godowns", map[string]any{"name": "Main", "active": true}),
		spare:  s.create(tenant, owner, "/godowns", map[string]any{"name": "Spare", "active": true}),
		product: s.create(tenant, owner, "/products", map[string]any{
			"company_id": company, "name": "Soap", "pack_name": "carton", "pack_size": 12, "active": true,
		}),
	}
}

func (f shopFloor) post(path string, body map[string]any) response {
	f.t.Helper()
	return f.send(f.tenant, f.token, http.MethodPost, path, body)
}

func (f shopFloor) purchase(reference, total string, quantity, free, damaged int, cost string) map[string]any {
	return map[string]any{
		"company_id": f.company, "godown_id": f.godown, "reference": reference, "invoice_total": total,
		"lines": []any{map[string]any{
			"product_id": f.product, "quantity": quantity, "free": free, "damaged": damaged, "unit_cost": cost,
		}},
	}
}

// stock returns quantity and value by godown and bucket.
func (f shopFloor) stock() map[string][2]any {
	f.t.Helper()
	out := map[string][2]any{}
	for _, v := range f.items(f.tenant, f.token, "/stock") {
		m := v.(map[string]any)
		key := m["bucket"].(string)
		if m["godown_id"] == f.spare {
			key = "spare " + key
		}
		out[key] = [2]any{m["quantity"], m["value"]}
	}
	return out
}

func (f shopFloor) balance() any {
	f.t.Helper()
	lines := f.items(f.tenant, f.token, "/companies/"+f.company+"/statement")
	if len(lines) == 0 {
		return "0.0000"
	}
	return lines[len(lines)-1].(map[string]any)["balance"]
}

func TestPurchaseStockAndAccount(t *testing.T) {
	f := newFloor(t)

	// 120 billed at 10, 12 free, 6 damaged; the invoice is 0.50 more than the lines.
	bought := want(t, f.post("/purchases", f.purchase("INV-1", "1200.50", 120, 12, 6, "10")), http.StatusCreated).body["id"].(string)
	got := f.stock()
	if got["saleable"] != [2]any{126.0, "1145.4545"} || got["damaged"] != [2]any{6.0, "54.5455"} {
		t.Fatalf("stock = %v", got)
	}
	if f.balance() != "1200.5000" {
		t.Fatalf("owed %v", f.balance())
	}
	want(t, f.post("/purchases", f.purchase("inv-1", "10", 1, 0, 0, "10")), http.StatusConflict)

	want(t, f.post("/payments", map[string]any{"company_id": f.company, "from": "bank", "amount": "1000"}), http.StatusCreated)
	if f.balance() != "200.5000" {
		t.Fatalf("after payment %v", f.balance())
	}

	// Send the damaged pieces back for 50: they leave at average cost.
	want(t, f.post("/purchase-returns", map[string]any{
		"company_id": f.company, "godown_id": f.godown, "credit": "50",
		"lines": []any{map[string]any{"product_id": f.product, "bucket": "damaged", "quantity": 6}},
	}), http.StatusCreated)
	if _, left := f.stock()["damaged"]; left || f.balance() != "150.5000" {
		t.Fatalf("after return %v %v", f.balance(), f.stock())
	}

	move := map[string]any{
		"product_id": f.product, "from_godown_id": f.godown, "from_bucket": "saleable",
		"to_godown_id": f.spare, "to_bucket": "saleable", "quantity": 26,
	}
	want(t, f.post("/stock-moves", move), http.StatusCreated)
	move["quantity"] = 101
	want(t, f.post("/stock-moves", move), http.StatusConflict)

	// Writing off every spare piece.
	want(t, f.post("/stock-adjustments", map[string]any{
		"product_id": f.product, "godown_id": f.spare, "bucket": "saleable", "change": -26, "reason": "flood",
	}), http.StatusCreated)
	if got := f.stock(); got["saleable"][0] != 100.0 || len(got) != 1 {
		t.Fatalf("after write-off %v", got)
	}

	// The purchase cannot be undone while its goods are gone.
	undo := map[string]any{"reason": "entered twice"}
	want(t, f.post("/documents/"+bought+"/reverse", undo), http.StatusConflict)

	// Every entry balances, and stock value equals the inventory account.
	if n := f.value(`SELECT count(*)::text FROM (SELECT 1 FROM journal_lines GROUP BY entry_id HAVING sum(amount) <> 0) x`); n != "0" {
		t.Fatalf("%s entries do not balance", n)
	}
	if diff := f.value(`SELECT ((SELECT sum(cost) FROM stock_movements) -
		(SELECT sum(amount) FROM journal_lines WHERE account = 'inventory'))::text`); diff != "0.0000" {
		t.Fatalf("stock and ledger differ by %s", diff)
	}
}

func TestReversalRestoresEverything(t *testing.T) {
	f := newFloor(t)
	id := want(t, f.post("/purchases", f.purchase("A", "100", 10, 0, 0, "10")), http.StatusCreated).body["id"].(string)
	want(t, f.post("/documents/"+id+"/reverse", map[string]any{"reason": "wrong"}), http.StatusCreated)
	if len(f.stock()) != 0 || f.balance() != "0.0000" {
		t.Fatalf("left over: %v %v", f.stock(), f.balance())
	}
	want(t, f.post("/documents/"+id+"/reverse", map[string]any{"reason": "again"}), http.StatusConflict)
	// The invoice number is free again.
	want(t, f.post("/purchases", f.purchase("A", "100", 10, 0, 0, "10")), http.StatusCreated)
}

func TestBooksStayWithTheirDistributor(t *testing.T) {
	f := newFloor(t)
	beta := f.addTenant("Beta")
	f.join(beta, "+8801700000001", "owner")
	id := want(t, f.post("/purchases", f.purchase("A", "100", 10, 0, 0, "10")), http.StatusCreated).body["id"].(string)

	for _, path := range []string{"/stock", "/documents", "/companies/" + f.company + "/statement"} {
		if n := len(f.items(beta, f.token, path)); n != 0 {
			t.Errorf("Beta sees %d rows of %s", n, path)
		}
	}
	want(t, f.send(beta, f.token, http.MethodPost, "/documents/"+id+"/reverse",
		map[string]any{"reason": "x"}), http.StatusNotFound)
	want(t, f.send(beta, f.token, http.MethodPost, "/payments",
		map[string]any{"company_id": f.company, "from": "cash", "amount": "1"}), http.StatusUnprocessableEntity)

	// A godown keeper sees quantities, not values, and cannot write off.
	f.addUser("Keeper", "+8801700000004")
	f.join(f.tenant, "+8801700000004", "godown")
	keeper := f.server.token("01700000004")
	line := f.items(f.tenant, keeper, "/stock")[0].(map[string]any)
	if _, leaked := line["value"]; leaked || line["quantity"] != 10.0 {
		t.Fatalf("keeper sees %v", line)
	}
	want(t, f.send(f.tenant, keeper, http.MethodPost, "/stock-adjustments", map[string]any{
		"product_id": f.product, "godown_id": f.godown, "bucket": "saleable", "change": -1, "reason": "x",
	}), http.StatusForbidden)
}

// Even the schema owner cannot store an entry that does not balance.
func TestDatabaseRefusesAnUnbalancedEntry(t *testing.T) {
	f := newFloor(t)
	conn, err := pgx.Connect(t.Context(), f.ownerURL)
	must(t, err)
	defer func() { _ = conn.Close(t.Context()) }()
	_, err = conn.Exec(t.Context(), `
		WITH e AS (
			INSERT INTO journal_entries (tenant_id, entry_date, kind, created_by)
			SELECT t.id, current_date, 'x', u.id FROM tenants t, users u LIMIT 1 RETURNING id, tenant_id
		)
		INSERT INTO journal_lines (tenant_id, entry_id, account, amount) SELECT tenant_id, id, 'cash', 1 FROM e`)
	if err == nil {
		t.Fatal("an unbalanced entry was stored")
	}
}
