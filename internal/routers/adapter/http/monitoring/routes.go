package monitoring

import (
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

func LogsRoutes(log *Log) routing.RouteGroup {
	return func(router *routing.Router) {
		router.Protected("GET /api/v1/logs", identity.PermissionRedisLogRead, log.List)
		router.Protected("GET /api/v1/logs/{id}", identity.PermissionRedisLogRead, log.Detail)
		router.Protected("DELETE /api/v1/logs/{id}", identity.PermissionRedisLogDelete, log.Delete)
		router.Protected("POST /api/v1/logs/{id}/retry", identity.PermissionRedisLogRetry, log.Retry)
		router.Protected("GET /api/v1/operation-logs", identity.PermissionOperationRead, log.OptLogs, middleware.RequireStorage(log.mgo != nil))
		router.Protected("DELETE /api/v1/operation-logs/{id}", identity.PermissionOperationDelete, log.DelOptLog, middleware.RequireStorage(log.mgo != nil))
		router.Protected("GET /api/v1/workflow-logs", identity.PermissionWorkflowRead, log.WorkFlowLogs, middleware.RequireStorage(log.mgo != nil))
	}
}
