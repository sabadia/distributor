package httpapi_test

import (
	"net/http"
	"testing"
)

func TestPlaces(t *testing.T) {
	s := newServer(t, nil)
	alpha := s.value(`SELECT id::text FROM tenants`)
	beta := s.addTenant("Beta")
	s.join(beta, "+8801700000001", "owner")
	s.addUser("Field Rep", "+8801700000002")
	s.join(alpha, "+8801700000002", "sr")
	owner, rep := s.token(phone), s.token("01700000002")
	named := func(name string) map[string]any { return map[string]any{"name": name, "active": true} }

	territory := s.create(alpha, owner, "/areas", named("Territory"))
	area := s.create(alpha, owner, "/areas", map[string]any{"name": "Area", "parent_id": territory, "active": true})
	route := s.create(alpha, owner, "/routes", map[string]any{
		"area_id": area, "name": "North", "weekdays": []string{"thursday", "monday"}, "active": true,
	})
	member := s.create(alpha, owner, "/staff", map[string]any{"name": "R", "designation": "SR", "active": true})
	s.create(alpha, owner, "/vehicles", named("Van 1"))
	s.create(alpha, owner, "/godowns", named("Main"))

	// A sales rep adds shops, and nothing else.
	shop := s.create(alpha, rep, "/shops", map[string]any{"route_id": route, "name": "Corner Store", "active": true})
	want(t, s.send(alpha, rep, http.MethodPut, "/shops/"+shop,
		map[string]any{"route_id": route, "name": "Corner Store 2", "phone": "01800000000", "active": true}), http.StatusOK)
	want(t, s.send(alpha, rep, http.MethodPost, "/vehicles", named("Van 2")), http.StatusForbidden)

	for _, path := range []string{"/areas", "/routes", "/shops", "/staff", "/vehicles", "/godowns"} {
		if len(s.items(alpha, owner, path)) == 0 || len(s.items(beta, owner, path)) != 0 {
			t.Errorf("%s: Alpha must see its own records and Beta none", path)
		}
	}
	// Beta cannot hang anything off Alpha's records.
	want(t, s.send(beta, owner, http.MethodPost, "/shops",
		map[string]any{"route_id": route, "name": "X", "active": true}), http.StatusUnprocessableEntity)
	want(t, s.send(beta, owner, http.MethodPost, "/areas",
		map[string]any{"parent_id": territory, "name": "X", "active": true}), http.StatusUnprocessableEntity)

	rule := func(tenant string, body map[string]any) response {
		body["value"] = "false"
		return s.send(tenant, owner, http.MethodPut, "/settings/credit.allowed", body)
	}
	want(t, rule(alpha, map[string]any{"route_id": route}), http.StatusNoContent)
	want(t, rule(alpha, map[string]any{"staff_id": member}), http.StatusNoContent)
	want(t, rule(beta, map[string]any{"route_id": route}), http.StatusNotFound)
	want(t, rule(alpha, map[string]any{"route_id": route, "staff_id": member}), http.StatusUnprocessableEntity)
}
