package workflow

import (
	"context"
	"errors"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/workflow"
)

type Query = workflow.Query
type Store = workflow.Gateway

// List returns a page count for the legacy workflow endpoint.
func List(ctx context.Context, store Store, q Query) ([]map[string]any, int64, error) {
	if q.PageSize <= 0 {
		return nil, 0, errors.New("page size must be positive")
	}
	data, count, err := store.List(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	if count == 0 {
		return data, 0, nil
	}
	return data, 1 + (count-1)/q.PageSize, nil
}
