package queue

import (
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
)

import "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"

func QueuesRoutes(queue *Queue) routing.RouteGroup {
	return func(router *routing.Router) {
		router.Protected("GET /api/v1/schedules", identity.PermissionSchedule, queue.Schedules)
		router.Protected("GET /api/v1/queues", identity.PermissionQueue, queue.List)
		router.Stream("GET /api/v1/queues/{id}/stream", identity.PermissionQueue, "queue_detail", queue.Detail)
	}
}
