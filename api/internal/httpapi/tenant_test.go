package httpapi_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// addTenant creates a second distributor and returns its id.
func (s server) addTenant(name string) string {
	s.t.Helper()
	return s.value(`INSERT INTO tenants (name) VALUES ($1) RETURNING id::text`, name)
}

func (s server) join(tenantID, phone, role string) {
	s.t.Helper()
	s.value(`INSERT INTO memberships (tenant_id, user_id, role)
		SELECT $1, id, $3 FROM users WHERE phone = $2 RETURNING role`, tenantID, phone, role)
}

// addUser creates a user with the same password as the owner.
func (s server) addUser(name, phone string) {
	s.t.Helper()
	s.value(`INSERT INTO users (name, phone, password_hash)
		SELECT $1, $2, password_hash FROM users WHERE phone = '+8801700000001' RETURNING name`, name, phone)
}

func (s server) token(phone string) string {
	s.t.Helper()
	return want(s.t, s.login(phone, password), http.StatusOK).body["access_token"].(string)
}

func names(t *testing.T, res response) []string {
	t.Helper()
	var out []string
	for _, m := range want(t, res, http.StatusOK).body["members"].([]any) {
		out = append(out, m.(map[string]any)["name"].(string))
	}
	return out
}

func TestRolesLimitWhatAMemberMayDo(t *testing.T) {
	s := newServer(t, nil)
	alpha := s.value(`SELECT id::text FROM tenants`)
	s.addUser("Field Rep", "+8801700000002")
	s.join(alpha, "+8801700000002", "sr")
	owner, rep := s.token(phone), s.token("01700000002")

	got := want(t, s.in(alpha, "/tenant", owner), http.StatusOK)
	if got.body["name"] != "Alpha" || len(got.body["permissions"].([]any)) < 7 {
		t.Fatalf("owner sees %v", got.body)
	}
	got = want(t, s.in(alpha, "/tenant", rep), http.StatusOK)
	if p := got.body["permissions"].([]any); slices.Contains(p, any("members.read")) {
		t.Fatalf("rep sees %v", p)
	}
	want(t, s.in(alpha, "/members", rep), http.StatusForbidden)

	s.value(`INSERT INTO role_permissions (tenant_id, role, permission, allowed)
		VALUES ($1, 'sr', 'members.read', true) RETURNING role`, alpha)
	if n := names(t, s.in(alpha, "/members", rep)); !slices.Equal(n, []string{"Field Rep", "Test Owner"}) {
		t.Fatalf("members = %v", n)
	}

	s.sql(`UPDATE users SET disabled_at = now() WHERE phone = '+8801700000002'`)
	want(t, s.in(alpha, "/tenant", rep), http.StatusForbidden)
}

func TestTenantRequestsStayInTheSelectedTenant(t *testing.T) {
	s := newServer(t, nil)
	alpha := s.value(`SELECT id::text FROM tenants`)
	beta := s.addTenant("Beta")
	s.addUser("Beta Only", "+8801700000003")
	s.join(beta, "+8801700000003", "owner")
	// The owner of Alpha also works for Beta: the hardest case for isolation.
	s.join(beta, "+8801700000001", "accountant")
	owner, outsider := s.token(phone), s.token("01700000003")

	if n := names(t, s.in(alpha, "/members", owner)); !slices.Equal(n, []string{"Test Owner"}) {
		t.Fatalf("Alpha's members = %v", n)
	}
	members := want(t, s.in(alpha, "/members", owner), http.StatusOK).body["members"].([]any)
	if roles := members[0].(map[string]any)["roles"].([]any); len(roles) != 1 || roles[0] != "owner" {
		t.Fatalf("roles from another tenant leaked: %v", roles)
	}
	want(t, s.in(alpha, "/tenant", outsider), http.StatusForbidden)
	want(t, s.in(uuid.NewString(), "/tenant", owner), http.StatusForbidden)
	want(t, s.in("not-a-uuid", "/tenant", owner), http.StatusUnprocessableEntity)
	want(t, s.in(alpha, "/tenant", ""), http.StatusUnauthorized)

	s.sql(`UPDATE tenants SET status = 'suspended' WHERE name = 'Alpha'`)
	want(t, s.in(alpha, "/tenant", owner), http.StatusForbidden)
}
