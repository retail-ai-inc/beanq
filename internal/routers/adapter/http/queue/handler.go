package queue

import (
	"context"
	"net/http"
	"time"

	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/sse"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/client/queue"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/cache"
)

type Queue struct {
	service  queue.Service
	snapshot cache.Snapshot[queue.List]
}

func NewQueue(service queue.Service) *Queue                  { return &Queue{service: service} }
func (t *Queue) List(w http.ResponseWriter, r *http.Request) { t.list(w, r, "queues", t.service.List) }
func (t *Queue) Schedules(w http.ResponseWriter, r *http.Request) {
	t.list(w, r, "schedules", t.service.Schedules)
}

func (t *Queue) list(w http.ResponseWriter, r *http.Request, key string, fetch func(context.Context) (queue.List, error)) {
	data, err := t.snapshot.Load(r.Context(), key, 2*time.Second, fetch)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, data)
}

func (t *Queue) Detail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_ = sse.Data(w, r, "queue_detail", sse.Options{Interval: 10 * time.Second, ContinueOnError: true}, func(ctx context.Context) (any, error) { return t.service.Detail(ctx, queue.DetailQuery{ID: id}) })
}
