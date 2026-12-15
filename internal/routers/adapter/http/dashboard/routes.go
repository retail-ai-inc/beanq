package dashboard

import (
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

func DashboardRoutes(dashboard *Dashboard, pod *Pod) routing.RouteGroup {
	return func(router *routing.Router) {
		router.Protected("GET /api/v1/dashboard", identity.PermissionHome, dashboard.Total, middleware.RequireStorage(dashboard.history != nil))
		router.Protected("GET /api/v1/dashboard/metrics", identity.PermissionHome, dashboard.Metrics)
		router.Stream("GET /api/v1/dashboard/stream", identity.PermissionHome, "dashboard", dashboard.Info)
		router.Stream("GET /api/v1/dashboard/pods/stream", identity.PermissionHome, "pods", dashboard.Pods)
		router.Protected("GET /api/v1/nodes", identity.PermissionRedisInfo, dashboard.Nodes)
		router.Protected("GET /api/v1/pods", identity.PermissionHome, pod.List)
	}
}
