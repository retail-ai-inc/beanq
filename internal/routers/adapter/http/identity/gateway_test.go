package identity

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

type userStub struct {
	domain.UserGateway
	patch domain.EditUser
}

func (s *userStub) Edit(_ context.Context, _ string, v domain.EditUser) (int64, error) {
	s.patch = v
	return 1, nil
}

type roleStub struct {
	domain.RoleGateway
	created domain.CreateRole
}

func (s *roleStub) Add(_ context.Context, v domain.CreateRole) error { s.created = v; return nil }

type tenantStub struct {
	domain.TenantGateway
	path string
}

func (s *tenantStub) Edit(_ context.Context, id string, _ domain.Tenant) error {
	s.path = id
	return nil
}

func TestIndependentGateways(t *testing.T) {
	users, roles, tenants := new(userStub), new(roleStub), new(tenantStub)
	for _, tc := range []struct {
		method, id, body string
		handle           http.HandlerFunc
	}{
		{http.MethodPatch, "0123456789abcdef01234567", `{"active":0,"detail":""}`, NewUser(users, ui.Ui{}).Edit},
		{http.MethodPost, "", `{"name":"viewer","roles":[3]}`, NewRole(roles).Add},
		{http.MethodPatch, "shop-01", `{"id":"other","code":"one"}`, NewTenants(tenants).Edit},
	} {
		r := httptest.NewRequestWithContext(context.Background(), tc.method, "/", strings.NewReader(tc.body))
		r.SetPathValue("id", tc.id)
		w := httptest.NewRecorder()
		tc.handle(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("%s %s: %d", tc.method, tc.id, w.Code)
		}
	}
	p := users.patch
	if p.Active == nil || *p.Active != 0 || p.Detail == nil || *p.Detail != "" || p.Password != nil {
		t.Fatal("lost explicit zero or omitted field")
	}
	if roles.created.Name != "viewer" || len(roles.created.Roles) != 1 || roles.created.Roles[0] != 3 {
		t.Fatal("incorrect role")
	}
	if tenants.path != "shop-01" {
		t.Fatal("tenant update did not use the path ID")
	}
}
