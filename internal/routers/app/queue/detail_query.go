package queue

import (
	"context"
	"strings"

	api "github.com/retail-ai-inc/beanq/v4/internal/routers/client/queue"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/queue"
)

func (s *Service) Detail(ctx context.Context, q api.DetailQuery) ([]queue.Message, error) {
	channel, topic, ok := strings.Cut(q.ID, ":")
	if !ok {
		return nil, nil
	}
	return s.source.Messages(ctx, queue.Route{Channel: channel, Topic: topic}, 50)
}
