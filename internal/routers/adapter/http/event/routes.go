package event

import (
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

func EventsRoutes(eventLog *EventLog, dlq *Dlq) routing.RouteGroup {
	storage := middleware.RequireStorage(eventLog.service != nil && dlq.service != nil)
	return func(router *routing.Router) {
		router.Stream("GET /api/v1/events", identity.PermissionEventRead, "event_log", eventLog.List, storage)
		router.Protected("GET /api/v1/events/{id}", identity.PermissionEventRead, eventLog.Detail, storage)
		router.Protected("DELETE /api/v1/events/{id}", identity.PermissionEventDelete, eventLog.Delete, storage)
		router.Protected("PATCH /api/v1/events/{id}", identity.PermissionEventEdit, eventLog.Edit, storage)
		router.Protected("POST /api/v1/events/{id}/retry", identity.PermissionEventRetry, eventLog.Retry, storage)
		router.Protected("GET /api/v1/dead-letters", identity.PermissionDLQRead, dlq.List, storage)
		router.Protected("DELETE /api/v1/dead-letters/{id}", identity.PermissionDLQDelete, dlq.Delete, storage)
		router.Protected("POST /api/v1/dead-letters/{id}/retry", identity.PermissionDLQRetry, dlq.Retry, storage)
	}
}
