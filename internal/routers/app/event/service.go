package event

import (
	"context"

	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	api "github.com/retail-ai-inc/beanq/v4/internal/routers/client/event"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/event"
)

type Service struct{ gateway event.Gateway }

func New(g event.Gateway) api.Service {
	if g == nil {
		return nil
	}
	return &Service{gateway: g}
}

func (s *Service) Detail(ctx context.Context, id string) (event.Record, error) {
	return s.gateway.Detail(ctx, id, bstatus.Logic)
}

func (s *Service) Edit(ctx context.Context, id, payload string) (int64, error) {
	return s.gateway.Edit(ctx, id, bstatus.Logic, payload)
}
