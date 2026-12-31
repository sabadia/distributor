package httpapi_test

import (
	"log/slog"
	"net/http"
	"regexp"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/sabadia/distributor/api/internal/httpapi"
)

func (s server) send(tenantID, token, method, path string, body map[string]any) response {
	s.t.Helper()
	s.tenant = tenantID
	return s.call(method, path, token, body)
}

func (s server) create(tenantID, token, path string, body map[string]any) string {
	s.t.Helper()
	return want(s.t, s.send(tenantID, token, http.MethodPost, path, body), http.StatusCreated).body["id"].(string)
}

// items lists a collection and checks that the contract describes every field sent.
func (s server) items(tenantID, token, path string) []any {
	s.t.Helper()
	items := want(s.t, s.in(tenantID, path, token), http.StatusOK).body["items"].([]any)
	described := s.itemProperties(path)
	for _, item := range items {
		for field := range item.(map[string]any) {
			if _, ok := described[field]; !ok {
				s.t.Errorf("%s: the contract does not describe %q", path, field)
			}
		}
	}
	return items
}

var anID = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

func (s server) itemProperties(path string) map[string]*huma.Schema {
	s.t.Helper()
	_, api := httpapi.New(slog.New(slog.DiscardHandler), nil)
	doc := api.OpenAPI()
	schemas := doc.Components.Schemas
	follow := func(schema *huma.Schema) *huma.Schema {
		if schema.Ref != "" {
			return schemas.SchemaFromRef(schema.Ref)
		}
		return schema
	}
	body := follow(doc.Paths[anID.ReplaceAllString(path, "{id}")].Get.Responses["200"].Content["application/json"].Schema)
	return follow(body.Properties["items"].Items).Properties
}

func TestCatalog(t *testing.T) {
	s := newServer(t, nil)
	alpha := s.value(`SELECT id::text FROM tenants`)
	beta := s.addTenant("Beta")
	s.join(beta, "+8801700000001", "owner")
	s.addUser("Field Rep", "+8801700000002")
	s.join(alpha, "+8801700000002", "sr")
	owner, rep := s.token(phone), s.token("01700000002")

	named := func(name string) map[string]any { return map[string]any{"name": name, "active": true} }
	one := s.create(alpha, owner, "/companies", named("  Company   One "))
	two := s.create(alpha, owner, "/companies", named("Company Two"))
	want(t, s.send(alpha, owner, http.MethodPost, "/companies", named("company one")), http.StatusConflict)
	if first := s.items(alpha, owner, "/companies")[0].(map[string]any); first["name"] != "Company One" {
		t.Fatalf("name not tidied: %v", first)
	}

	brand := s.create(alpha, owner, "/brands", map[string]any{"company_id": two, "name": "B", "active": true})
	group := s.create(alpha, owner, "/product-groups", map[string]any{"company_id": one, "name": "G", "active": true})
	product := map[string]any{
		"company_id": one, "group_id": group, "name": "Soap 30g", "code": "S30",
		"pack_name": "carton", "pack_size": 144, "weight_grams": "30.500", "active": true,
	}
	id := s.create(alpha, owner, "/products", product)
	got := s.items(alpha, rep, "/products")[0].(map[string]any)
	if got["id"] != id || got["weight_grams"] != "30.5" || got["group_id"] != group {
		t.Fatalf("product = %v", got)
	}

	// Another company's brand.
	product["name"], product["code"], product["brand_id"] = "Soap 75g", "S75", brand
	want(t, s.send(alpha, owner, http.MethodPost, "/products", product), http.StatusUnprocessableEntity)
	delete(product, "brand_id")

	// Another tenant sees nothing and can touch nothing.
	for _, path := range []string{"/companies", "/brands", "/product-groups", "/products"} {
		if n := len(s.items(beta, owner, path)); n != 0 {
			t.Errorf("Beta sees %d of Alpha's %s", n, path)
		}
	}
	want(t, s.send(beta, owner, http.MethodPut, "/companies/"+one, named("Taken")), http.StatusNotFound)
	want(t, s.send(beta, owner, http.MethodPost, "/brands",
		map[string]any{"company_id": one, "name": "X", "active": true}), http.StatusUnprocessableEntity)
	want(t, s.send(beta, owner, http.MethodPost, "/products", product), http.StatusUnprocessableEntity)

	want(t, s.send(alpha, rep, http.MethodPost, "/companies", named("Mine")), http.StatusForbidden)
	want(t, s.send(alpha, owner, http.MethodPut, "/companies/"+one, map[string]any{"name": "Company One", "active": false}), http.StatusOK)
}
