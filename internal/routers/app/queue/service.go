package queue

import (
	api "github.com/retail-ai-inc/beanq/v4/internal/routers/client/queue"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/queue"
)

type Service struct{ source queue.Gateway }

func New(source queue.Gateway) api.Service { return &Service{source: source} }
