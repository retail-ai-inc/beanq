package workflow

import (
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
)

import "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"

func WorkflowRoutes(workflow *WorkFlow) routing.RouteGroup {
	return func(router *routing.Router) {
		router.Protected("GET /api/v1/workflows", identity.PermissionWorkflowRead, workflow.List)
		router.Protected("DELETE /api/v1/workflows/{id}", identity.PermissionWorkflowDelete, workflow.Delete)
	}
}
