package identity

import (
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

func AdministrationRoutes(user *User, role *Role, tenant *Tenants) routing.RouteGroup {
	userStorage := middleware.RequireStorage(user.gateway != nil)
	roleStorage := middleware.RequireStorage(role.gateway != nil)
	tenantStorage := middleware.RequireStorage(tenant.gateway != nil)
	return func(router *routing.Router) {
		router.Protected("GET /api/v1/users", identity.PermissionUserRead, user.List, userStorage)
		router.Protected("POST /api/v1/users", identity.PermissionUserAdd, user.Add, userStorage)
		router.Protected("PATCH /api/v1/users/{id}", identity.PermissionUserEdit, user.Edit, userStorage)
		router.Protected("DELETE /api/v1/users/{id}", identity.PermissionUserDelete, user.Delete, userStorage)
		router.Account("POST /api/v1/users/check-password", user.Check)
		router.Protected("GET /api/v1/roles", identity.PermissionRoleRead, role.List, roleStorage)
		router.Protected("POST /api/v1/roles", identity.PermissionRoleAdd, role.Add, roleStorage)
		router.Protected("PATCH /api/v1/roles/{id}", identity.PermissionRoleEdit, role.Edit, roleStorage)
		router.Protected("DELETE /api/v1/roles/{id}", identity.PermissionRoleDelete, role.Delete, roleStorage)
		router.Protected("GET /api/v1/tenants", identity.PermissionTenantRead, tenant.List, tenantStorage)
		router.Protected("GET /api/v1/tenants/{id}", identity.PermissionTenantRead, tenant.Get, tenantStorage)
		router.Protected("POST /api/v1/tenants", identity.PermissionTenantAdd, tenant.Add, tenantStorage)
		router.Protected("PATCH /api/v1/tenants/{id}", identity.PermissionTenantEdit, tenant.Edit, tenantStorage)
		router.Protected("DELETE /api/v1/tenants/{id}", identity.PermissionTenantDelete, tenant.Delete, tenantStorage)
	}
}
