package queue

import (
	"context"

	"github.com/retail-ai-inc/beanq/v4/internal/routers/client/queue"
)

func (s *Service) List(ctx context.Context) (queue.List, error)      { return s.source.List(ctx) }
func (s *Service) Schedules(ctx context.Context) (queue.List, error) { return s.source.Schedules(ctx) }
