package event

import (
	"context"

	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
)

func (s *Service) Delete(ctx context.Context, id string) (int64, error) {
	return s.gateway.Delete(ctx, id, bstatus.Logic)
}

func (s *Service) DeleteDeadLetter(ctx context.Context, id string) (int64, error) {
	return s.gateway.Delete(ctx, id, bstatus.Dlq)
}
