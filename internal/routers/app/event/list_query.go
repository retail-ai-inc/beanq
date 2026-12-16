package event

import (
	"context"

	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	api "github.com/retail-ai-inc/beanq/v4/internal/routers/client/event"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/event"
)

func (s *Service) List(ctx context.Context, q api.Query) (api.Page, error) {
	return s.list(ctx, q, bstatus.Logic)
}

func (s *Service) DeadLetters(ctx context.Context, q api.DeadLetterQuery) (api.Page, error) {
	return s.list(ctx, api.Query(q), bstatus.Dlq)
}

func (s *Service) list(ctx context.Context, q api.Query, kind string) (api.Page, error) {
	filter := event.Filter{Kind: kind, ID: q.Id, Status: q.Status, MoodType: q.MoodType, Topic: q.Topic}
	rows, total, err := s.gateway.List(ctx, filter, q.Page, q.PageSize)
	return api.Page{Records: rows, Total: total}, err
}
