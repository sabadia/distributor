package httpapi_test

import (
	"net/http"
	"testing"
)

func (s server) set(tenantID, token, key, value, from string) response {
	s.t.Helper()
	s.tenant = tenantID
	body := map[string]any{"value": value}
	if from != "" {
		body["effective_from"] = from
	}
	return s.call(http.MethodPut, "/settings/"+key, token, body)
}

func (s server) setting(tenantID, token, key string) map[string]any {
	s.t.Helper()
	for _, item := range want(s.t, s.in(tenantID, "/settings", token), http.StatusOK).body["settings"].([]any) {
		if m := item.(map[string]any); m["key"] == key {
			return m
		}
	}
	s.t.Fatalf("no setting %s", key)
	return nil
}

func TestSettings(t *testing.T) {
	s := newServer(t, nil)
	alpha := s.value(`SELECT id::text FROM tenants`)
	beta := s.addTenant("Beta")
	s.join(beta, "+8801700000001", "owner")
	s.addUser("Field Rep", "+8801700000002")
	s.join(alpha, "+8801700000002", "sr")
	owner, rep := s.token(phone), s.token("01700000002")
	const key = "pricing.markup_percent"

	want(t, s.set(alpha, owner, key, "5.75", ""), http.StatusNoContent)
	want(t, s.set(alpha, owner, key, "9", "2999-01-01"), http.StatusNoContent)
	if got := s.setting(alpha, owner, key); got["value"] != "5.75" || got["changed"] != true {
		t.Fatalf("today's value: %v", got)
	}
	if got := s.setting(beta, owner, key); got["value"] != "0" || got["changed"] != false {
		t.Fatalf("another tenant's change leaked: %v", got)
	}
	history := want(t, s.in(alpha, "/settings/"+key+"/changes", owner), http.StatusOK).body["changes"].([]any)
	if len(history) != 2 {
		t.Fatalf("history = %v", history)
	}

	want(t, s.set(alpha, owner, key, "", ""), http.StatusNoContent)
	if got := s.setting(alpha, owner, key); got["value"] != "0" || got["changed"] != false {
		t.Fatalf("back to default: %v", got)
	}

	want(t, s.set(alpha, owner, key, "101", ""), http.StatusUnprocessableEntity)
	want(t, s.set(alpha, owner, key, "1", "2000-01-01"), http.StatusUnprocessableEntity)
	want(t, s.set(alpha, owner, "no.such", "1", ""), http.StatusNotFound)
	want(t, s.set(alpha, rep, key, "1", ""), http.StatusForbidden)
	want(t, s.in(alpha, "/settings", rep), http.StatusForbidden)
}
